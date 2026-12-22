package chat

// Owns: the tokens a chat has spent.
// Does not own: the usage of one model call (service/agent/token_service.go).

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
)

type ChatTotals struct {
    Input int `json:"input"`
    Cached int `json:"cached"`
    Output int `json:"output"`
    Reasoning int `json:"reasoning"`
    SummaryCalls int `json:"summary_calls"`
    Estimated bool `json:"estimated,omitempty"`
}

func Totals(messages []model.ChatMessage, memoryUsage model.TokenUsage) ChatTotals {
    total := spentUsage(messages).Add(memoryUsage)
    return ChatTotals{
        Input: total.Input, Cached: total.Cached, Output: total.Output, Reasoning: total.Reasoning,
        SummaryCalls: memoryUsage.Calls, Estimated: total.Estimated,
    }
}

func spentUsage(messages []model.ChatMessage) model.TokenUsage {
    spent := model.TokenUsage{}
    for _, message := range messages {
        if message.Role != model.RoleAssistant {
            continue
        }

        if len(message.Swipes) == 0 {
            spent = spent.Add(message.Usage)
            continue
        }

        for _, swipe := range message.Swipes {
            spent = spent.Add(swipe.Usage)
        }
    }

    return spent
}
