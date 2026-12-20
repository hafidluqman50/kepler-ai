package chathandler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hafidluqman50/keplerai-backend/src/http/middleware"
	"github.com/hafidluqman50/keplerai-backend/src/http/response"
	"github.com/hafidluqman50/keplerai-backend/src/logger"
	"github.com/hafidluqman50/keplerai-backend/src/model"
	"github.com/hafidluqman50/keplerai-backend/src/repository"
	"github.com/hafidluqman50/keplerai-backend/src/service/apperr"
	"github.com/hafidluqman50/keplerai-backend/src/service/chat"
	"github.com/hafidluqman50/keplerai-backend/src/service/external"
	llmprofilesvc "github.com/hafidluqman50/keplerai-backend/src/service/llmprofile"
)

var svc *chat.ChatService

func Configure(s *chat.ChatService) { svc = s }

func chatID(c *gin.Context) (string, bool) {
	id := strings.ToLower(c.Param("id"))
	if !model.ValidUUID(id) {
		response.BadRequest(c, "id must be a UUID")
		return "", false
	}
	return id, true
}

type startRequest struct {
	CharacterID   string `json:"character_id" binding:"required"`
	PersonaID     *int64 `json:"persona_id"`
	GreetingIndex int    `json:"greeting_index"`
}

func Start(c *gin.Context) {
	var req startRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	req.CharacterID = strings.ToLower(req.CharacterID)
	if !model.ValidUUID(req.CharacterID) {
		response.BadRequest(c, "character_id must be a UUID")
		return
	}
	created, err := svc.Start(c.Request.Context(), middleware.UserID(c), chat.StartInput{
		CharacterID: req.CharacterID, PersonaID: req.PersonaID, GreetingIndex: req.GreetingIndex,
	})
	if err != nil {
		response.FromError(c, "chats.start", err)
		return
	}
	response.Created(c, "chat started", created)
}

// List: GET /chats?character_id=&q=&limit=&offset=
func List(c *gin.Context) {
	atoi := func(k string) int { n, _ := strconv.Atoi(c.Query(k)); return n }
	f := repository.ChatFilter{
		CharacterID: strings.ToLower(c.Query("character_id")), Query: c.Query("q"),
		Limit: atoi("limit"), Offset: atoi("offset"),
	}
	if f.CharacterID != "" && !model.ValidUUID(f.CharacterID) {
		response.BadRequest(c, "character_id must be a UUID")
		return
	}
	list, err := svc.List(c.Request.Context(), middleware.UserID(c), f)
	if err != nil {
		response.FromError(c, "chats.list", err)
		return
	}
	response.OK(c, "ok", list)
}

func Get(c *gin.Context) {
	id, ok := chatID(c)
	if !ok {
		return
	}
	detail, err := svc.Get(c.Request.Context(), middleware.UserID(c), id)
	if err != nil {
		response.FromError(c, "chats.get", err)
		return
	}
	response.OK(c, "ok", detail)
}

func UpdateSettings(c *gin.Context) {
	id, ok := chatID(c)
	if !ok {
		return
	}
	var req chat.SettingsInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	updated, err := svc.UpdateSettings(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		response.FromError(c, "chats.settings", err)
		return
	}
	response.OK(c, "saved", updated)
}

type memoryRequest struct {
	Summary string   `json:"summary"`
	Facts   []string `json:"facts"`
}

func SaveMemory(c *gin.Context) {
	id, ok := chatID(c)
	if !ok {
		return
	}
	var req memoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := svc.SaveMemory(c.Request.Context(), middleware.UserID(c), id, req.Summary, req.Facts); err != nil {
		response.FromError(c, "chats.memory", err)
		return
	}
	response.OK(c, "saved", nil)
}

func Preview(c *gin.Context) {
	id, ok := chatID(c)
	if !ok {
		return
	}
	built, err := svc.Preview(c.Request.Context(), middleware.UserID(c), id)
	if err != nil {
		response.FromError(c, "chats.preview", err)
		return
	}
	response.OK(c, "ok", built)
}

type messageRequest struct {
	Content string `json:"content"`
}

