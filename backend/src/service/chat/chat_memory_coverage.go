package chat

// Owns: which messages chapters cover, and what a chat has spent in tokens.
// Does not own: storing either (chat_memory_service.go, chat_message_service.go).

import (
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
)

func uncoveredMessages(chat model.Chat, messages []model.ChatMessage) []model.ChatMessage {
    for index, message := range messages {
        if message.ID > chat.CompactedUntil {
            return messages[index:]
        }
    }

    return nil
}

func CompactionDue(chat model.Chat, uncovered int) bool {
    return chat.AutoMemory && uncovered >= CompactAt
}

func chapterRange(entry model.MemoryEntry, messages []model.ChatMessage) string {
    if entry.FromMessage == nil || entry.ToMessage == nil {
        return "Earlier messages"
    }

    from, to := 0, 0
    for index, message := range messages {
        if message.ID < *entry.FromMessage || message.ID > *entry.ToMessage {
            continue
        }

        if from == 0 {
            from = index + 1
        }

        to = index + 1
    }

    if from == 0 {
        return "Earlier messages"
    }

    return fmt.Sprintf("Messages %d–%d", from, to)
}

func forgetChapters(chat *model.Chat, entries []model.MemoryEntry, fromID int64) []int64 {
    coveredUntil := min(chat.CompactedUntil, fromID-1)
    var chapterIDs []int64
    for _, entry := range entries {
        if entry.Kind != model.MemoryChapter || entry.FromMessage == nil || entry.ToMessage == nil || *entry.ToMessage < fromID {
            continue
        }

        chapterIDs = append(chapterIDs, entry.ID)
        coveredUntil = min(coveredUntil, *entry.FromMessage-1)
    }

    chat.CompactedUntil = coveredUntil
    return chapterIDs
}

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
