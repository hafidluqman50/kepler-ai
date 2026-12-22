package chat

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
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
