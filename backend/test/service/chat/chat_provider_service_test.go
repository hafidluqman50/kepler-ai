package chat_test

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "testing"
)

func TestReplyTokenLimit_AddsReasoningBudget(t *testing.T) {
    cases := []struct {
        reasoning string
        maxTokens int
        want int
    }{
        {"off", 600, 600},
        {"", 600, 600},
        {"low", 600, 1624},
        {"medium", 600, 2648},
        {"high", 600, 4696},
        {"medium", 0, 0},
    }

    for _, testCase := range cases {
        got := chat.ReplyTokenLimit(model.Chat{MaxTokens: testCase.maxTokens, Reasoning: testCase.reasoning})
        if got != testCase.want {
            t.Fatalf("expected %d for %q at %d, got %d", testCase.want, testCase.reasoning, testCase.maxTokens, got)
        }
    }
}
