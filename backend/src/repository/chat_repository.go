package repository

import (
	"context"
	"strings"
	"time"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"gorm.io/gorm"
)

type ChatRepository struct {
	DB *gorm.DB
}

func (r *ChatRepository) Create(ctx context.Context, chat *model.Chat, first *model.ChatMessage) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(chat).Error; err != nil {
			return err
		}
		if first == nil {
			return nil
		}
		first.ChatID = chat.ID
		return tx.Create(first).Error
	})
}

// ChatFilter narrows Summaries. Zero values mean no filter; Limit is
// clamped to 1–100 (default 50).
type ChatFilter struct {
	CharacterID string
	Query       string // character name or chat name, case-insensitive
	Limit       int
	Offset      int
}

type ChatCharacter struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	ChatName  string  `json:"chat_name"`
	Tagline   string  `json:"tagline"`
	AvatarURL *string `json:"avatar_url"`
	IsPublic  bool    `json:"is_public"`
}

type ChatPersona struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

// ChatSummary is one row of the "my chats" list.
type ChatSummary struct {
	ID           string        `json:"id"`
	CharacterID  string        `json:"character_id"`
	PersonaID    *int64        `json:"persona_id"`
	Title        string        `json:"title"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
	Character    ChatCharacter `json:"character"`
	Persona      *ChatPersona  `json:"persona"`
	MessageCount int           `json:"message_count"`
	LastMessage  string        `json:"last_message"`
	LastRole     string        `json:"last_role"`
}

type summaryRow struct {
	ID, CharacterID                     string
	PersonaID                           *int64
	Title                               string
	CreatedAt, UpdatedAt                time.Time
	CharName, CharChatName, CharTagline string
	CharAvatarURL                       *string
	CharIsPublic                        bool
	PersonaName                         *string
	PersonaAvatarURL                    *string
	MessageCount                        int
	LastMessage, LastRole               *string
}

func likePattern(q string) string {
	q = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(strings.TrimSpace(q))
	return "%" + q + "%"
}

// Summaries lists the user's chats, newest first, with the character, the
// persona, the message count and the last message (first 240 characters).
func (r *ChatRepository) Summaries(ctx context.Context, userID int64, f ChatFilter) ([]ChatSummary, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 50
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	sql := `SELECT c.id, c.character_id, c.persona_id, c.title, c.created_at, c.updated_at,
	  ch.name AS char_name, ch.chat_name AS char_chat_name, ch.tagline AS char_tagline,
	  ch.avatar_url AS char_avatar_url, ch.is_public AS char_is_public,
	  p.name AS persona_name, p.avatar_url AS persona_avatar_url,
	  (SELECT COUNT(*) FROM chat_messages m WHERE m.chat_id = c.id) AS message_count,
	  lm.content AS last_message, lm.role AS last_role
	FROM chats c
	JOIN characters ch ON ch.id = c.character_id
	LEFT JOIN personas p ON p.id = c.persona_id
	LEFT JOIN LATERAL (
	  SELECT LEFT(m.content, 240) AS content, m.role FROM chat_messages m
	  WHERE m.chat_id = c.id ORDER BY m.id DESC LIMIT 1
	) lm ON true
	WHERE c.user_id = ?`
	args := []any{userID}
	if f.CharacterID != "" {
		sql += " AND c.character_id = ?"
		args = append(args, f.CharacterID)
	}
	if strings.TrimSpace(f.Query) != "" {
		sql += " AND (ch.name ILIKE ? OR ch.chat_name ILIKE ? OR c.title ILIKE ?)"
		like := likePattern(f.Query)
		args = append(args, like, like, like)
	}
	sql += " ORDER BY c.updated_at DESC, c.id DESC LIMIT ? OFFSET ?"
	args = append(args, f.Limit, f.Offset)

	var rows []summaryRow
	if err := r.DB.WithContext(ctx).Raw(sql, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]ChatSummary, len(rows))
	for i, x := range rows {
		s := ChatSummary{
			ID: x.ID, CharacterID: x.CharacterID, PersonaID: x.PersonaID, Title: x.Title,
			CreatedAt: x.CreatedAt, UpdatedAt: x.UpdatedAt, MessageCount: x.MessageCount,
			Character: ChatCharacter{ID: x.CharacterID, Name: x.CharName, ChatName: x.CharChatName,
				Tagline: x.CharTagline, AvatarURL: x.CharAvatarURL, IsPublic: x.CharIsPublic},
		}
		if x.PersonaID != nil && x.PersonaName != nil {
			s.Persona = &ChatPersona{ID: *x.PersonaID, Name: *x.PersonaName, AvatarURL: x.PersonaAvatarURL}
		}
		if x.LastMessage != nil {
			s.LastMessage = *x.LastMessage
		}
		if x.LastRole != nil {
			s.LastRole = *x.LastRole
		}
		out[i] = s
	}
	return out, nil
}

// CharacterChats is one character the user has chatted with.
type CharacterChats struct {
	ChatCharacter
	ChatCount    int       `json:"chat_count"`
	MessageCount int       `json:"message_count"`
	LastChatAt   time.Time `json:"last_chat_at"`
	LatestChatID string    `json:"latest_chat_id"`
}

// CharacterGroups lists the characters the user has chats with. sort is
// "latest" (default), "most" (most chats) or "name". At most 500 rows.
func (r *ChatRepository) CharacterGroups(ctx context.Context, userID int64, q, sort string) ([]CharacterChats, error) {
	order := "last_chat_at DESC"
	switch sort {
	case "most":
		order = "chat_count DESC, last_chat_at DESC"
	case "name":
		order = "LOWER(ch.name) ASC"
	}
	sql := `SELECT ch.id, ch.name, ch.chat_name, ch.tagline, ch.avatar_url, ch.is_public,
	  COUNT(c.id) AS chat_count,
	  COALESCE(SUM((SELECT COUNT(*) FROM chat_messages m WHERE m.chat_id = c.id)), 0) AS message_count,
	  MAX(c.updated_at) AS last_chat_at,
	  (ARRAY_AGG(c.id ORDER BY c.updated_at DESC, c.id DESC))[1] AS latest_chat_id
	FROM chats c JOIN characters ch ON ch.id = c.character_id
	WHERE c.user_id = ?`
	args := []any{userID}
	if strings.TrimSpace(q) != "" {
		sql += " AND (ch.name ILIKE ? OR ch.chat_name ILIKE ?)"
		like := likePattern(q)
		args = append(args, like, like)
	}
	sql += " GROUP BY ch.id ORDER BY " + order + " LIMIT 500"

	var rows []struct {
		ID           string
		Name         string
		ChatName     string
		Tagline      string
		AvatarURL    *string
		IsPublic     bool
		ChatCount    int
		MessageCount int
		LastChatAt   time.Time
		LatestChatID string
	}
	if err := r.DB.WithContext(ctx).Raw(sql, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]CharacterChats, len(rows))
	for i, x := range rows {
		out[i] = CharacterChats{
			ChatCharacter: ChatCharacter{ID: x.ID, Name: x.Name, ChatName: x.ChatName, Tagline: x.Tagline, AvatarURL: x.AvatarURL, IsPublic: x.IsPublic},
			ChatCount:     x.ChatCount, MessageCount: x.MessageCount, LastChatAt: x.LastChatAt, LatestChatID: x.LatestChatID,
		}
	}
	return out, nil
}

func (r *ChatRepository) FindOwned(ctx context.Context, userID int64, id string) (model.Chat, bool, error) {
	var chat model.Chat
	ok, err := found(r.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&chat).Error)
	return chat, ok, err
}

func (r *ChatRepository) Update(ctx context.Context, chat *model.Chat) error {
	return r.DB.WithContext(ctx).Save(chat).Error
}

func (r *ChatRepository) Messages(ctx context.Context, chatID string) ([]model.ChatMessage, error) {
	var messages []model.ChatMessage
	err := r.DB.WithContext(ctx).Where("chat_id = ?", chatID).Order("id ASC").Find(&messages).Error
	return messages, err
}

func (r *ChatRepository) AddMessage(ctx context.Context, msg *model.ChatMessage) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(msg).Error; err != nil {
			return err
		}
		return tx.Model(&model.Chat{}).Where("id = ?", msg.ChatID).Update("updated_at", gorm.Expr("NOW()")).Error
	})
}

// DeleteLastAssistant removes the newest assistant message, used by "regenerate".
// LastMessage returns the newest message of a chat.
func (r *ChatRepository) LastMessage(ctx context.Context, chatID string) (model.ChatMessage, bool, error) {
	var msg model.ChatMessage
	ok, err := found(r.DB.WithContext(ctx).Where("chat_id = ?", chatID).Order("id DESC").First(&msg).Error)
	return msg, ok, err
}

// UpdateMessage saves a reply's visible version and its swipes, and touches
// the chat so it moves to the top of the list.
func (r *ChatRepository) UpdateMessage(ctx context.Context, msg *model.ChatMessage) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(msg).Select("content", "reasoning", "truncated", "swipes", "swipe_index").Updates(msg).Error; err != nil {
			return err
		}
		return tx.Model(&model.Chat{}).Where("id = ?", msg.ChatID).Update("updated_at", gorm.Expr("NOW()")).Error
	})
}

func (r *ChatRepository) Memories(ctx context.Context, chatID string) ([]model.MemoryEntry, error) {
	var entries []model.MemoryEntry
	err := r.DB.WithContext(ctx).Where("chat_id = ?", chatID).Order("id ASC").Find(&entries).Error
	return entries, err
}

func (r *ChatRepository) ReplaceMemory(ctx context.Context, chatID string, summary string, entries []model.MemoryEntry) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Chat{}).Where("id = ?", chatID).Update("memory_summary", summary).Error; err != nil {
			return err
		}
		if err := tx.Where("chat_id = ?", chatID).Delete(&model.MemoryEntry{}).Error; err != nil {
			return err
		}
		for i := range entries {
			entries[i].ID, entries[i].ChatID = 0, chatID
		}
		if len(entries) == 0 {
			return nil
		}
		return tx.Create(&entries).Error
	})
}
