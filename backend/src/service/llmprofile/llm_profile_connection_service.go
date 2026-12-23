package llmprofilesvc

// Owns: trying a connection before or after it is saved: a test message, the model list, the balance.
// Does not own: storing profiles (llm_profile_service.go), the provider itself (service/external/llm_service.go).

import (
    "context"
    "errors"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/config"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/secret"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "log/slog"
    "net/http"
    "strings"
    "time"

    "github.com/cloudwego/eino/schema"
)

type LLMProfileConnectionService struct {
    Profiles *repository.LLMProfileRepository
    Box *secret.Box
    LLM *external.LLMService
}

type ProbeInput struct {
    ProfileID int64
    BaseURL string
    APIKey *string
    Model string
}

type TestResult struct {
    Reply string `json:"reply"`
    LatencyMS int64 `json:"latency_ms"`
}

func (service *LLMProfileConnectionService) Test(ctx context.Context, userID int64, input ProbeInput) (TestResult, error) {
    connection, err := service.connection(ctx, userID, input, true)
    if err != nil {
        return TestResult{}, err
    }

    ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
    defer cancel()
    start := time.Now()
    replyModel, err := service.LLM.ReplyModel(ctx, connection)
    if err != nil {
        return TestResult{}, err
    }

    answer, err := replyModel.Model.Generate(ctx, []*schema.Message{schema.UserMessage("Reply with the single word: OK")}, replyModel.Options(external.ReplyParams{MaxTokens: 8})...)
    if err != nil {
        return TestResult{}, connectionError(external.ProviderError(err))
    }

    reply := answer.Content

    if runes := []rune(strings.TrimSpace(reply)); len(runes) > 80 {
        reply = string(runes[:80]) + "…"
    }

    return TestResult{Reply: strings.TrimSpace(reply), LatencyMS: time.Since(start).Milliseconds()}, nil
}

func (service *LLMProfileConnectionService) Models(ctx context.Context, userID int64, input ProbeInput) ([]string, error) {
    connection, err := service.connection(ctx, userID, input, false)
    if err != nil {
        return nil, err
    }

    ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
    defer cancel()
    ids, err := service.LLM.ListModels(ctx, connection)
    if err != nil {
        return nil, connectionError(err)
    }

    return ids, nil
}

func (service *LLMProfileConnectionService) Balance(ctx context.Context, userID, profileID int64) (external.LLMBalance, error) {
    profile, ok, err := service.Profiles.FindOwned(ctx, userID, profileID)
    if err != nil {
        return external.LLMBalance{}, err
    }

    if !ok {
        return external.LLMBalance{}, &core.AppError{Message: "llm_profile: not found", StatusCode: http.StatusNotFound}
    }

    key, err := openKey(service.Box, profile.APIKeyEnc, "")
    if err != nil {
        return external.LLMBalance{}, err
    }

    balance, err := service.LLM.Balance(ctx, external.LLMConnection{BaseURL: profile.BaseURL, APIKey: key})
    if err != nil {
        slog.WarnContext(ctx, "llm_profile: balance failed", "profile_id", profileID, "error", err)
        return external.LLMBalance{}, connectionError(err)
    }

    return balance, nil
}

func (service *LLMProfileConnectionService) connection(ctx context.Context, userID int64, input ProbeInput, needModel bool) (external.LLMConnection, error) {
    base, err := normalizeURL(service.LLM.AllowPrivate, input.BaseURL)
    if err != nil {
        return external.LLMConnection{}, err
    }

    modelName := strings.TrimSpace(input.Model)
    if needModel && modelName == "" {
        return external.LLMConnection{}, &core.AppError{Message: "llm_profile: choose a model first", StatusCode: http.StatusBadRequest}
    }

    var sealed []byte
    plain := ""
    switch {
    case input.APIKey != nil:
        plain = strings.TrimSpace(*input.APIKey)
    case input.ProfileID != 0:
        profile, ok, err := service.Profiles.FindOwned(ctx, userID, input.ProfileID)
        if err != nil {
            return external.LLMConnection{}, err
        }

        if !ok {
            return external.LLMConnection{}, &core.AppError{Message: "llm_profile: not found", StatusCode: http.StatusNotFound}
        }

        sealed = profile.APIKeyEnc
    }

    key, err := openKey(service.Box, sealed, plain)
    if err != nil {
        return external.LLMConnection{}, err
    }

    return external.LLMConnection{BaseURL: base, APIKey: key, Model: modelName}, nil
}

func connectionError(err error) error {
    var upstreamError *external.UpstreamError
    switch {
    case errors.As(err, &upstreamError):
        return &core.AppError{Message: "llm_profile: " + upstreamError.Error(), StatusCode: http.StatusBadRequest, Cause: err}
    case errors.Is(err, config.ErrBlockedAddress):
        return &core.AppError{Message: "llm_profile: " + config.ErrBlockedAddress.Error(), StatusCode: http.StatusBadRequest, Cause: err}
    case errors.Is(err, context.DeadlineExceeded):
        return &core.AppError{Message: "llm_profile: the provider did not answer in time", StatusCode: http.StatusBadRequest}
    default:
        return &core.AppError{Message: "llm_profile: could not reach the provider: check the base URL", StatusCode: http.StatusBadRequest}
    }
}
