package external

// Owns: OpenAI-compatible /chat/completions calls, streamed or not.
// Does not own: building the prompt (service/chat/prompt_builder.go).

import (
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

func (client *LLMClient) newRequest(ctx context.Context, messages []Message, params Params, stream bool) (*http.Request, error) {
    body := completionRequest{
        Model: client.config.Model, Messages: messages, Stream: stream,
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

func (client *LLMClient) Complete(ctx context.Context, messages []Message, params Params) (string, error) {
    request, err := client.newRequest(ctx, messages, params, false)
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
