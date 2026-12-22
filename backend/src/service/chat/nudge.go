package chat

// Owns: the message a character writes on its own after a silence: which chats, once per silence, saving it.
// Does not own: the schedule (vercel.json), the note's wording and place (prompt_builder.go).

import (
    "context"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "log/slog"
    "strings"
    "sync"
    "time"
)

const (
    NudgeBatch = 10
    nudgeWorkers = 3
    nudgeTokens = 1000
    nudgeTimeout = 55 * time.Second
    nudgeWindow = 240 * time.Second
)

var errChatMoved = errors.New("chat: changed while the character was writing")

type NudgeReport struct {
    Written int `json:"written"`
    Skipped int `json:"skipped"`
    Failed int `json:"failed"`
}

func (service *ChatService) SendNudges(ctx context.Context, now time.Time) (NudgeReport, error) {
    candidates, err := service.Chats.NudgeCandidates(ctx, now, NudgeBatch)
    if err != nil {
        return NudgeReport{}, fmt.Errorf("chat: load silent chats: %w", err)
    }

    started := time.Now()
    outcomes := make([]error, len(candidates))
    slots := make(chan struct{}, nudgeWorkers)
    var workers sync.WaitGroup
    for index, candidate := range candidates {
        slots <- struct{}{}
        if time.Since(started) > nudgeWindow {
            <-slots
            outcomes[index] = errChatMoved
            continue
        }

        workers.Add(1)
        go func() {
            defer workers.Done()
            defer func() { <-slots }()
            outcomes[index] = service.nudge(ctx, candidate, now)
        }()
    }

    workers.Wait()
    report := NudgeReport{}
    for index, outcome := range outcomes {
        switch {
        case outcome == nil:
            report.Written++
        case errors.Is(outcome, errChatMoved):
            report.Skipped++
        default:
            report.Failed++
            slog.WarnContext(ctx, "chat: nudge failed", "chat_id", candidates[index].ChatID, "error", outcome)
        }
    }

    return report, nil
}

func (service *ChatService) nudge(ctx context.Context, candidate repository.NudgeCandidate, now time.Time) error {
    claimed, err := service.Chats.ClaimNudge(ctx, candidate.ChatID, candidate.MessageID)
    if err != nil {
        return err
    }

    if !claimed {
        return errChatMoved
    }

    chat, err := service.owned(ctx, candidate.UserID, candidate.ChatID)
    if err != nil {
        return err
    }

    message, err := service.writeNudge(ctx, chat, max(1, int(now.Sub(candidate.MessageAt).Hours())))
    if err != nil {
        return err
    }

    return service.saveNudge(ctx, chat, candidate.MessageID, &message)
}

func (service *ChatService) writeNudge(ctx context.Context, chat model.Chat, silenceHours int) (model.ChatMessage, error) {
    ctx, cancel := context.WithTimeout(ctx, nudgeTimeout)
    defer cancel()
    replyModel, err := service.LLM.Active(ctx, chat.UserID)
    if err != nil {
        return model.ChatMessage{}, err
    }

    chat = nudgeLimits(chat)
    input, err := service.promptInput(ctx, chat)
    if err != nil {
        return model.ChatMessage{}, err
    }

    input.SilenceHours = silenceHours
    result, err := RunReply(ctx, ReplyRun{Model: replyModel, Messages: SchemaMessages(Build(input).Messages), Options: ModelOptions(chat, replyModel)})
    if err != nil {
        return model.ChatMessage{}, err
    }

    content := strings.TrimSpace(result.Text)
    if content == "" {
        return model.ChatMessage{}, errors.New("chat: the model returned no text")
    }

    return model.ChatMessage{
        ChatID: chat.ID, Role: model.RoleAssistant, Content: content, Reasoning: strings.TrimSpace(result.Reasoning),
        Truncated: result.Truncated, Usage: result.Usage, SilenceHours: silenceHours,
    }, nil
}

func (service *ChatService) saveNudge(ctx context.Context, chat model.Chat, afterMessageID int64, message *model.ChatMessage) error {
    return service.Transactions.Run(ctx, func(repositories *repository.Registry) error {
        current, err := repositories.Chat.LockChat(ctx, chat.ID)
        if err != nil {
            return err
        }

        last, ok, err := repositories.Chat.LastMessage(ctx, chat.ID)
        if err != nil {
            return err
        }

        if !ok || last.ID != afterMessageID || !current.UpdatedAt.Equal(chat.UpdatedAt) {
            return errChatMoved
        }

        if err := repositories.Chat.AddMessage(ctx, message); err != nil {
            return err
        }

        return repositories.Chat.Touch(ctx, chat.ID)
    })
}

func nudgeLimits(chat model.Chat) model.Chat {
    chat.MaxTokens, chat.Reasoning, chat.WebTools, chat.ReplyLength = nudgeTokens, "off", false, ""
    return chat
}
