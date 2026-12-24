package chat

// Owns: writing the scene status and off-screen notes of the newest reply, storing them on that version, clearing the notes.
// Does not own: the scene of a reply being written (chat_scene_turn_service.go), what the model is asked (service/agent/scene_service.go).

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "log/slog"
    "net/http"
    "strings"
    "time"
)

const (
    maxSceneMessages = 6
    minStoryMessages = 20
    sceneTimeout = 2 * time.Minute
)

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
    if last.Scene != nil && (!chat.OffScreen || last.Scene.Story != "") {
        return last, nil
    }

    replyModel, err := service.LLM.Active(ctx, chat.UserID, chat.ID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    request, err := service.request(ctx, chat, messages)
    if err != nil {
        return model.ChatMessage{}, err
    }

    ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sceneTimeout)
    defer cancel()
    scene, usage, err := agent.WriteScene(ctx, replyModel, request)
    if err != nil {
        slog.WarnContext(ctx, "chat: scene status failed", "chat_id", chatID, "message_id", last.ID, "error", err)
        return model.ChatMessage{}, providerError(err)
    }

    return service.store(ctx, chatID, last, scene, usage)
}

func (service *ChatSceneService) request(ctx context.Context, chat model.Chat, messages []model.ChatMessage) (agent.SceneRequest, error) {
    previous, newest := sinceLastScene(messages)
    request := agent.SceneRequest{Previous: previous, Messages: newest}
    request.CharName, request.UserName = service.Memory.speakerNames(ctx, chat)
    if !chat.OffScreen {
        return request, nil
    }

    request.Messages = storyMessages(chat, messages, previous, len(newest))
    if previous != nil && previous.Story != "" {
        earlier := request.Messages[:len(request.Messages)-len(newest)]
        if last := len(earlier) - 1; last >= 0 && earlier[last].Scene != nil {
            earlier, request.Told = earlier[:last], earlier[last:]
        }

        request.Earlier, request.Messages = earlier, newest
    }

    var err error
    if request.Definition, err = service.definition(ctx, chat); err != nil {
        return agent.SceneRequest{}, err
    }

    request.Memory, err = service.memoryText(ctx, chat)
    return request, err
}

func (service *ChatSceneService) definition(ctx context.Context, chat model.Chat) (string, error) {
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

        for index := range messages {
            if messages[index].Scene == nil {
                continue
            }

            cleared = messages[index]
            cleared.Scene = withoutOffScreen(cleared.Scene)
            for version := range cleared.Swipes {
                cleared.Swipes[version].Scene = withoutOffScreen(cleared.Swipes[version].Scene)
            }

            if err := repositories.Chat.UpdateMessage(ctx, &cleared); err != nil {
                return err
            }
        }

        if cleared.ID != 0 {
            return nil
        }

        return &core.AppError{Message: "chat: there are no off-screen notes", StatusCode: http.StatusNotFound}
    })
    return cleared, err
}

func withoutOffScreen(scene *model.Scene) *model.Scene {
    if scene == nil {
        return nil
    }

    kept := *scene
    kept.OffScreen, kept.Story = nil, ""
    return &kept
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

        current, ok, err := repositories.Chat.FindMessage(ctx, chatID, described.ID)
        if err != nil {
            return err
        }

        if !ok || current.SwipeIndex != described.SwipeIndex || current.Content != described.Content {
            refused = errTurnChanged
            return nil
        }

        swipe := current.Current()
        swipe.Scene = scene
        current.SetCurrent(swipe)
        described = current
        return repositories.Chat.UpdateMessage(ctx, &current)
    })
    if err != nil {
        return model.ChatMessage{}, err
    }

    return described, refused
}

func (service *ChatSceneService) memoryText(ctx context.Context, chat model.Chat) (string, error) {
    entries, err := service.Chats.Memories(ctx, chat.ID)
    if err != nil {
        return "", err
    }

    parts := []string{chat.MemorySummary}
    for _, entry := range entries {
        parts = append(parts, entry.Content)
    }

    return strings.TrimSpace(strings.Join(parts, "\n\n")), nil
}

func storyMessages(chat model.Chat, messages []model.ChatMessage, previous *model.Scene, sinceLast int) []model.ChatMessage {
    if previous != nil && previous.Story != "" {
        return messages[max(0, len(messages)-max(minStoryMessages, sinceLast)):]
    }

    uncovered := uncoveredMessages(chat, messages)
    budget := chat.ContextSize / 2
    for index := len(uncovered) - 1; index >= 0; index-- {
        budget -= agent.EstimateTokens(uncovered[index].Content)
        if budget < 0 && index < len(uncovered)-1 {
            return uncovered[index+1:]
        }
    }

    return uncovered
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
