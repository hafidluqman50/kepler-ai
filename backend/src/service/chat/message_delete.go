package chat

// Owns: deleting messages of a chat and keeping chapters, token totals and uploaded images consistent.
// Does not own: writing chapters (memory_compactor.go), storage requests (service/external).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "log/slog"
    "net/http"
    "strings"
)

func (service *ChatService) DeleteMessages(ctx context.Context, userID int64, chatID string, messageID int64, following bool) (ChatDetail, error) {
    if _, err := service.owned(ctx, userID, chatID); err != nil {
        return ChatDetail{}, err
    }

    deleted, err := service.deleteRows(ctx, chatID, messageID, following)
    if err != nil {
        return ChatDetail{}, err
    }

    service.deleteImages(context.WithoutCancel(ctx), userID, deleted)
    return service.Get(ctx, userID, chatID)
}

func (service *ChatService) deleteRows(ctx context.Context, chatID string, messageID int64, following bool) ([]model.ChatMessage, error) {
    var deleted []model.ChatMessage
    err := service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        chat, err := repositories.Chat.LockChat(ctx, chatID)
        if err != nil {
            return err
        }

        messages, err := repositories.Chat.Messages(ctx, chatID)
        if err != nil {
            return err
        }

        deleted = messagesToDelete(messages, messageID, following)
        if len(deleted) == 0 {
            return &apperr.AppError{Message: "chat: message not found", StatusCode: http.StatusNotFound}
        }

        ids := make([]int64, len(deleted))
        for index, message := range deleted {
            ids[index] = message.ID
        }

        if err := repositories.Chat.DeleteMessageRows(ctx, chatID, ids); err != nil {
            return err
        }

        if following {
            entries, err := repositories.Chat.Memories(ctx, chatID)
            if err != nil {
                return err
            }

            if err := repositories.Chat.DeleteMemoryEntries(ctx, forgetChapters(&chat, entries, messageID)); err != nil {
                return err
            }
        }

        chat.MemoryUsage = chat.MemoryUsage.Add(spentUsage(deleted))
        if err := repositories.Chat.UpdateCompaction(ctx, &chat); err != nil {
            return err
        }

        return repositories.Chat.Touch(ctx, chatID)
    })

    return deleted, err
}

func messagesToDelete(messages []model.ChatMessage, messageID int64, following bool) []model.ChatMessage {
    for index, message := range messages {
        if message.ID != messageID {
            continue
        }

        if following {
            return messages[index:]
        }

        return messages[index : index+1]
    }

    return nil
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

func (service *ChatService) deleteImages(ctx context.Context, userID int64, messages []model.ChatMessage) {
    if service.Media == nil {
        return
    }

    ownUploads := service.Media.PublicURL(fmt.Sprintf("u/%d/chat/", userID))
    for _, message := range messages {
        for _, imageURL := range message.Images {
            if !strings.HasPrefix(imageURL, ownUploads) {
                continue
            }

            if err := service.Media.Delete(ctx, imageURL); err != nil {
                slog.WarnContext(ctx, "chat: image delete failed", "chat_id", message.ChatID, "message_id", message.ID, "image_url", imageURL, "error", err)
            }
        }
    }
}
