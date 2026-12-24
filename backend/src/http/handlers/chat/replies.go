package chathandler

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/app/core"
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/request"
    chatrequest "github.com/hafidluqman50/keplerai-backend/src/http/request/chat"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/service/agent"
    "log/slog"
    "net/http"

    "github.com/gin-gonic/gin"
)

func SendMessage(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    body, err := chatrequest.NewMessageRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    stream(ginContext, func(events agent.ReplyEvents) (model.ChatMessage, error) {
        return chatServices.Replies.Reply(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.Input(), events)
    })
}

func Regenerate(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    stream(ginContext, func(events agent.ReplyEvents) (model.ChatMessage, error) {
        return chatServices.Replies.Regenerate(ginContext.Request.Context(), middleware.UserID(ginContext), id, events)
    })
}

func Continue(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    stream(ginContext, func(events agent.ReplyEvents) (model.ChatMessage, error) {
        return chatServices.Replies.Continue(ginContext.Request.Context(), middleware.UserID(ginContext), id, events)
    })
}

func Stop(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    body, err := chatrequest.NewStopRequest(ginContext)
    if err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    detail, err := chatServices.Turns.Stop(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.Input())
    if err != nil {
        response.FromError(ginContext, "chats.stop", err)
        return
    }

    response.OK(ginContext, "stopped", detail)
}

func Preview(ginContext *gin.Context) {
    id, ok := request.UUIDParam(ginContext, "id")
    if !ok {
        return
    }

    built, err := chatServices.Replies.Preview(ginContext.Request.Context(), middleware.UserID(ginContext), id)
    if err != nil {
        response.FromError(ginContext, "chats.preview", err)
        return
    }

    response.OK(ginContext, "ok", built)
}

func stream(ginContext *gin.Context, run func(agent.ReplyEvents) (model.ChatMessage, error)) {
    headers := ginContext.Writer.Header()
    headers.Set("Content-Type", "text/event-stream")
    headers.Set("Cache-Control", "no-cache")
    headers.Set("Connection", "keep-alive")
    headers.Set("X-Accel-Buffering", "no")
    ginContext.Status(200)

    send := func(event string, payload any) error {
        raw, _ := json.Marshal(payload)
        if _, err := fmt.Fprintf(ginContext.Writer, "event: %s\ndata: %s\n\n", event, raw); err != nil {
            return err
        }

        ginContext.Writer.Flush()
        return nil
    }

    message, err := run(agent.ReplyEvents{
        OnDelta: func(delta agent.Delta) error {
            if delta.Reasoning != "" {
                if err := send("reasoning", gin.H{"text": delta.Reasoning}); err != nil {
                    return err
                }
            }

            if delta.Text != "" {
                return send("delta", gin.H{"text": delta.Text})
            }

            return nil
        },
        OnTool: func(activity model.ToolActivity) error {
            return send("tool", activity)
        },
        OnWritten: func() error {
            return send("written", gin.H{})
        },
    })

    if err != nil {
        if ginContext.Request.Context().Err() != nil {
            return
        }

        text, code := "chat: failed to generate a reply", ""
        var appError *core.AppError
        switch {
        case errors.As(err, &appError) && appError.StatusCode == http.StatusPreconditionFailed:
            text, code = appError.Message, "llm_not_configured"
        case errors.As(err, &appError) && appError.StatusCode == http.StatusBadGateway:
            text, code = appError.Message, "llm_provider"
        case errors.As(err, &appError):
            text = appError.Message
        default:
            slog.ErrorContext(ginContext.Request.Context(), "chat: reply failed", "chat_id", ginContext.Param("id"), "error", err)
        }

        _ = send("error", gin.H{"message": text, "code": code})
        return
    }

    memoryDue, totals := chatServices.Memory.AfterReply(context.WithoutCancel(ginContext.Request.Context()), middleware.UserID(ginContext), ginContext.Param("id"))
    _ = send("done", gin.H{"message": message, "memory_due": memoryDue, "totals": totals})
}
