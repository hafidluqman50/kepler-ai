package chat

// Owns: which image URLs a message may carry, and removing uploads no message shows anymore.
// Does not own: uploading (service/upload), the bucket (service/external/storage_service.go).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "log/slog"
    "net/http"
    "strings"
)

const maxImages = 4

type MediaSource interface {
    PublicURL(key string) string
    Delete(ctx context.Context, objectURL string) error
}

type ChatImageService struct {
    Chats *repository.ChatRepository
    Media MediaSource
}

func (service *ChatImageService) DeleteUnused(ctx context.Context, userID int64, messages []model.ChatMessage) {
    if service.Media == nil {
        return
    }

    ownUploads := service.Media.PublicURL(fmt.Sprintf("u/%d/chat/", userID))
    for _, message := range messages {
        for _, imageURL := range message.Images {
            if !strings.HasPrefix(imageURL, ownUploads) {
                continue
            }

            used, err := service.Chats.ImageInUse(ctx, userID, imageURL)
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

func OwnImages(media MediaSource, userID int64, urls []string) (model.Images, error) {
    if len(urls) == 0 {
        return model.Images{}, nil
    }

    if len(urls) > maxImages {
        return nil, &core.AppError{Message: fmt.Sprintf("chat: attach at most %d images", maxImages), StatusCode: http.StatusBadRequest}
    }

    if media == nil {
        return nil, &core.AppError{Message: "chat: image uploads are not configured", StatusCode: http.StatusServiceUnavailable}
    }

    prefix := media.PublicURL(fmt.Sprintf("u/%d/chat/", userID))
    images := model.Images{}
    for _, imageURL := range urls {
        imageURL = strings.TrimSpace(imageURL)
        if !strings.HasPrefix(imageURL, prefix) || strings.ContainsAny(imageURL[len(prefix):], "/?#") {
            return nil, &core.AppError{Message: "chat: images must be your own chat uploads", StatusCode: http.StatusBadRequest}
        }

        images = append(images, imageURL)
    }

    return images, nil
}
