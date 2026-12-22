package chat

// Owns: the ownership check, and message writes that also move the chat to the top.
// Does not own: queries (repository), what a message contains (the services in this package).

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "net/http"
)

type ChatStorage struct {
    Chats *repository.ChatRepository
    Transactions *repository.Transactions
}

func (storage *ChatStorage) Owned(ctx context.Context, userID int64, chatID string) (model.Chat, error) {
    chat, ok, err := storage.Chats.FindOwned(ctx, userID, chatID)
    if err != nil {
        return model.Chat{}, err
    }

    if !ok {
        return model.Chat{}, &apperr.AppError{Message: "chat: not found", StatusCode: http.StatusNotFound}
    }

    return chat, nil
}

func (storage *ChatStorage) AddMessage(ctx context.Context, message *model.ChatMessage) error {
    return storage.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if err := repositories.Chat.AddMessage(ctx, message); err != nil {
            return err
        }

        return repositories.Chat.Touch(ctx, message.ChatID)
    })
}

func (storage *ChatStorage) UpdateMessage(ctx context.Context, message *model.ChatMessage) error {
    return storage.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if err := repositories.Chat.UpdateMessage(ctx, message); err != nil {
            return err
        }

        return repositories.Chat.Touch(ctx, message.ChatID)
    })
}
