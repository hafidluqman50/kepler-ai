package external

// Owns: the OpenAI-compatible provider: building the model, provider options, the model list, provider errors.
// Does not own: whose provider it is (service/llmprofile), what is sent to it (service/agent).

import (
    "context"
    "crypto/rand"
    "encoding/json"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/config"
    "io"
    "net/http"
    "net/url"
    "strings"
    "time"

    "github.com/cloudwego/eino-ext/components/model/openai"
    einomodel "github.com/cloudwego/eino/components/model"
    goopenai "github.com/meguminnnnnnnnn/go-openai"
)

const llmTimeout = 5 * time.Minute

type LLMService struct {
    AllowPrivate bool
}

type LLMConnection struct {
    BaseURL string
    APIKey string
    Model string
    SessionID string
}

type ReplyModel struct {
    Model einomodel.ToolCallingChatModel
    OpenRouter bool
    ThinkingOff string
}

type ReplyParams struct {
    Temperature float64
    MaxTokens int
    TopP float64
    TopK int
    RepetitionPenalty float64
    FrequencyPenalty float64
    Reasoning string
}

func (service *LLMService) ReplyModel(ctx context.Context, connection LLMConnection) (ReplyModel, error) {
    httpClient := config.NewSafeHTTPClient(service.AllowPrivate, llmTimeout)
    httpClient.Transport = WithSessionID(httpClient.Transport, connection.SessionID)
    chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
        APIKey: connection.APIKey, BaseURL: connection.BaseURL, Model: connection.Model,
        HTTPClient: httpClient,
    })
    if err != nil {
        return ReplyModel{}, fmt.Errorf("llm: build model: %w", err)
    }

    return ReplyModel{Model: chatModel, OpenRouter: strings.Contains(strings.ToLower(connection.BaseURL), "openrouter.ai"), ThinkingOff: thinkingOff(connection)}, nil
}

func thinkingOff(connection LLMConnection) string {
    modelName := strings.ToLower(connection.Model)
    if !strings.Contains(modelName, "deepseek") {
        return ""
    }

    address, err := url.Parse(connection.BaseURL)
    if err != nil || !isCommandCode(address.Hostname()) {
        return "none"
    }

    if strings.HasSuffix(modelName, "deepseek-v4-flash-fast") {
        return ""
    }

    return "off"
}

func isCommandCode(host string) bool {
    host = strings.ToLower(host)
    return host == "commandcode.ai" || strings.HasSuffix(host, ".commandcode.ai")
}

type sessionTransport struct {
    next http.RoundTripper
    sessionID string
}

func WithSessionID(next http.RoundTripper, sessionID string) http.RoundTripper {
    if sessionID == "" {
        sessionID = rand.Text()
    }

    return &sessionTransport{next: next, sessionID: sessionID}
}

func (transport *sessionTransport) RoundTrip(request *http.Request) (*http.Response, error) {
    if !isCommandCode(request.URL.Hostname()) {
        return transport.next.RoundTrip(request)
    }

    request = request.Clone(request.Context())
    request.Header.Set("CommandCode-Session-Id", transport.sessionID)
    return transport.next.RoundTrip(request)
}

func (service *LLMService) ListModels(ctx context.Context, connection LLMConnection) ([]string, error) {
    request, err := http.NewRequestWithContext(ctx, http.MethodGet, connection.BaseURL+"/models", nil)
    if err != nil {
        return nil, err
    }

    if connection.APIKey != "" {
        request.Header.Set("Authorization", "Bearer "+connection.APIKey)
    }

    response, err := config.NewSafeHTTPClient(service.AllowPrivate, llmTimeout).Do(request)
    if err != nil {
        return nil, fmt.Errorf("list models: %w", err)
    }

    defer response.Body.Close()
    if response.StatusCode >= 300 {
        raw, _ := io.ReadAll(io.LimitReader(response.Body, 2048))
        return nil, &UpstreamError{Status: response.StatusCode, Detail: errorDetail(raw)}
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

// Tier: per-process, read-only.
var reasoningEfforts = map[string]openai.ReasoningEffortLevel{"low": openai.ReasoningEffortLevelLow, "medium": openai.ReasoningEffortLevelMedium, "high": openai.ReasoningEffortLevelHigh}

func (replyModel ReplyModel) Options(params ReplyParams) []einomodel.Option {
    options := []einomodel.Option{einomodel.WithTemperature(float32(params.Temperature))}
    if params.MaxTokens > 0 {
        options = append(options, einomodel.WithMaxTokens(params.MaxTokens))
    }

    if params.TopP > 0 {
        options = append(options, einomodel.WithTopP(float32(params.TopP)))
    }

    extra := map[string]any{}
    if params.TopK > 0 {
        extra["top_k"] = params.TopK
    }

    if params.RepetitionPenalty != 0 && params.RepetitionPenalty != 1 {
        extra["repetition_penalty"] = params.RepetitionPenalty
    }

    if params.FrequencyPenalty != 0 {
        extra["frequency_penalty"] = params.FrequencyPenalty
    }

    if effort, ok := reasoningEfforts[params.Reasoning]; ok {
        if replyModel.OpenRouter {
            extra["reasoning"] = map[string]string{"effort": params.Reasoning}
        } else {
            options = append(options, openai.WithReasoningEffort(effort))
        }
    }

    if len(extra) > 0 {
        options = append(options, openai.WithExtraFields(extra))
    }

    return options
}

func (replyModel ReplyModel) WithoutThinking() []einomodel.Option {
    if replyModel.ThinkingOff == "" {
        return nil
    }

    if replyModel.OpenRouter {
        return []einomodel.Option{openai.WithExtraFields(map[string]any{"reasoning": map[string]string{"effort": replyModel.ThinkingOff}})}
    }

    return []einomodel.Option{openai.WithExtraFields(map[string]any{"reasoning_effort": replyModel.ThinkingOff})}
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

func ProviderError(err error) error {
    var modelError *openai.APIError
    if errors.As(err, &modelError) {
        return &UpstreamError{Status: modelError.HTTPStatusCode, Detail: errorDetail([]byte(modelError.Message))}
    }

    var apiError *goopenai.APIError
    if errors.As(err, &apiError) {
        return &UpstreamError{Status: apiError.HTTPStatusCode, Detail: errorDetail([]byte(apiError.Message))}
    }

    var requestError *goopenai.RequestError
    if errors.As(err, &requestError) {
        return &UpstreamError{Status: requestError.HTTPStatusCode, Detail: errorDetail(requestError.Body)}
    }

    return err
}

func errorDetail(raw []byte) string {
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

    return detail
}
