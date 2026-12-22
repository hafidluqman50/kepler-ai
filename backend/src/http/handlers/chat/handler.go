package chathandler

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "github.com/hafidluqman50/keplerai-backend/src/http/middleware"
    "github.com/hafidluqman50/keplerai-backend/src/http/response"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "log/slog"
    "net/http"
    "strconv"
    "strings"

    "github.com/gin-gonic/gin"
)

// Tier: per-process, set once by Configure.
var chatService *chat.ChatService

func Configure(configured *chat.ChatService) { chatService = configured }

func chatID(ginContext *gin.Context) (string, bool) {
    id := strings.ToLower(ginContext.Param("id"))
    if !model.ValidUUID(id) {
        response.BadRequest(ginContext, "id must be a UUID")
        return "", false
    }

    return id, true
}

type startRequest struct {
    CharacterID string `json:"character_id" binding:"required"`
    PersonaID *int64 `json:"persona_id"`
    GreetingIndex int `json:"greeting_index"`
}

func Start(ginContext *gin.Context) {
    var body startRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    body.CharacterID = strings.ToLower(body.CharacterID)
    if !model.ValidUUID(body.CharacterID) {
        response.BadRequest(ginContext, "character_id must be a UUID")
        return
    }

    created, err := chatService.Start(ginContext.Request.Context(), middleware.UserID(ginContext), chat.StartInput{
        CharacterID: body.CharacterID, PersonaID: body.PersonaID, GreetingIndex: body.GreetingIndex,
    })

    if err != nil {
        response.FromError(ginContext, "chats.start", err)
        return
    }

    response.Created(ginContext, "chat started", created)
}

