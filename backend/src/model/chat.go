package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

type Chat struct {
	ID                string    `gorm:"column:id;primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID            int64     `gorm:"column:user_id" json:"-"`
	CharacterID       string    `gorm:"column:character_id;type:uuid" json:"character_id"`
	PersonaID         *int64    `gorm:"column:persona_id" json:"persona_id"`
	Title             string    `gorm:"column:title" json:"title"`
	Temperature       float64   `gorm:"column:temperature" json:"temperature"`
	MaxTokens         int       `gorm:"column:max_tokens" json:"max_tokens"`
	ContextSize       int       `gorm:"column:context_size" json:"context_size"`
	TopP              float64   `gorm:"column:top_p" json:"top_p"`
	TopK              int       `gorm:"column:top_k" json:"top_k"`
	RepetitionPenalty float64   `gorm:"column:repetition_penalty" json:"repetition_penalty"`
	FrequencyPenalty  float64   `gorm:"column:frequency_penalty" json:"frequency_penalty"`
	AuthorNote        string    `gorm:"column:author_note" json:"author_note"`
	AuthorNoteDepth   int       `gorm:"column:author_note_depth" json:"author_note_depth"`
	ReplyLength       string    `gorm:"column:reply_length" json:"reply_length"`
	MemorySummary     string    `gorm:"column:memory_summary" json:"memory_summary"`
	Reasoning         string    `gorm:"column:reasoning" json:"reasoning"` // "off" | "low" | "medium" | "high"
	CreatedAt         time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Chat) TableName() string { return "chats" }

const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

type ChatMessage struct {
	ID      int64  `gorm:"column:id;primaryKey" json:"id"`
	ChatID  string `gorm:"column:chat_id;type:uuid" json:"-"`
	Role    string `gorm:"column:role" json:"role"`
	Content string `gorm:"column:content" json:"content"`
	// Reasoning is the model's thinking for this reply. Shown to the user,
	// never sent back to the model.
	Reasoning string `gorm:"column:reasoning" json:"reasoning"`
	// Truncated: the reply stopped at max_tokens (finish_reason "length").
	Truncated bool `gorm:"column:truncated" json:"truncated"`
	// Swipes holds every version of an assistant reply; empty means the row
	// is the only version. Content, Reasoning and Truncated mirror
	// Swipes[SwipeIndex].
	Swipes     Swipes    `gorm:"column:swipes;type:jsonb" json:"swipes"`
	SwipeIndex int       `gorm:"column:swipe_index" json:"swipe_index"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// BeforeSave stores an empty swipe list as [] (GORM writes a nil slice as
// NULL, which the NOT NULL column refuses).
func (m *ChatMessage) BeforeSave(*gorm.DB) error {
	if m.Swipes == nil {
		m.Swipes = Swipes{}
	}
	return nil
}

// MaxSwipes caps the versions kept per reply.
const MaxSwipes = 20

type Swipe struct {
	Content   string `json:"content"`
	Reasoning string `json:"reasoning"`
	Truncated bool   `json:"truncated"`
}

type Swipes []Swipe

func (s Swipes) Value() (driver.Value, error) {
	if s == nil {
		s = Swipes{}
	}
	raw, err := json.Marshal([]Swipe(s))
	return string(raw), err
}

func (s *Swipes) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case nil:
		*s = Swipes{}
		return nil
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return errors.New("swipes: unsupported type")
	}
	return json.Unmarshal(raw, (*[]Swipe)(s))
}

// Current returns the selected version as a Swipe.
func (m ChatMessage) Current() Swipe {
	return Swipe{Content: m.Content, Reasoning: m.Reasoning, Truncated: m.Truncated}
}

// Select makes Swipes[i] the visible version.
func (m *ChatMessage) Select(i int) {
	m.SwipeIndex = i
	m.Content, m.Reasoning, m.Truncated = m.Swipes[i].Content, m.Swipes[i].Reasoning, m.Swipes[i].Truncated
}

// AddSwipe stores v as a new version and selects it. The first call also
// records the existing reply as version one. Past MaxSwipes the oldest
// version that is not selected is dropped.
func (m *ChatMessage) AddSwipe(v Swipe) {
	if len(m.Swipes) == 0 {
		m.Swipes = Swipes{m.Current()}
		m.SwipeIndex = 0
	}
	m.Swipes = append(m.Swipes, v)
	if len(m.Swipes) > MaxSwipes {
		drop := 0
		if m.SwipeIndex == 0 {
			drop = 1
		}
		m.Swipes = append(m.Swipes[:drop], m.Swipes[drop+1:]...)
	}
	m.Select(len(m.Swipes) - 1)
}

// SetCurrent replaces the selected version (used by continue).
func (m *ChatMessage) SetCurrent(v Swipe) {
	m.Content, m.Reasoning, m.Truncated = v.Content, v.Reasoning, v.Truncated
	if len(m.Swipes) > 0 {
		m.Swipes[m.SwipeIndex] = v
	}
}

func (ChatMessage) TableName() string { return "chat_messages" }

type MemoryEntry struct {
	ID        int64     `gorm:"column:id;primaryKey" json:"id"`
	ChatID    string    `gorm:"column:chat_id;type:uuid" json:"-"`
	Content   string    `gorm:"column:content" json:"content"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (MemoryEntry) TableName() string { return "memory_entries" }
