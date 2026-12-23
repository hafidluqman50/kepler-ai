package chat

// Owns: saving the result of one reply turn, exactly once, finished or stopped.
// Does not own: producing the reply (chat_reply_service.go).

import (
    "context"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "net/http"
    "strings"
    "unicode"
    "unicode/utf8"
)

const maxReasoningRunes = 64000

type TurnMode int

const (
    TurnReply TurnMode = iota
    TurnRegenerate
    TurnContinue
)

type Turn struct {
    Mode TurnMode
    MessageID int64
    Base string
}

type StopInput struct {
    Turn Turn
    Text string
    Reasoning string
}

var errTurnChanged = &core.AppError{Message: "chat: the chat changed while the reply was being written", StatusCode: http.StatusConflict}

type ChatTurnService struct {
    Detail *ChatService
    Chats *repository.ChatRepository
    Storage *ChatStorageService
    Transactions *repository.Transactions
}

func (service *ChatTurnService) Save(ctx context.Context, chatID string, turn Turn, result agent.ReplyResult) (model.ChatMessage, error) {
    var saved model.ChatMessage
    err := service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        if _, err := repositories.Chat.LockChat(ctx, chatID); err != nil {
            return err
        }

        last, ok, err := repositories.Chat.LastMessage(ctx, chatID)
        if err != nil {
            return err
        }

        if ok != (turn.MessageID != 0) || last.ID != turn.MessageID || last.Content != turn.Base {
            return errTurnChanged
        }

        saved = turnMessage(chatID, last, turn.Mode, result)
        if saved.ID == 0 {
            err = repositories.Chat.AddMessage(ctx, &saved)
        } else {
            err = repositories.Chat.UpdateMessage(ctx, &saved)
        }

        if err != nil {
            return err
        }

        return repositories.Chat.Touch(ctx, chatID)
    })
    if err != nil {
        return model.ChatMessage{}, fmt.Errorf("save turn: %w", err)
    }

    return saved, nil
}

func (service *ChatTurnService) Stop(ctx context.Context, userID int64, chatID string, input StopInput) (ChatDetail, error) {
    if _, err := service.Storage.Owned(ctx, userID, chatID); err != nil {
        return ChatDetail{}, err
    }

    if strings.TrimSpace(input.Text) == "" {
        return ChatDetail{}, &core.AppError{Message: "chat: there is no text to keep", StatusCode: http.StatusBadRequest}
    }

    if utf8.RuneCountInString(input.Text) > MaxMessageRunes || utf8.RuneCountInString(input.Reasoning) > maxReasoningRunes {
        return ChatDetail{}, &core.AppError{Message: "chat: message is too long", StatusCode: http.StatusBadRequest}
    }

    turn := input.Turn
    if turn.Mode == TurnReply {
        last, ok, err := service.Chats.LastMessage(ctx, chatID)
        if err != nil {
            return ChatDetail{}, err
        }

        if !ok || last.Role != model.RoleUser {
            return service.Detail.Get(ctx, userID, chatID)
        }

        turn.MessageID, turn.Base = last.ID, last.Content
    }

    _, err := service.Save(ctx, chatID, turn, agent.ReplyResult{
        Text: input.Text, Reasoning: input.Reasoning, Truncated: true,
        Usage: model.TokenUsage{Output: agent.EstimateTokens(input.Text), Estimated: true},
    })
    if err != nil && !errors.Is(err, errTurnChanged) {
        return ChatDetail{}, err
    }

    return service.Detail.Get(ctx, userID, chatID)
}

func turnMessage(chatID string, last model.ChatMessage, mode TurnMode, result agent.ReplyResult) model.ChatMessage {
    reasoning := strings.TrimSpace(result.Reasoning)
    if mode == TurnContinue && last.Role == model.RoleAssistant {
        swipe := last.Current()
        swipe.Content = joinContinuation(swipe.Content, result.Text)
        if reasoning != "" {
            swipe.Reasoning = strings.TrimSpace(swipe.Reasoning + "\n\n" + reasoning)
        }

        swipe.Truncated = result.Truncated
        swipe.Usage = swipe.Usage.Add(result.Usage)
        swipe.Scene = nil
        last.SetCurrent(swipe)
        return last
    }

    version := model.Swipe{Content: strings.TrimSpace(result.Text), Reasoning: reasoning, Truncated: result.Truncated, Tools: result.Activities, Usage: result.Usage}
    if mode == TurnRegenerate && last.Role == model.RoleAssistant {
        last.AddSwipe(version)
        return last
    }

    return model.ChatMessage{
        ChatID: chatID, Role: model.RoleAssistant, Content: version.Content, Reasoning: version.Reasoning,
        Truncated: version.Truncated, Tools: version.Tools, Usage: version.Usage,
    }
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
