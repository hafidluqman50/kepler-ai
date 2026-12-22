package chat

// Owns: starting, listing and opening chats.
// Does not own: replies, messages, memory and settings (their own services in this package).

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

type ChatService struct {
    Chats *repository.ChatRepository
    Characters *repository.CharacterRepository
    Personas *repository.PersonaRepository
    Storage *ChatStorageService
    Memory *ChatMemoryService
    Images *ChatImageService
    Transactions *repository.Transactions
}

type StartInput struct {
    CharacterID string
    PersonaID *int64
    GreetingIndex int
}

func (service *ChatService) Start(ctx context.Context, userID int64, startInput StartInput) (model.Chat, error) {
    character, ok, err := service.Characters.FindWithDefinition(ctx, startInput.CharacterID)
    if err != nil {
        return model.Chat{}, err
    }

    if !ok || (!character.IsPublic && character.CreatorID != userID) {
        return model.Chat{}, &core.AppError{Message: "chat: not found", StatusCode: http.StatusNotFound}
    }

    personaID := startInput.PersonaID
    if personaID != nil {
        if _, ok, err := service.Personas.FindOwned(ctx, userID, *personaID); err != nil || !ok {
            return model.Chat{}, &core.AppError{Message: "chat: persona not found", StatusCode: http.StatusBadRequest}
        }
    } else if defaultPersona, ok, err := service.Personas.FindDefault(ctx, userID); err == nil && ok {
        personaID = &defaultPersona.ID
    }

    chat := model.Chat{
        UserID: userID, CharacterID: character.ID, PersonaID: personaID, Title: character.PromptName(),
        Temperature: 0.9, MaxTokens: 600, ContextSize: 32000, TopP: 0.95, RepetitionPenalty: 1.1, Reasoning: "off",
        AuthorNoteDepth: 4, ReplyLength: "medium", AutoMemory: true,
    }

    var first *model.ChatMessage
    if len(character.Greetings) > 0 {
        index := startInput.GreetingIndex
        if index < 0 || index >= len(character.Greetings) {
            index = 0
        }

        first = greetingMessage(character.Greetings, index)
    }

    err = service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if err := repositories.Chat.Create(ctx, &chat); err != nil {
            return err
        }

        if first == nil {
            return nil
        }

        first.ChatID = chat.ID
        return repositories.Chat.AddMessage(ctx, first)
    })

    if err != nil {
        return model.Chat{}, fmt.Errorf("chat: create chat: %w", err)
    }

    return chat, nil
}

func (service *ChatService) List(ctx context.Context, userID int64, filter repository.ChatFilter) ([]repository.ChatSummary, error) {
    return service.Chats.Summaries(ctx, userID, filter)
}

func (service *ChatService) ChattedCharacters(ctx context.Context, userID int64, query, sort string) ([]repository.CharacterChats, error) {
    switch sort {
    case "", "latest", "most", "name":
    default:
        return nil, &core.AppError{Message: "chat: sort must be latest, most or name", StatusCode: http.StatusBadRequest}
    }

    return service.Chats.CharacterGroups(ctx, userID, query, sort)
}

func (service *ChatService) Delete(ctx context.Context, userID int64, chatID string) error {
    if _, err := service.Storage.Owned(ctx, userID, chatID); err != nil {
        return err
    }

    messages, err := service.Chats.Messages(ctx, chatID)
    if err != nil {
        return err
    }

    deleted, err := service.Chats.DeleteOwned(ctx, userID, chatID)
    if err != nil {
        return fmt.Errorf("chat: delete chat: %w", err)
    }

    if !deleted {
        return &core.AppError{Message: "chat: not found", StatusCode: http.StatusNotFound}
    }

    service.Images.DeleteUnused(context.WithoutCancel(ctx), userID, messages)
    return nil
}

type ChatDetail struct {
    Chat model.Chat `json:"chat"`
    Messages []model.ChatMessage `json:"messages"`
    Memory MemoryState `json:"memory"`
    Totals ChatTotals `json:"totals"`
}

func (service *ChatService) Get(ctx context.Context, userID int64, chatID string) (ChatDetail, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
    if err != nil {
        return ChatDetail{}, err
    }

    msgs, err := service.Chats.Messages(ctx, chatID)
    if err != nil {
        return ChatDetail{}, err
    }

    msgs = service.repairGreeting(ctx, chat, msgs)
    if len(msgs) > 0 && msgs[len(msgs)-1].ID > chat.ReadUntil {
        if err := service.Chats.MarkRead(ctx, chat.ID, msgs[len(msgs)-1].ID); err != nil {
            slog.WarnContext(ctx, "chat: mark read failed", "chat_id", chat.ID, "error", err)
        }
    }

    memory, err := service.Memory.State(ctx, chat, msgs)
    if err != nil {
        return ChatDetail{}, err
    }

    return ChatDetail{Chat: chat, Messages: msgs, Memory: memory, Totals: Totals(msgs, chat.MemoryUsage)}, nil
}

func (service *ChatService) repairGreeting(ctx context.Context, chat model.Chat, messages []model.ChatMessage) []model.ChatMessage {
    if len(messages) != 1 || messages[0].Role != model.RoleAssistant || len(messages[0].Swipes) > 0 {
        return messages
    }

    character, ok, err := service.Characters.FindWithDefinition(ctx, chat.CharacterID)
    if err != nil || !ok || len(character.Greetings) < 2 {
        if err != nil {
            slog.Warn("greeting repair skipped", "chat_id", chat.ID, "error", err)
        }

        return messages
    }

    index := -1
    for greetingIndex, greeting := range character.Greetings {
        if strings.TrimSpace(greeting.Content) == strings.TrimSpace(messages[0].Content) {
            index = greetingIndex
            break
        }
    }

    if index < 0 {
        return messages
    }

    repaired := greetingMessage(character.Greetings, index)
    repaired.ID, repaired.ChatID, repaired.CreatedAt = messages[0].ID, messages[0].ChatID, messages[0].CreatedAt
    if err := service.Storage.UpdateMessage(ctx, repaired); err != nil {
        slog.Warn("greeting repair failed", "chat_id", chat.ID, "error", err)
        return messages
    }

    return []model.ChatMessage{*repaired}
}

func greetingMessage(greetings []model.CharacterGreeting, index int) *model.ChatMessage {
    message := &model.ChatMessage{Role: model.RoleAssistant}
    if len(greetings) == 1 {
        message.Content = greetings[0].Content
        return message
    }

    for _, greeting := range greetings {
        message.Swipes = append(message.Swipes, model.Swipe{Content: greeting.Content})
    }

    message.Select(index)
    return message
}
