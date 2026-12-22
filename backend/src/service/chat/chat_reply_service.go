package chat

// Owns: one reply turn: send, regenerate, continue, and the prompt preview.
// Does not own: the model loop (service/agent), loading the prompt (chat_prompt_service.go), HTTP/SSE framing (http/handlers/chat).

import (
    "context"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
    "strings"
    "unicode"
    "unicode/utf8"
)

type LLMSource interface {
    Active(ctx context.Context, userID int64) (external.ReplyModel, error)
}

type WebSource interface {
    Client(ctx context.Context, userID int64) (*external.TavilyService, bool, error)
}

type ChatReplyService struct {
    Chats *repository.ChatRepository
    Storage *ChatStorageService
    Prompt *ChatPromptService
    LLM LLMSource
    Web WebSource
    Media MediaSource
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

    return service.generate(ctx, chat, events, modeReply)
}

func (service *ChatReplyService) Regenerate(ctx context.Context, userID int64, chatID string, events agent.ReplyEvents) (model.ChatMessage, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    return service.generate(ctx, chat, events, modeRegenerate)
}

func (service *ChatReplyService) Continue(ctx context.Context, userID int64, chatID string, events agent.ReplyEvents) (model.ChatMessage, error) {
    chat, err := service.Storage.Owned(ctx, userID, chatID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    return service.generate(ctx, chat, events, modeContinue)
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

type genMode int

const (
    modeReply genMode = iota
    modeRegenerate
    modeContinue
)

func (service *ChatReplyService) generate(ctx context.Context, chat model.Chat, events agent.ReplyEvents, mode genMode) (model.ChatMessage, error) {
    replyModel, err := service.LLM.Active(ctx, chat.UserID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    var last model.ChatMessage
    hasLast := false
    if mode != modeReply {
        if last, hasLast, err = service.Chats.LastMessage(ctx, chat.ID); err != nil {
            return model.ChatMessage{}, err
        }

        hasLast = hasLast && last.Role == model.RoleAssistant
    }

    rewritesNudge := mode == modeRegenerate && hasLast && last.SilenceHours > 0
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
    case modeRegenerate:
        if hasLast && len(input.History) > 0 {
            input.History = input.History[:len(input.History)-1]
        }
    case modeContinue:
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
    if err != nil {
        return model.ChatMessage{}, providerError(err)
    }

    saveCtx := context.WithoutCancel(ctx)
    version := model.Swipe{Content: strings.TrimSpace(result.Text), Reasoning: strings.TrimSpace(result.Reasoning), Truncated: result.Truncated, Tools: result.Activities, Usage: result.Usage}

    switch {
    case mode == modeContinue:
        swipe := last.Current()
        swipe.Content = joinContinuation(swipe.Content, result.Text)
        if reasoning := strings.TrimSpace(result.Reasoning); reasoning != "" {
            swipe.Reasoning = strings.TrimSpace(swipe.Reasoning + "\n\n" + reasoning)
        }

        swipe.Truncated = result.Truncated
        swipe.Usage = swipe.Usage.Add(result.Usage)
        last.SetCurrent(swipe)
        if err := service.Storage.UpdateMessage(saveCtx, &last); err != nil {
            return model.ChatMessage{}, fmt.Errorf("save continuation: %w", err)
        }

        return last, nil
    case mode == modeRegenerate && hasLast:
        last.AddSwipe(version)
        if err := service.Storage.UpdateMessage(saveCtx, &last); err != nil {
            return model.ChatMessage{}, fmt.Errorf("save swipe: %w", err)
        }

        return last, nil
    }

    reply := model.ChatMessage{ChatID: chat.ID, Role: model.RoleAssistant, Content: version.Content, Reasoning: version.Reasoning, Truncated: version.Truncated, Tools: version.Tools, Usage: version.Usage}
    if err := service.Storage.AddMessage(saveCtx, &reply); err != nil {
        return model.ChatMessage{}, fmt.Errorf("save reply: %w", err)
    }

    return reply, nil
}

func (service *ChatReplyService) toolsFor(ctx context.Context, chat model.Chat, mode genMode) (agent.Toolbox, error) {
    if !chat.WebTools || mode == modeContinue {
        return agent.Toolbox{}, nil
    }

    client, ok, err := service.Web.Client(ctx, chat.UserID)
    if err != nil || !ok {
        return agent.Toolbox{}, err
    }

    return agent.WebToolbox(client), nil
}

func joinContinuation(previous, next string) string {
    if previous == "" {
        return strings.TrimSpace(next)
    }

    next = strings.TrimRight(next, " \t\r\n")
    if next == "" {
        return previous
    }

    first, _ := utf8.DecodeRuneInString(next)
    lastR, _ := utf8.DecodeLastRuneInString(previous)
    if unicode.IsSpace(first) || unicode.IsSpace(lastR) || unicode.IsPunct(first) {
        return previous + next
    }

    return previous + " " + next
}
