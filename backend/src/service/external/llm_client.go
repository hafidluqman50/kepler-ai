package external

// Owns: OpenAI-compatible /chat/completions calls, streamed or not.
// Does not own: building the prompt (service/chat/prompt_builder.go).

import (
    "bufio"
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"
)

type LLMConfig struct {
    BaseURL string
    APIKey string
    Model string
}

type LLMClient struct {
    config LLMConfig
    httpClient *http.Client
}

func NewLLMClient(config LLMConfig) *LLMClient {
    return NewLLMClientWith(config, &http.Client{Timeout: 5 * time.Minute})
}

func NewLLMClientWith(config LLMConfig, client *http.Client) *LLMClient {
    config.BaseURL = strings.TrimRight(config.BaseURL, "/")
    return &LLMClient{config: config, httpClient: client}
}

type UpstreamError struct {
    Status int
    Detail string
}

func (upstreamError *UpstreamError) Error() string {
    if upstreamError.Detail == "" {
        return fmt.Sprintf("provider answered %d", upstreamError.Status)
    }

    return fmt.Sprintf("provider answered %d: %s", upstreamError.Status, upstreamError.Detail)
}

func upstreamError(response *http.Response) error {
    raw, _ := io.ReadAll(io.LimitReader(response.Body, 2048))
    detail := strings.TrimSpace(string(raw))
    var errorBody struct {
        Error struct {
            Message string `json:"message"`
        } `json:"error"`
        Message string `json:"message"`
    }

    if json.Unmarshal(raw, &errorBody) == nil {
        if errorBody.Error.Message != "" {
            detail = errorBody.Error.Message
        } else if errorBody.Message != "" {
            detail = errorBody.Message
        }
    }

    if strings.HasPrefix(detail, "<") {
        detail = ""
    }

    if runes := []rune(detail); len(runes) > 300 {
        detail = string(runes[:300]) + "…"
    }

    return &UpstreamError{Status: response.StatusCode, Detail: detail}
}

func (client *LLMClient) authorize(request *http.Request) {
    if client.config.APIKey != "" {
        request.Header.Set("Authorization", "Bearer "+client.config.APIKey)
    }
}

type Message struct {
    Role string `json:"role"`
    Content string `json:"content"`
}

type Params struct {
    Temperature float64
    MaxTokens int
    TopP float64
    TopK int
    RepetitionPenalty float64
    FrequencyPenalty float64
    Reasoning string
}

type Delta struct {
    Text string
    Reasoning string
}

type StreamResult struct {
    Text string
    Reasoning string
    Truncated bool
}

type openRouterReasoning struct {
    Effort string `json:"effort"`
}

type completionRequest struct {
    Model string `json:"model"`
    Messages []Message `json:"messages"`
    Temperature float64 `json:"temperature"`
    MaxTokens int `json:"max_tokens,omitempty"`
    TopP float64 `json:"top_p,omitempty"`
    TopK int `json:"top_k,omitempty"`
    RepetitionPenalty float64 `json:"repetition_penalty,omitempty"`
    FrequencyPenalty float64 `json:"frequency_penalty,omitempty"`
    ReasoningEffort string `json:"reasoning_effort,omitempty"`
    Reasoning *openRouterReasoning `json:"reasoning,omitempty"`
    Stream bool `json:"stream"`
}

func (client *LLMClient) isOpenRouter() bool {
    return strings.Contains(strings.ToLower(client.config.BaseURL), "openrouter.ai")
}

func (client *LLMClient) newRequest(ctx context.Context, msgs []Message, params Params, stream bool) (*http.Request, error) {
    body := completionRequest{
        Model: client.config.Model, Messages: msgs, Stream: stream,
        Temperature: params.Temperature, MaxTokens: params.MaxTokens, TopP: params.TopP,
        TopK: params.TopK, FrequencyPenalty: params.FrequencyPenalty,
    }

    if params.RepetitionPenalty != 0 && params.RepetitionPenalty != 1 {
        body.RepetitionPenalty = params.RepetitionPenalty
    }

    switch params.Reasoning {
    case "low", "medium", "high":
        if client.isOpenRouter() {
            body.Reasoning = &openRouterReasoning{Effort: params.Reasoning}
        } else {
            body.ReasoningEffort = params.Reasoning
        }
    }

    raw, err := json.Marshal(body)
    if err != nil {
        return nil, fmt.Errorf("encode request: %w", err)
    }

    request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.config.BaseURL+"/chat/completions", bytes.NewReader(raw))
    if err != nil {
        return nil, err
    }

    request.Header.Set("Content-Type", "application/json")
    client.authorize(request)
    if stream {
        request.Header.Set("Accept", "text/event-stream")
    }

    return request, nil
}

