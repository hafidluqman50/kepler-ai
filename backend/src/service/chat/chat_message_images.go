package chat

// Owns: which image URLs a message may carry.
// Does not own: uploading (service/upload), deleting objects (chat_message_service.go).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "net/http"
    "strings"
)

const maxImages = 4

type MediaSource interface {
    PublicURL(key string) string
    Delete(ctx context.Context, objectURL string) error
}

func OwnImages(media MediaSource, userID int64, urls []string) (model.Images, error) {
    if len(urls) == 0 {
        return model.Images{}, nil
    }

    if len(urls) > maxImages {
        return nil, &apperr.AppError{Message: fmt.Sprintf("chat: attach at most %d images", maxImages), StatusCode: http.StatusBadRequest}
    }

    if media == nil {
        return nil, &apperr.AppError{Message: "chat: image uploads are not configured", StatusCode: http.StatusServiceUnavailable}
    }

    prefix := media.PublicURL(fmt.Sprintf("u/%d/chat/", userID))
    images := model.Images{}
    for _, imageURL := range urls {
        imageURL = strings.TrimSpace(imageURL)
        if !strings.HasPrefix(imageURL, prefix) || strings.ContainsAny(imageURL[len(prefix):], "/?#") {
            return nil, &apperr.AppError{Message: "chat: images must be your own chat uploads", StatusCode: http.StatusBadRequest}
        }

        images = append(images, imageURL)
    }

    return images, nil
}
