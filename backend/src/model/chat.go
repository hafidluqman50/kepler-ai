package model

import (
    "database/sql/driver"
    "encoding/json"
    "errors"
    "time"

    "gorm.io/gorm"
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
    CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
    UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Chat) TableName() string { return "chats" }

const (
    RoleUser = "user"
    RoleAssistant = "assistant"
)

type ChatMessage struct {
    ID int64 `gorm:"column:id;primaryKey" json:"id"`
    ChatID string `gorm:"column:chat_id;type:uuid" json:"-"`
    Role string `gorm:"column:role" json:"role"`
    Content string `gorm:"column:content" json:"content"`
    Reasoning string `gorm:"column:reasoning" json:"reasoning"`
    Truncated bool `gorm:"column:truncated" json:"truncated"`
    Swipes Swipes `gorm:"column:swipes;type:jsonb" json:"swipes"`
    SwipeIndex int `gorm:"column:swipe_index" json:"swipe_index"`
    CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (message *ChatMessage) BeforeSave(*gorm.DB) error {
    if message.Swipes == nil {
        message.Swipes = Swipes{}
    }

    return nil
}

const MaxSwipes = 20

type Swipe struct {
    Content string `json:"content"`
    Reasoning string `json:"reasoning"`
    Truncated bool `json:"truncated"`
}

type Swipes []Swipe

func (swipes Swipes) Value() (driver.Value, error) {
    if swipes == nil {
        swipes = Swipes{}
    }

    raw, err := json.Marshal([]Swipe(swipes))
    return string(raw), err
}

func (swipes *Swipes) Scan(source any) error {
    var raw []byte
    switch v := source.(type) {
    case nil:
        *swipes = Swipes{}
        return nil
    case []byte:
        raw = v
    case string:
        raw = []byte(v)
    default:
        return errors.New("swipes: unsupported type")
    }

    return json.Unmarshal(raw, (*[]Swipe)(swipes))
}

func (message ChatMessage) Current() Swipe {
    return Swipe{Content: message.Content, Reasoning: message.Reasoning, Truncated: message.Truncated}
}

func (message *ChatMessage) Select(index int) {
    message.SwipeIndex = index
    message.Content, message.Reasoning, message.Truncated = message.Swipes[index].Content, message.Swipes[index].Reasoning, message.Swipes[index].Truncated
}

func (message *ChatMessage) AddSwipe(swipe Swipe) {
    if len(message.Swipes) == 0 {
        message.Swipes = Swipes{message.Current()}
        message.SwipeIndex = 0
    }

    message.Swipes = append(message.Swipes, swipe)
    if len(message.Swipes) > MaxSwipes {
        drop := 0
        if message.SwipeIndex == 0 {
            drop = 1
        }

        message.Swipes = append(message.Swipes[:drop], message.Swipes[drop+1:]...)
    }

    message.Select(len(message.Swipes) - 1)
}

func (message *ChatMessage) SetCurrent(swipe Swipe) {
    message.Content, message.Reasoning, message.Truncated = swipe.Content, swipe.Reasoning, swipe.Truncated
    if len(message.Swipes) > 0 {
        message.Swipes[message.SwipeIndex] = swipe
    }
}

func (ChatMessage) TableName() string { return "chat_messages" }

type MemoryEntry struct {
    ID int64 `gorm:"column:id;primaryKey" json:"id"`
    ChatID string `gorm:"column:chat_id;type:uuid" json:"-"`
    Content string `gorm:"column:content" json:"content"`
    CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (MemoryEntry) TableName() string { return "memory_entries" }
