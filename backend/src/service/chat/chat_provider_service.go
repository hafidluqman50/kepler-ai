package chat

// Owns: chat settings as provider parameters, provider errors as API errors.
// Does not own: provider formats (service/external/llm_service.go).

import (
    "errors"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/config"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
)

// Tier: per-process, read-only.
var reasoningBudget = map[string]int{"low": 1024, "medium": 2048, "high": 4096}

func ReplyTokenLimit(chat model.Chat) int {
    if chat.MaxTokens <= 0 {
        return 0
    }

    return chat.MaxTokens + reasoningBudget[chat.Reasoning]
}

func ReplyParams(chat model.Chat) external.ReplyParams {
    return external.ReplyParams{
        Temperature: chat.Temperature, MaxTokens: ReplyTokenLimit(chat), TopP: chat.TopP, TopK: chat.TopK,
        RepetitionPenalty: chat.RepetitionPenalty, FrequencyPenalty: chat.FrequencyPenalty, Reasoning: chat.Reasoning,
    }
}

func providerError(err error) error {
    var upstream *external.UpstreamError
    if errors.As(err, &upstream) {
        return &core.AppError{Message: upstream.Error(), StatusCode: http.StatusBadGateway, Cause: err}
    }

    if errors.Is(err, config.ErrBlockedAddress) {
        return &core.AppError{Message: config.ErrBlockedAddress.Error(), StatusCode: http.StatusBadGateway, Cause: err}
    }

    return err
}
