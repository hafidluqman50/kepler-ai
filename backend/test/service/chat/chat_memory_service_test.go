package chat_test

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "testing"
)

func TestContextShare_LeavesRoomForTheReplyAndCountsDropsAsFull(t *testing.T) {
    chatRow := model.Chat{ContextSize: 10000, MaxTokens: 2000}
    for _, sample := range []struct {
        built agent.BuiltPrompt
        want float64
    }{{agent.BuiltPrompt{TotalTokens: 6000}, 0.75}, {agent.BuiltPrompt{TotalTokens: 4000}, 0.5}, {agent.BuiltPrompt{TotalTokens: 4000, DroppedMessages: 1}, 1}} {
        if share := chat.ContextShare(sample.built, chatRow); share != sample.want {
            t.Fatalf("expected %v for %+v, got %v", sample.want, sample.built, share)
        }
    }
}

func TestTotals_CountsEverySwipeAndSummaryCalls(t *testing.T) {
    messages := []model.ChatMessage{
        {Role: model.RoleUser, Usage: model.TokenUsage{Input: 999}},
        {Role: model.RoleAssistant, Usage: model.TokenUsage{Input: 100, Output: 10}},
        {Role: model.RoleAssistant, Swipes: model.Swipes{
            {Usage: model.TokenUsage{Input: 200, Output: 20, Cached: 150}},
            {Usage: model.TokenUsage{Input: 210, Output: 30, Reasoning: 5, Estimated: true}},
        }},
    }

    totals := chat.Totals(messages, model.TokenUsage{Input: 50, Output: 5, Calls: 2})
    if totals.Input != 560 || totals.Output != 65 || totals.Cached != 150 || totals.Reasoning != 5 || totals.SummaryCalls != 2 || !totals.Estimated {
        t.Fatalf("expected assistant swipes and summary calls counted, got %+v", totals)
    }
}
