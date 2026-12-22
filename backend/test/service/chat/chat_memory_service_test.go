package chat_test

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "testing"
)

func TestCompactionDue_AtFortyUncoveredWithAutoOn(t *testing.T) {
    on, off := model.Chat{AutoMemory: true}, model.Chat{}
    if chat.CompactionDue(on, chat.CompactAt-1) || !chat.CompactionDue(on, chat.CompactAt) || chat.CompactionDue(off, 100) {
        t.Fatal("expected due only at 40 uncovered messages with auto summary on")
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