// SendMessage answers with Server-Sent Events:
//
//	event: delta  data: {"text":"..."}       one per streamed chunk
//	event: done   data: {"message":{...}}    the saved assistant message
//	event: error  data: {"message":"...","code":"llm_not_configured"|"llm_provider"|""}
//
// Characters: GET /chats/characters?q=&sort=latest|most|name
func Characters(c *gin.Context) {
	list, err := svc.ChattedCharacters(c.Request.Context(), middleware.UserID(c), c.Query("q"), c.Query("sort"))
	if err != nil {
		response.FromError(c, "chats.characters", err)
		return
	}
	response.OK(c, "ok", list)
}

type swipeRequest struct {
	Index *int `json:"index" binding:"required"`
}

// SelectSwipe: PUT /chats/:id/messages/:mid/swipe {index}
func SelectSwipe(c *gin.Context) {
	id, ok := chatID(c)
	if !ok {
		return
	}
	mid, err := strconv.ParseInt(c.Param("mid"), 10, 64)
	if err != nil || mid <= 0 {
		response.BadRequest(c, "message id must be a positive integer")
		return
	}
	var req swipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "index is required")
		return
	}
	msg, err := svc.SelectSwipe(c.Request.Context(), middleware.UserID(c), id, mid, *req.Index)
	if err != nil {
		response.FromError(c, "chats.swipe", err)
		return
	}
	response.OK(c, "ok", msg)
}

// Continue: POST /chats/:id/continue (SSE)
func Continue(c *gin.Context) {
	id, ok := chatID(c)
	if !ok {
		return
	}
	stream(c, func(onDelta func(external.Delta) error) (model.ChatMessage, error) {
		return svc.Continue(c.Request.Context(), middleware.UserID(c), id, onDelta)
	})
}

func SendMessage(c *gin.Context) {
	id, ok := chatID(c)
	if !ok {
		return
	}
	var req messageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	stream(c, func(onDelta func(external.Delta) error) (model.ChatMessage, error) {
		return svc.Reply(c.Request.Context(), middleware.UserID(c), id, req.Content, onDelta)
	})
}

func Regenerate(c *gin.Context) {
	id, ok := chatID(c)
	if !ok {
		return
	}
	stream(c, func(onDelta func(external.Delta) error) (model.ChatMessage, error) {
		return svc.Regenerate(c.Request.Context(), middleware.UserID(c), id, onDelta)
	})
}

func stream(c *gin.Context, run func(func(external.Delta) error) (model.ChatMessage, error)) {
	h := c.Writer.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	c.Status(200)

	send := func(event string, payload any) error {
		raw, _ := json.Marshal(payload)
		if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, raw); err != nil {
			return err
		}
		c.Writer.Flush()
		return nil
	}

	msg, err := run(func(d external.Delta) error {
		if d.Reasoning != "" {
			if err := send("reasoning", gin.H{"text": d.Reasoning}); err != nil {
				return err
			}
		}
		if d.Text != "" {
			return send("delta", gin.H{"text": d.Text})
		}
		return nil
	})
	if err != nil {
		if c.Request.Context().Err() != nil {
			return // the client went away; nobody to tell
		}
		text, code := "failed to generate a reply", ""
		var invalid *apperr.Invalid
		var upstream *external.UpstreamError
		switch {
		case errors.Is(err, llmprofilesvc.ErrNotConfigured):
			text, code = "set up an LLM profile in Settings first", "llm_not_configured"
		case errors.As(err, &upstream):
			text, code = upstream.Error(), "llm_provider"
		case errors.Is(err, external.ErrBlockedAddress):
			text, code = external.ErrBlockedAddress.Error(), "llm_provider"
		case errors.As(err, &invalid):
			text = invalid.Message
		case errors.Is(err, apperr.ErrNotFound):
			text = "not found"
		default:
			logger.L.ErrorContext(c.Request.Context(), "chats.reply: failed", slog.String("error", err.Error()))
		}
		_ = send("error", gin.H{"message": text, "code": code})
		return
	}
	_ = send("done", gin.H{"message": msg})
}
