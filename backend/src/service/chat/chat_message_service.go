package chat

// Owns: editing, choosing a version of, and deleting messages, with chapters, totals and images kept consistent.
// Does not own: writing chapters (chat_memory_service.go), the bucket (service/external).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "log/slog"
    "net/http"
    "strings"
    "unicode/utf8"
)

const MaxMessageRunes = 16000

type ChatMessageService struct {
    Chats *ChatService
    Messages *repository.ChatRepository
    Storage *ChatStorageService
    Media MediaSource
    Transactions *repository.Transactions
}

func (service *ChatMessageService) Edit(ctx context.Context, userID int64, chatID string, messageID int64, content string) (model.ChatMessage, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    message, ok, err := service.Messages.FindMessage(ctx, chat.ID, messageID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    if !ok {
        return model.ChatMessage{}, &core.AppError{Message: "chat: message not found", StatusCode: http.StatusNotFound}
    }

    content = strings.TrimSpace(content)
    if content == "" && (message.Role != model.RoleUser || len(message.Images) == 0) {
        return model.ChatMessage{}, &core.AppError{Message: "chat: message is empty", StatusCode: http.StatusBadRequest}
    }

    if utf8.RuneCountInString(content) > MaxMessageRunes {
        return model.ChatMessage{}, &core.AppError{Message: "chat: message is too long", StatusCode: http.StatusBadRequest}
    }

    if message.Role == model.RoleAssistant {
        swipe := message.Current()
        swipe.Content = content
        message.SetCurrent(swipe)
    } else {
        message.Content = content
    }

    if err := service.Storage.UpdateMessage(ctx, &message); err != nil {
        return model.ChatMessage{}, err
    }

    return message, nil
}

func (service *ChatMessageService) SelectSwipe(ctx context.Context, userID int64, chatID string, messageID int64, index int) (model.ChatMessage, error) {
    if _, err := service.Storage.Owned(ctx, userID, chatID); err != nil {
        return model.ChatMessage{}, err
    }

    last, ok, err := service.Messages.LastMessage(ctx, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    if !ok || last.ID != messageID || last.Role != model.RoleAssistant {
        return model.ChatMessage{}, &core.AppError{Message: "chat: only the newest reply can be swiped", StatusCode: http.StatusBadRequest}
    }

    if index < 0 || index >= len(last.Swipes) {
        return model.ChatMessage{}, &core.AppError{Message: "chat: swipe index out of range", StatusCode: http.StatusBadRequest}
    }

    last.Select(index)
    if err := service.Storage.UpdateMessage(ctx, &last); err != nil {
        return model.ChatMessage{}, err
    }

    return last, nil
}

func (service *ChatMessageService) Delete(ctx context.Context, userID int64, chatID string, messageID int64, following bool) (ChatDetail, error) {
    if _, err := service.Storage.Owned(ctx, userID, chatID); err != nil {
        return ChatDetail{}, err
    }

    deleted, err := service.deleteRows(ctx, chatID, messageID, following)
    if err != nil {
        return ChatDetail{}, err
    }

    service.deleteImages(context.WithoutCancel(ctx), userID, deleted)
    return service.Chats.Get(ctx, userID, chatID)
}

func (service *ChatMessageService) deleteRows(ctx context.Context, chatID string, messageID int64, following bool) ([]model.ChatMessage, error) {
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
            return &core.AppError{Message: "chat: message not found", StatusCode: http.StatusNotFound}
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

func (service *ChatMessageService) deleteImages(ctx context.Context, userID int64, messages []model.ChatMessage) {
    if service.Media == nil {
        return
    }

    ownUploads := service.Media.PublicURL(fmt.Sprintf("u/%d/chat/", userID))
    for _, message := range messages {
        for _, imageURL := range message.Images {
            if !strings.HasPrefix(imageURL, ownUploads) {
                continue
            }

            used, err := service.Messages.ImageInUse(ctx, userID, imageURL)
            if err != nil {
                slog.WarnContext(ctx, "chat: image use check failed", "chat_id", message.ChatID, "message_id", message.ID, "image_url", imageURL, "error", err)
            }

            if err != nil || used {
                continue
            }

            if err := service.Media.Delete(ctx, imageURL); err != nil {
                slog.WarnContext(ctx, "chat: image delete failed", "chat_id", message.ChatID, "message_id", message.ID, "image_url", imageURL, "error", err)
            }
        }
    }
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