func List(ginContext *gin.Context) {
    queryNumber := func(key string) int { number, _ := strconv.Atoi(ginContext.Query(key)); return number }
    filter := repository.ChatFilter{
        CharacterID: strings.ToLower(ginContext.Query("character_id")), Query: ginContext.Query("q"),
        Limit: queryNumber("limit"), Offset: queryNumber("offset"),
    }

    if filter.CharacterID != "" && !model.ValidUUID(filter.CharacterID) {
        response.BadRequest(ginContext, "character_id must be a UUID")
        return
    }

    list, err := chatService.List(ginContext.Request.Context(), middleware.UserID(ginContext), filter)
    if err != nil {
        response.FromError(ginContext, "chats.list", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

func Get(ginContext *gin.Context) {
    id, ok := chatID(ginContext)
    if !ok {
        return
    }

    detail, err := chatService.Get(ginContext.Request.Context(), middleware.UserID(ginContext), id)
    if err != nil {
        response.FromError(ginContext, "chats.get", err)
        return
    }

    response.OK(ginContext, "ok", detail)
}

func UpdateSettings(ginContext *gin.Context) {
    id, ok := chatID(ginContext)
    if !ok {
        return
    }

    var settingsInput chat.SettingsInput
    if err := ginContext.ShouldBindJSON(&settingsInput); err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    updated, err := chatService.UpdateSettings(ginContext.Request.Context(), middleware.UserID(ginContext), id, settingsInput)
    if err != nil {
        response.FromError(ginContext, "chats.settings", err)
        return
    }

    response.OK(ginContext, "saved", updated)
}

func SaveMemory(ginContext *gin.Context) {
    id, ok := chatID(ginContext)
    if !ok {
        return
    }

    var body chat.MemoryInput
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    state, err := chatService.SaveMemory(ginContext.Request.Context(), middleware.UserID(ginContext), id, body)
    if err != nil {
        response.FromError(ginContext, "chats.memory", err)
        return
    }

    response.OK(ginContext, "saved", state)
}

type compactRequest struct {
    Force bool `json:"force"`
}

func CompactMemory(ginContext *gin.Context) {
    id, ok := chatID(ginContext)
    if !ok {
        return
    }

    var body compactRequest
    if ginContext.Request.ContentLength > 0 {
        if err := ginContext.ShouldBindJSON(&body); err != nil {
            response.BadRequest(ginContext, err.Error())
            return
        }
    }

    state, err := chatService.Compact(ginContext.Request.Context(), middleware.UserID(ginContext), id, body.Force)
    if err != nil {
        response.FromError(ginContext, "chats.compact", err)
        return
    }

    response.OK(ginContext, "ok", state)
}

func Preview(ginContext *gin.Context) {
    id, ok := chatID(ginContext)
    if !ok {
        return
    }

    built, err := chatService.Preview(ginContext.Request.Context(), middleware.UserID(ginContext), id)
    if err != nil {
        response.FromError(ginContext, "chats.preview", err)
        return
    }

    response.OK(ginContext, "ok", built)
}

type messageRequest struct {
    Content string `json:"content"`
    Images []string `json:"images"`
}

func Characters(ginContext *gin.Context) {
    list, err := chatService.ChattedCharacters(ginContext.Request.Context(), middleware.UserID(ginContext), ginContext.Query("q"), ginContext.Query("sort"))
    if err != nil {
        response.FromError(ginContext, "chats.characters", err)
        return
    }

    response.OK(ginContext, "ok", list)
}

type swipeRequest struct {
    Index *int `json:"index" binding:"required"`
}

type editRequest struct {
    Content *string `json:"content"`
}

func EditMessage(ginContext *gin.Context) {
    id, ok := chatID(ginContext)
    if !ok {
        return
    }

    messageID, err := strconv.ParseInt(ginContext.Param("mid"), 10, 64)
    if err != nil || messageID <= 0 {
        response.BadRequest(ginContext, "message id must be a positive integer")
        return
    }

    var body editRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil || body.Content == nil {
        response.BadRequest(ginContext, "content is required")
        return
    }

    message, err := chatService.EditMessage(ginContext.Request.Context(), middleware.UserID(ginContext), id, messageID, *body.Content)
    if err != nil {
        response.FromError(ginContext, "chats.edit", err)
        return
    }

    response.OK(ginContext, "saved", message)
}

func DeleteMessage(ginContext *gin.Context) {
    id, ok := chatID(ginContext)
    if !ok {
        return
    }

    messageID, err := strconv.ParseInt(ginContext.Param("mid"), 10, 64)
    if err != nil || messageID <= 0 {
        response.BadRequest(ginContext, "message id must be a positive integer")
        return
    }

    detail, err := chatService.DeleteMessages(ginContext.Request.Context(), middleware.UserID(ginContext), id, messageID, ginContext.Query("following") == "true")
    if err != nil {
        response.FromError(ginContext, "chats.delete_message", err)
        return
    }

    response.OK(ginContext, "deleted", detail)
}

func SelectSwipe(ginContext *gin.Context) {
    id, ok := chatID(ginContext)
    if !ok {
        return
    }

    messageID, err := strconv.ParseInt(ginContext.Param("mid"), 10, 64)
    if err != nil || messageID <= 0 {
        response.BadRequest(ginContext, "message id must be a positive integer")
        return
    }

    var body swipeRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, "index is required")
        return
    }

    message, err := chatService.SelectSwipe(ginContext.Request.Context(), middleware.UserID(ginContext), id, messageID, *body.Index)
    if err != nil {
        response.FromError(ginContext, "chats.swipe", err)
        return
    }

    response.OK(ginContext, "ok", message)
}

func Continue(ginContext *gin.Context) {
    id, ok := chatID(ginContext)
    if !ok {
        return
    }

    stream(ginContext, func(events chat.ReplyEvents) (model.ChatMessage, error) {
        return chatService.Continue(ginContext.Request.Context(), middleware.UserID(ginContext), id, events)
    })
}

func SendMessage(ginContext *gin.Context) {
    id, ok := chatID(ginContext)
    if !ok {
        return
    }

    var body messageRequest
    if err := ginContext.ShouldBindJSON(&body); err != nil {
        response.BadRequest(ginContext, err.Error())
        return
    }

    stream(ginContext, func(events chat.ReplyEvents) (model.ChatMessage, error) {
        return chatService.Reply(ginContext.Request.Context(), middleware.UserID(ginContext), id, chat.SendInput{Content: body.Content, Images: body.Images}, events)
    })
}

func Regenerate(ginContext *gin.Context) {
    id, ok := chatID(ginContext)
    if !ok {
        return
    }

    stream(ginContext, func(events chat.ReplyEvents) (model.ChatMessage, error) {
        return chatService.Regenerate(ginContext.Request.Context(), middleware.UserID(ginContext), id, events)
    })
}

func stream(ginContext *gin.Context, run func(chat.ReplyEvents) (model.ChatMessage, error)) {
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

    message, err := run(chat.ReplyEvents{
        OnDelta: func(delta chat.Delta) error {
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
    })

    if err != nil {
        if ginContext.Request.Context().Err() != nil {
            return
        }

        text, code := "chat: failed to generate a reply", ""
        var appError *apperr.AppError
        var upstream *external.UpstreamError
        switch {
        case errors.As(err, &appError) && appError.StatusCode == http.StatusPreconditionFailed:
            text, code = appError.Message, "llm_not_configured"
        case errors.As(err, &upstream):
            text, code = upstream.Error(), "llm_provider"
        case errors.Is(err, external.ErrBlockedAddress):
            text, code = external.ErrBlockedAddress.Error(), "llm_provider"
        case errors.As(err, &appError):
            text = appError.Message
        default:
            slog.ErrorContext(ginContext.Request.Context(), "chat: reply failed", "chat_id", ginContext.Param("id"), "error", err)
        }

        _ = send("error", gin.H{"message": text, "code": code})
        return
    }

    memoryDue, totals := chatService.AfterReply(context.WithoutCancel(ginContext.Request.Context()), middleware.UserID(ginContext), ginContext.Param("id"))
    _ = send("done", gin.H{"message": message, "memory_due": memoryDue, "totals": totals})
}
