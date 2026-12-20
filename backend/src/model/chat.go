package model

import "time"

type Chat struct {
	ID                int64     `gorm:"column:id;primaryKey" json:"id"`
	UserID            int64     `gorm:"column:user_id" json:"-"`
	CharacterID       int64     `gorm:"column:character_id" json:"character_id"`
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
	CreatedAt         time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Chat) TableName() string { return "chats" }

const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

type ChatMessage struct {
	ID        int64     `gorm:"column:id;primaryKey" json:"id"`
	ChatID    int64     `gorm:"column:chat_id" json:"-"`
	Role      string    `gorm:"column:role" json:"role"`
	Content   string    `gorm:"column:content" json:"content"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (ChatMessage) TableName() string { return "chat_messages" }

type MemoryEntry struct {
	ID        int64     `gorm:"column:id;primaryKey" json:"id"`
	ChatID    int64     `gorm:"column:chat_id" json:"-"`
	Content   string    `gorm:"column:content" json:"content"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (MemoryEntry) TableName() string { return "memory_entries" }
