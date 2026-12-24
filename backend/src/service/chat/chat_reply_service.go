package chat

// Owns: asking the model for a reply: send, regenerate, continue, and the prompt preview.
// Does not own: saving the result (chat_turn_service.go), the model loop (service/agent), loading the prompt (chat_prompt_service.go), HTTP/SSE framing (http/handlers/chat).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "log/slog"
    "net/http"
    "strings"
)

type LLMSource interface {
    Active(ctx context.Context, userID int64, sessionID string) (external.ReplyModel, error)
}

type WebSource interface {
    Client(ctx context.Context, userID int64) (*external.TavilyService, bool, error)
}

type ChatReplyService struct {
    Chats *repository.ChatRepository
    Storage *ChatStorageService
    Turns *ChatTurnService
    Prompt *ChatPromptService
    LLM LLMSource
    Web WebSource
    Media MediaSource
    Scenes *ChatSceneService
}

type SendInput struct {
    Content string
    Images []string
}

func (service *ChatReplyService) Reply(ctx context.Context, userID int64, chatID string, sendInput SendInput, events agent.ReplyEvents) (model.ChatMessage, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    images, err := OwnImages(service.Media, userID, sendInput.Images)
    if err != nil {
        return model.ChatMessage{}, err
    }

    if content := strings.TrimSpace(sendInput.Content); content != "" || len(images) > 0 {
        if err := service.Storage.AddMessage(ctx, &model.ChatMessage{ChatID: chatID, Role: model.RoleUser, Content: content, Images: images}); err != nil {
            return model.ChatMessage{}, fmt.Errorf("save user message: %w", err)
        }
    }

    return service.generate(ctx, chat, events, TurnReply)
}

func (service *ChatReplyService) Regenerate(ctx context.Context, userID int64, chatID string, events agent.ReplyEvents) (model.ChatMessage, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    return service.generate(ctx, chat, events, TurnRegenerate)
}

func (service *ChatReplyService) Continue(ctx context.Context, userID int64, chatID string, events agent.ReplyEvents) (model.ChatMessage, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    return service.generate(ctx, chat, events, TurnContinue)
}

func (service *ChatReplyService) Preview(ctx context.Context, userID int64, chatID string) (agent.BuiltPrompt, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
    if err != nil {
        return agent.BuiltPrompt{}, err
    }

    input, err := service.Prompt.Load(ctx, chat)
    if err != nil {
        return agent.BuiltPrompt{}, err
    }

    if !input.ShowDefinition {
        agent.RedactDefinition(&input)
    }

    return agent.Build(input), nil
}

func (service *ChatReplyService) generate(ctx context.Context, chat model.Chat, events agent.ReplyEvents, mode TurnMode) (model.ChatMessage, error) {
    replyModel, err := service.LLM.Active(ctx, chat.UserID, chat.ID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    last, _, err := service.Chats.LastMessage(ctx, chat.ID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    turn := Turn{Mode: mode, MessageID: last.ID, Base: last.Content}
    scene := service.Scenes.Begin(ctx, chat, replyModel, turn)
    defer scene.cancel()
    hasLast := last.Role == model.RoleAssistant
    rewritesNudge := mode == TurnRegenerate && hasLast && last.SilenceHours > 0
    if rewritesNudge {
        chat = nudgeLimits(chat)
    }

    input, err := service.Prompt.Load(ctx, chat)
    if err != nil {
        return model.ChatMessage{}, err
    }

    if rewritesNudge {
        input.SilenceHours = last.SilenceHours
    }

    switch mode {
    case TurnRegenerate:
        if hasLast && len(input.History) > 0 {
            input.History = input.History[:len(input.History)-1]
        }
    case TurnContinue:
        if !hasLast {
            return model.ChatMessage{}, &core.AppError{Message: "chat: there is no reply to continue", StatusCode: http.StatusBadRequest}
        }

        input.Continue = true
    }

    tools, err := service.toolsFor(ctx, chat, mode)
    if err != nil {
        return model.ChatMessage{}, err
    }

    input.ToolsOffered = len(tools.Definitions) > 0
    built := agent.Build(input)
    result, err := agent.RunReply(ctx, agent.ReplyRun{Model: replyModel, Messages: agent.SchemaMessages(built.Messages), Options: replyModel.Options(ReplyParams(chat)), Tools: tools, Events: events})
    if err != nil && (!result.Interrupted || strings.TrimSpace(result.Text) == "") {
        return model.ChatMessage{}, providerError(err)
    }

    saved, err := service.Turns.Save(context.WithoutCancel(ctx), chat.ID, turn, result)
    if err != nil || result.Interrupted || !scene.chat.SceneStatus {
        return saved, err
    }

    if err := events.OnWritten(); err != nil {
        slog.InfoContext(ctx, "chat: reader left before the scene was written", "chat_id", chat.ID, "error", err)
    }

    return service.Scenes.Finish(ctx, scene, saved), nil
}

func (service *ChatReplyService) toolsFor(ctx context.Context, chat model.Chat, mode TurnMode) (agent.Toolbox, error) {
    if !chat.WebTools || mode == TurnContinue {
        return agent.Toolbox{}, nil
    }

    client, ok, err := service.Web.Client(ctx, chat.UserID)
    if err != nil || !ok {
        return agent.Toolbox{}, err
    }

    return agent.WebToolbox(client), nil
}
