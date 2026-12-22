package chat

// Owns: branching a story: a new chat that starts as a copy of another one up to a message.
// Does not own: starting an empty chat (chat_service.go).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "net/http"
    "time"
)

type ChatForkService struct {
    Storage *ChatStorageService
    Transactions *repository.Transactions
}

func (service *ChatForkService) Fork(ctx context.Context, userID int64, chatID string, messageID int64) (model.Chat, error) {
    if _, err := service.Storage.Owned(ctx, userID, chatID); err != nil {
        return model.Chat{}, err
    }

    var fork model.Chat
    err := service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        origin, err := repositories.Chat.LockChat(ctx, chatID)
        if err != nil {
            return err
        }

        messages, err := repositories.Chat.Messages(ctx, chatID)
        if err != nil {
            return err
        }

        messages = messagesUpTo(messages, messageID)
        if len(messages) == 0 {
            return &core.AppError{Message: "chat: message not found", StatusCode: http.StatusNotFound}
        }

        entries, err := repositories.Chat.Memories(ctx, chatID)
        if err != nil {
            return err
        }

        story, kept, coveredUntil := forkMemory(origin, entries, messageID)
        fork = forkedChat(origin, story, len(messages))
        if err := repositories.Chat.Create(ctx, &fork); err != nil {
            return err
        }

        copied, err := copyMessages(ctx, repositories, fork.ID, messages)
        if err != nil {
            return err
        }

        if err := repositories.Chat.CreateMemories(ctx, copiedMemories(fork.ID, kept, copied)); err != nil {
            return err
        }

        fork.CompactedUntil = copied.atMost(coveredUntil)
        if err := repositories.Chat.UpdateCompaction(ctx, &fork); err != nil {
            return err
        }

        return repositories.Chat.MarkRead(ctx, fork.ID, copied.atMost(messageID))
    })
    if err != nil {
        return model.Chat{}, fmt.Errorf("chat: fork: %w", err)
    }

    return fork, nil
}

func messagesUpTo(messages []model.ChatMessage, messageID int64) []model.ChatMessage {
    for index, message := range messages {
        if message.ID == messageID {
            return messages[:index+1]
        }
    }

    return nil
}

func forkMemory(chat model.Chat, entries []model.MemoryEntry, messageID int64) (string, []model.MemoryEntry, int64) {
    story, storyUntil, coveredUntil := chat.MemorySummary, chat.CompactedUntil, chat.CompactedUntil
    for _, entry := range entries {
        if entry.Kind != model.MemoryChapter || entry.FromMessage == nil || entry.ToMessage == nil {
            continue
        }

        storyUntil = min(storyUntil, *entry.FromMessage-1)
        if *entry.ToMessage > messageID {
            coveredUntil = min(coveredUntil, *entry.FromMessage-1)
        }
    }

    knowsLater := chat.CompactedUntil > messageID
    if storyUntil > messageID {
        story, coveredUntil = "", 0
    }

    var kept []model.MemoryEntry
    for _, entry := range entries {
        isLaterChapter := entry.Kind == model.MemoryChapter && (entry.ToMessage == nil || *entry.ToMessage > coveredUntil) && knowsLater
        isLaterFact := entry.Kind == model.MemoryFact && entry.Source == model.MemoryByAuto && knowsLater
        if !isLaterChapter && !isLaterFact {
            kept = append(kept, entry)
        }
    }

    return story, kept, coveredUntil
}

func forkedChat(origin model.Chat, story string, messageCount int) model.Chat {
    fork := origin
    fork.ID, fork.Title, fork.MemorySummary = "", fmt.Sprintf("Fork at message %d", messageCount), story
    fork.NudgeAfterHours, fork.NudgedFor, fork.ReadUntil, fork.CompactedUntil = 0, 0, 0, 0
    fork.MemoryUsage = model.TokenUsage{}
    fork.CreatedAt, fork.UpdatedAt = time.Time{}, time.Time{}
    return fork
}

type copiedIDs struct {
    before []int64
    after []int64
}

func (copied copiedIDs) atMost(messageID int64) int64 {
    found := int64(0)
    for index, before := range copied.before {
        if before <= messageID {
            found = copied.after[index]
        }
    }

    return found
}

func (copied copiedIDs) atLeast(messageID int64) int64 {
    for index, before := range copied.before {
        if before >= messageID {
            return copied.after[index]
        }
    }

    return copied.after[len(copied.after)-1]
}

func copyMessages(ctx context.Context, repositories *repository.Registry, chatID string, messages []model.ChatMessage) (copiedIDs, error) {
    copied := copiedIDs{}
    for _, message := range messages {
        copied.before = append(copied.before, message.ID)
        message.ID, message.ChatID, message.Usage = 0, chatID, model.TokenUsage{}
        message.Swipes = append(model.Swipes{}, message.Swipes...)
        for index := range message.Swipes {
            message.Swipes[index].Usage = model.TokenUsage{}
        }

        if err := repositories.Chat.AddMessage(ctx, &message); err != nil {
            return copiedIDs{}, err
        }

        copied.after = append(copied.after, message.ID)
    }

    return copied, nil
}

func copiedMemories(chatID string, entries []model.MemoryEntry, copied copiedIDs) []model.MemoryEntry {
    copies := make([]model.MemoryEntry, len(entries))
    for index, entry := range entries {
        entry.ID, entry.ChatID = 0, chatID
        if entry.FromMessage != nil && entry.ToMessage != nil {
            from, to := copied.atLeast(*entry.FromMessage), copied.atMost(*entry.ToMessage)
            entry.FromMessage, entry.ToMessage = &from, &to
        }

        copies[index] = entry
    }

    return copies
}
