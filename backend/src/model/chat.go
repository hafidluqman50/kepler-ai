package model

import (
    "time"
)

type Chat struct {
    ID string `gorm:"column:id;primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
    UserID int64 `gorm:"column:user_id" json:"-"`
    CharacterID string `gorm:"column:character_id;type:uuid" json:"character_id"`
    PersonaID *int64 `gorm:"column:persona_id" json:"persona_id"`
    Title string `gorm:"column:title" json:"title"`
    Temperature float64 `gorm:"column:temperature" json:"temperature"`
    MaxTokens int `gorm:"column:max_tokens" json:"max_tokens"`
    ContextSize int `gorm:"column:context_size" json:"context_size"`
    TopP float64 `gorm:"column:top_p" json:"top_p"`
    TopK int `gorm:"column:top_k" json:"top_k"`
    RepetitionPenalty float64 `gorm:"column:repetition_penalty" json:"repetition_penalty"`
    FrequencyPenalty float64 `gorm:"column:frequency_penalty" json:"frequency_penalty"`
    AuthorNote string `gorm:"column:author_note" json:"author_note"`
    AuthorNoteDepth int `gorm:"column:author_note_depth" json:"author_note_depth"`
    ReplyLength string `gorm:"column:reply_length" json:"reply_length"`
    MemorySummary string `gorm:"column:memory_summary" json:"memory_summary"`
    Reasoning string `gorm:"column:reasoning" json:"reasoning"`
    WebTools bool `gorm:"column:web_tools" json:"web_tools"`
    AutoMemory bool `gorm:"column:auto_memory" json:"auto_memory"`
    SceneStatus bool `gorm:"column:scene_status" json:"scene_status"`
    OffScreen bool `gorm:"column:off_screen" json:"off_screen"`
    NudgeAfterHours int `gorm:"column:nudge_after_hours" json:"nudge_after_hours"`
    NudgedFor int64 `gorm:"column:nudged_for" json:"-"`
    ReadUntil int64 `gorm:"column:read_until" json:"-"`
    CompactedUntil int64 `gorm:"column:compacted_until" json:"-"`
    MemoryUsage TokenUsage `gorm:"column:memory_usage;type:jsonb" json:"-"`
    CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
    UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Chat) TableName() string { return "chats" }
