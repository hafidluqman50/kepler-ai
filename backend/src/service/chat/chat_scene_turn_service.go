package chat

// Owns: having scene and off-screen notes ready together with a reply: begin with it, finish right after its text.
// Does not own: a reply that ended without a scene (chat_scene_service.go), what the model is asked (service/agent).

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "log/slog"
    "net/http"
    "slices"
    "time"
)

const settleTimeout = 45 * time.Second

var errNoStoryYet = &core.AppError{Message: "chat: there is no message before this reply", StatusCode: http.StatusBadRequest}

// Tier: per-request.
type sceneTurn struct {
    chat model.Chat
    replyModel external.ReplyModel
    notes chan sceneNotes
    cancel context.CancelFunc
}

type sceneNotes struct {
    request agent.SceneRequest
    scene *model.Scene
    usage model.TokenUsage
    err error
}

func (service *ChatSceneService) Begin(ctx context.Context, chat model.Chat, replyModel external.ReplyModel, replyTurn Turn) *sceneTurn {
    ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sceneTimeout)
    turn := &sceneTurn{chat: chat, replyModel: replyModel, notes: make(chan sceneNotes, 1), cancel: cancel}
    if chat.SceneStatus {
        go func() { turn.notes <- service.writeNotes(ctx, turn, replyTurn) }()
    }

    return turn
}

func (service *ChatSceneService) writeNotes(ctx context.Context, turn *sceneTurn, replyTurn Turn) sceneNotes {
    messages, err := service.Chats.Messages(ctx, turn.chat.ID)
    if err != nil {
        return sceneNotes{err: err}
    }

    messages = slices.DeleteFunc(messages, func(message model.ChatMessage) bool {
        rewritten := message.ID == replyTurn.MessageID && replyTurn.Mode != TurnReply && message.Role == model.RoleAssistant
        return message.ID > replyTurn.MessageID || rewritten
    })

    if len(messages) == 0 {
        return sceneNotes{err: errNoStoryYet}
    }

    request, err := service.request(ctx, turn.chat, messages)
    if err != nil || !turn.chat.OffScreen {
        return sceneNotes{request: request, err: err}
    }

    request.Ahead = true
    scene, usage, err := agent.WriteScene(ctx, turn.replyModel, request)
    return sceneNotes{request: request, scene: scene, usage: usage, err: err}
}

func (service *ChatSceneService) Finish(ctx context.Context, turn *sceneTurn, reply model.ChatMessage) model.ChatMessage {
    ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
    defer cancel()
    started := time.Now()
    var notes sceneNotes
    select {
    case notes = <-turn.notes:
    case <-ctx.Done():
        notes.err = ctx.Err()
    }

    if notes.err != nil || (turn.chat.OffScreen && notes.scene == nil) {
        slog.WarnContext(ctx, "chat: scene not ready with the reply", "chat_id", turn.chat.ID, "message_id", reply.ID, "error", notes.err)
        return reply
    }

    scene, usage, err := service.settle(ctx, turn, notes, reply)
    if err != nil {
        slog.WarnContext(ctx, "chat: scene not settled with the reply", "chat_id", turn.chat.ID, "message_id", reply.ID, "error", err)
        return reply
    }

    described, err := service.store(ctx, turn.chat.ID, reply, scene, notes.usage.Add(usage))
    if err != nil {
        slog.WarnContext(ctx, "chat: scene not stored with the reply", "chat_id", turn.chat.ID, "message_id", reply.ID, "error", err)
        return reply
    }

    slog.InfoContext(ctx, "chat: scene ready with the reply", "chat_id", turn.chat.ID, "message_id", reply.ID, "scene_ms", time.Since(started).Milliseconds())
    return described
}

func (service *ChatSceneService) settle(ctx context.Context, turn *sceneTurn, notes sceneNotes, reply model.ChatMessage) (*model.Scene, model.TokenUsage, error) {
    request := notes.request
    if !turn.chat.OffScreen {
        request.Messages = append(request.Messages[:len(request.Messages):len(request.Messages)], reply)
        return agent.WriteScene(ctx, turn.replyModel, request)
    }

    request.Told = append(request.Told[:len(request.Told):len(request.Told)], request.Messages[:len(request.Messages)-1]...)
    request.Messages = []model.ChatMessage{request.Messages[len(request.Messages)-1], reply}
    return agent.SettleScene(ctx, turn.replyModel, request, *notes.scene)
}