func (client *LLMClient) Stream(ctx context.Context, msgs []Message, params Params, onDelta func(Delta) error) (StreamResult, error) {
    var result StreamResult
    request, err := client.newRequest(ctx, msgs, params, true)
    if err != nil {
        return result, err
    }

    response, err := client.httpClient.Do(request)
    if err != nil {
        return result, fmt.Errorf("llm request: %w", err)
    }

    defer response.Body.Close()
    if response.StatusCode >= 300 {
        return result, upstreamError(response)
    }

    var text, thought strings.Builder
    split := thinkSplitter{}
    scanner := bufio.NewScanner(response.Body)
    scanner.Buffer(make([]byte, 64*1024), 1024*1024)
    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())
        if !strings.HasPrefix(line, "data:") {
            continue
        }

        payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
        if payload == "[DONE]" {
            break
        }

        var chunk struct {
            Choices []struct {
                Delta struct {
                    Content string `json:"content"`
                    ReasoningContent string `json:"reasoning_content"`
                    Reasoning string `json:"reasoning"`
                } `json:"delta"`
                FinishReason string `json:"finish_reason"`
            } `json:"choices"`
        }

        if err := json.Unmarshal([]byte(payload), &chunk); err != nil || len(chunk.Choices) == 0 {
            continue
        }

        choice := chunk.Choices[0]
        if choice.FinishReason == "length" {
            result.Truncated = true
        }

        delta := split.feed(choice.Delta.Content)
        delta.Reasoning = choice.Delta.ReasoningContent + choice.Delta.Reasoning + delta.Reasoning
        if delta.Text == "" && delta.Reasoning == "" {
            continue
        }

        text.WriteString(delta.Text)
        thought.WriteString(delta.Reasoning)
        if err := onDelta(delta); err != nil {
            result.Text, result.Reasoning = text.String(), thought.String()
            return result, err
        }
    }

    if rest := split.flush(); rest.Text != "" || rest.Reasoning != "" {
        text.WriteString(rest.Text)
        thought.WriteString(rest.Reasoning)
        _ = onDelta(rest)
    }

    result.Text, result.Reasoning = text.String(), thought.String()
    if err := scanner.Err(); err != nil {
        return result, fmt.Errorf("read stream: %w", err)
    }

    return result, nil
}

// Tier: per-request.
type thinkSplitter struct {
    pending string
    state int
}

const (
    thinkOpen = "<think>"
    thinkClose = "</think>"
)

func (splitter *thinkSplitter) feed(text string) Delta {
    if splitter.state == 2 {
        return Delta{Text: text}
    }

    splitter.pending += text
    var delta Delta
    for {
        switch splitter.state {
        case 0:
            trimmed := strings.TrimLeft(splitter.pending, " \t\r\n")
            if trimmed == "" || strings.HasPrefix(thinkOpen, trimmed) {
                return delta
            }

            if strings.HasPrefix(trimmed, thinkOpen) {
                splitter.pending, splitter.state = trimmed[len(thinkOpen):], 1
                continue
            }

            delta.Text, splitter.pending, splitter.state = splitter.pending, "", 2
            return delta
        case 1:
            if index := strings.Index(splitter.pending, thinkClose); index >= 0 {
                delta.Reasoning += splitter.pending[:index]
                delta.Text = strings.TrimLeft(splitter.pending[index+len(thinkClose):], " \t\r\n")
                splitter.pending, splitter.state = "", 2
                return delta
            }

            keep := 0
            for overlap := len(thinkClose) - 1; overlap > 0; overlap-- {
                if strings.HasSuffix(splitter.pending, thinkClose[:overlap]) {
                    keep = overlap
                    break
                }
            }

            delta.Reasoning += splitter.pending[:len(splitter.pending)-keep]
            splitter.pending = splitter.pending[len(splitter.pending)-keep:]
            return delta
        default:
            return delta
        }
    }
}

func (splitter *thinkSplitter) flush() Delta {
    defer func() { splitter.pending = "" }()
    switch splitter.state {
    case 1:
        return Delta{Reasoning: splitter.pending}
    case 0:
        return Delta{Text: splitter.pending}
    }

    return Delta{}
}

func (client *LLMClient) Complete(ctx context.Context, msgs []Message, params Params) (string, error) {
    request, err := client.newRequest(ctx, msgs, params, false)
    if err != nil {
        return "", err
    }

    response, err := client.httpClient.Do(request)
    if err != nil {
        return "", fmt.Errorf("llm request: %w", err)
    }

    defer response.Body.Close()
    if response.StatusCode >= 300 {
        return "", upstreamError(response)
    }

    var output struct {
        Choices []struct {
            Message struct {
                Content string `json:"content"`
            } `json:"message"`
        } `json:"choices"`
    }

    if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&output); err != nil {
        return "", fmt.Errorf("decode reply: %w", err)
    }

    if len(output.Choices) == 0 {
        return "", nil
    }

    return output.Choices[0].Message.Content, nil
}

func (client *LLMClient) ListModels(ctx context.Context) ([]string, error) {
    request, err := http.NewRequestWithContext(ctx, http.MethodGet, client.config.BaseURL+"/models", nil)
    if err != nil {
        return nil, err
    }

    client.authorize(request)
    response, err := client.httpClient.Do(request)
    if err != nil {
        return nil, fmt.Errorf("list models: %w", err)
    }

    defer response.Body.Close()
    if response.StatusCode >= 300 {
        return nil, upstreamError(response)
    }

    var output struct {
        Data []struct {
            ID string `json:"id"`
        } `json:"data"`
    }

    if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&output); err != nil {
        return nil, fmt.Errorf("decode models: %w", err)
    }

    ids := make([]string, 0, len(output.Data))
    for _, modelEntry := range output.Data {
        if modelEntry.ID != "" {
            ids = append(ids, modelEntry.ID)
        }
    }

    return ids, nil
}
