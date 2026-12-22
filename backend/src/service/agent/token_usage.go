package agent

// Owns: counting tokens: the estimate, and the usage of one model call.
// Does not own: totals of a chat (service/chat).

import (
    "github.com/hafidluqman50/keplerai-backend/src/model"

    "github.com/cloudwego/eino/schema"
)

func EstimateTokens(text string) int {
    count := len([]rune(text))
    if count == 0 {
        return 0
    }

    return count/4 + 1
}

func RoundUsage(reported *schema.TokenUsage, sent []*schema.Message, written string, calls []schema.ToolCall) model.TokenUsage {
    if reported != nil && (reported.PromptTokens > 0 || reported.CompletionTokens > 0) {
        return model.TokenUsage{
            Input: reported.PromptTokens, Cached: reported.PromptTokenDetails.CachedTokens,
            Output: reported.CompletionTokens, Reasoning: reported.CompletionTokensDetails.ReasoningTokens,
            Context: reported.PromptTokens,
        }
    }

    input := 0
    for _, message := range sent {
        input += EstimateTokens(message.Content) + len(message.UserInputMultiContent)*ImageTokens
        for _, call := range message.ToolCalls {
            input += EstimateTokens(call.Function.Arguments)
        }
    }

    output := EstimateTokens(written)
    for _, call := range calls {
        output += EstimateTokens(call.Function.Arguments)
    }

    return model.TokenUsage{Input: input, Output: output, Context: input, Estimated: true}
}
