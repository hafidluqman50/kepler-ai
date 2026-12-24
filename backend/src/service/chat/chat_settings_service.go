package chat

// Owns: the settings of one chat and their limits.
// Does not own: what the settings mean to the provider (chat_provider_service.go).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "net/http"
)

const MaxContextSize = 1000000

type ChatSettingsService struct {
    Chats *repository.ChatRepository
    Personas *repository.PersonaRepository
    Storage *ChatStorageService
}

type SettingsInput struct {
    PersonaID *int64
    Temperature *float64
    MaxTokens *int
    ContextSize *int
    TopP *float64
    TopK *int
    RepetitionPenalty *float64
    FrequencyPenalty *float64
    AuthorNote *string
    AuthorNoteDepth *int
    ReplyLength *string
    Reasoning *string
    WebTools *bool
    AutoMemory *bool
    SceneStatus *bool
    OffScreen *bool
    NudgeAfterHours *int
}

func (service *ChatSettingsService) Update(ctx context.Context, userID int64, chatID string, settingsInput SettingsInput) (model.Chat, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
    if err != nil {
        return model.Chat{}, err
    }

    if settingsInput.PersonaID != nil {
        if _, ok, err := service.Personas.FindOwned(ctx, userID, *settingsInput.PersonaID); err != nil || !ok {
            return model.Chat{}, &core.AppError{Message: "chat: persona not found", StatusCode: http.StatusBadRequest}
        }

        chat.PersonaID = settingsInput.PersonaID
    }

    setFloat := func(target *float64, value *float64, low, high float64, name string) error {
        if value == nil {
            return nil
        }

        if *value < low || *value > high {
            return &core.AppError{StatusCode: http.StatusBadRequest, Message: fmt.Sprintf("chat: %s must be between %g and %g", name, low, high)}
        }

        *target = *value
        return nil
    }

    setInt := func(target *int, value *int, low, high int, name string) error {
        if value == nil {
            return nil
        }

        if *value < low || *value > high {
            return &core.AppError{StatusCode: http.StatusBadRequest, Message: fmt.Sprintf("chat: %s must be between %d and %d", name, low, high)}
        }

        *target = *value
        return nil
    }

    for _, err := range []error{
        setFloat(&chat.Temperature, settingsInput.Temperature, 0, 2, "temperature"),
        setInt(&chat.MaxTokens, settingsInput.MaxTokens, 0, 8000, "max_tokens"),
        setInt(&chat.ContextSize, settingsInput.ContextSize, 2000, MaxContextSize, "context_size"),
        setFloat(&chat.TopP, settingsInput.TopP, 0, 1, "top_p"),
        setInt(&chat.TopK, settingsInput.TopK, 0, 500, "top_k"),
        setFloat(&chat.RepetitionPenalty, settingsInput.RepetitionPenalty, 1, 2, "repetition_penalty"),
        setFloat(&chat.FrequencyPenalty, settingsInput.FrequencyPenalty, 0, 2, "frequency_penalty"),
        setInt(&chat.AuthorNoteDepth, settingsInput.AuthorNoteDepth, 0, 50, "author_note_depth"),
    } {
        if err != nil {
            return model.Chat{}, err
        }
    }

    if settingsInput.AuthorNote != nil {
        chat.AuthorNote = *settingsInput.AuthorNote
    }

    if settingsInput.ReplyLength != nil {
        if !agent.IsReplyLength(*settingsInput.ReplyLength) {
            return model.Chat{}, &core.AppError{Message: "chat: reply_length must be short, medium or long", StatusCode: http.StatusBadRequest}
        }

        chat.ReplyLength = *settingsInput.ReplyLength
    }

    if settingsInput.Reasoning != nil {
        switch *settingsInput.Reasoning {
        case "off", "low", "medium", "high":
            chat.Reasoning = *settingsInput.Reasoning
        default:
            return model.Chat{}, &core.AppError{Message: "chat: reasoning must be off, low, medium or high", StatusCode: http.StatusBadRequest}
        }
    }

    if settingsInput.WebTools != nil {
        chat.WebTools = *settingsInput.WebTools
    }

    if settingsInput.AutoMemory != nil {
        chat.AutoMemory = *settingsInput.AutoMemory
    }

    if settingsInput.SceneStatus != nil {
        chat.SceneStatus = *settingsInput.SceneStatus
    }

    if settingsInput.OffScreen != nil {
        chat.OffScreen = *settingsInput.OffScreen
    }

    if settingsInput.NudgeAfterHours != nil {
        switch *settingsInput.NudgeAfterHours {
        case 0, 6, 24, 72:
            chat.NudgeAfterHours = *settingsInput.NudgeAfterHours
        default:
            return model.Chat{}, &core.AppError{Message: "chat: nudge_after_hours must be 0, 6, 24 or 72", StatusCode: http.StatusBadRequest}
        }
    }

    if err := service.Chats.Update(ctx, &chat); err != nil {
        return model.Chat{}, err
    }

    return chat, nil
}
