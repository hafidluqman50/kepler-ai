package chat

// Owns: writing the scene status and off-screen notes of the newest reply, storing them on that version, clearing the notes.
// Does not own: what the model is asked (service/agent/scene_service.go).

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "log/slog"
    "net/http"
)

const maxSceneMessages = 6

type ChatSceneService struct {
    Chats *repository.ChatRepository
    Characters *repository.CharacterRepository
    Storage *ChatStorageService
    Memory *ChatMemoryService
    LLM LLMSource
    Transactions *repository.Transactions
}

func (service *ChatSceneService) Refresh(ctx context.Context, userID int64, chatID string) (model.ChatMessage, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    if !chat.SceneStatus {
        return model.ChatMessage{}, &core.AppError{Message: "chat: scene status is off", StatusCode: http.StatusBadRequest}
    }

    messages, err := service.Chats.Messages(ctx, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    if len(messages) == 0 || messages[len(messages)-1].Role != model.RoleAssistant {
        return model.ChatMessage{}, &core.AppError{Message: "chat: there is no reply to describe yet", StatusCode: http.StatusBadRequest}
    }

    last := messages[len(messages)-1]
    if last.Scene != nil {
        return last, nil
    }

    replyModel, err := service.LLM.Active(ctx, chat.UserID, chat.ID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    previous, newest := sinceLastScene(messages)
    charName, userName := service.Memory.speakerNames(ctx, chat)
    definition, err := service.definition(ctx, chat)
    if err != nil {
        return model.ChatMessage{}, err
    }

    scene, usage, err := agent.WriteScene(ctx, replyModel, agent.SceneRequest{Previous: previous, Messages: newest, CharName: charName, UserName: userName, Definition: definition})
    if err != nil {
        slog.WarnContext(ctx, "chat: scene status failed", "chat_id", chatID, "message_id", last.ID, "error", err)
        return model.ChatMessage{}, providerError(err)
    }

    return service.store(ctx, chatID, last, scene, usage)
}

func (service *ChatSceneService) definition(ctx context.Context, chat model.Chat) (string, error) {
    if !chat.OffScreen {
        return "", nil
    }

    character, ok, err := service.Characters.FindWithDefinition(ctx, chat.CharacterID)
    if err != nil {
        return "", err
    }

    if !ok {
        return "", &core.AppError{Message: "chat: not found", StatusCode: http.StatusNotFound}
    }

    return character.PromptName() + "\n" + character.Personality + "\n\n" + character.Scenario, nil
}

func (service *ChatSceneService) ClearOffScreen(ctx context.Context, userID int64, chatID string) (model.ChatMessage, error) {
    if _, err := service.Storage.Owned(ctx, userID, chatID); err != nil {
        return model.ChatMessage{}, err
    }

    var cleared model.ChatMessage
    err := service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if _, err := repositories.Chat.LockChat(ctx, chatID); err != nil {
            return err
        }

        messages, err := repositories.Chat.Messages(ctx, chatID)
        if err != nil {
            return err
        }

        for index := len(messages) - 1; index >= 0; index-- {
            if messages[index].Scene == nil {
                continue
            }

            swipe := messages[index].Current()
            scene := *swipe.Scene
            scene.OffScreen = nil
            swipe.Scene = &scene
            messages[index].SetCurrent(swipe)
            cleared = messages[index]
            return repositories.Chat.UpdateMessage(ctx, &cleared)
        }

        return &core.AppError{Message: "chat: there are no off-screen notes", StatusCode: http.StatusNotFound}
    })
    return cleared, err
}

func (service *ChatSceneService) store(ctx context.Context, chatID string, described model.ChatMessage, scene *model.Scene, usage model.TokenUsage) (model.ChatMessage, error) {
    var refused error
    err := service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        locked, err := repositories.Chat.LockChat(ctx, chatID)
        if err != nil {
            return err
        }

        locked.MemoryUsage = locked.MemoryUsage.Add(usage)
        if err := repositories.Chat.UpdateCompaction(ctx, &locked); err != nil {
            return err
        }

        if scene == nil {
            slog.WarnContext(ctx, "chat: scene status unreadable", "chat_id", chatID, "message_id", described.ID)
            refused = &core.AppError{Message: "chat: the model returned an unreadable scene status", StatusCode: http.StatusBadGateway}
            return nil
        }

        last, ok, err := repositories.Chat.LastMessage(ctx, chatID)
        if err != nil {
            return err
        }

        if !ok || last.ID != described.ID || last.SwipeIndex != described.SwipeIndex || last.Content != described.Content {
            refused = errTurnChanged
            return nil
        }

        swipe := last.Current()
        swipe.Scene = scene
        last.SetCurrent(swipe)
        described = last
        return repositories.Chat.UpdateMessage(ctx, &last)
    })
    if err != nil {
        return model.ChatMessage{}, err
    }

    return described, refused
}

func sinceLastScene(messages []model.ChatMessage) (*model.Scene, []model.ChatMessage) {
    oldest := max(0, len(messages)-maxSceneMessages)
    for index := len(messages) - 2; index >= 0; index-- {
        if messages[index].Scene != nil {
            return messages[index].Scene, messages[max(oldest, index+1):]
        }
    }

    return nil, messages[oldest:]
}
