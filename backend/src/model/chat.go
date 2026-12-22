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
    WebTools bool `gorm:"column:web_tools" json:"web_tools"`
    AutoMemory bool `gorm:"column:auto_memory" json:"auto_memory"`
    NudgeAfterHours int `gorm:"column:nudge_after_hours" json:"nudge_after_hours"`
    NudgedFor int64 `gorm:"column:nudged_for" json:"-"`
    ReadUntil int64 `gorm:"column:read_until" json:"-"`
    CompactedUntil int64 `gorm:"column:compacted_until" json:"-"`
    MemoryUsage TokenUsage `gorm:"column:memory_usage;type:jsonb" json:"-"`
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
    Images Images `gorm:"column:images;type:jsonb" json:"images"`
    Tools ToolActivities `gorm:"column:tools;type:jsonb" json:"tools"`
    Usage TokenUsage `gorm:"column:usage;type:jsonb" json:"usage"`
    SilenceHours int `gorm:"column:silence_hours" json:"silence_hours"`
    CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (message *ChatMessage) BeforeSave(*gorm.DB) error {
    if message.Swipes == nil {
        message.Swipes = Swipes{}
    }

    if message.Images == nil {
        message.Images = Images{}
    }

    if message.Tools == nil {
        message.Tools = ToolActivities{}
    }

    return nil
}

const MaxSwipes = 20

type Swipe struct {
    Content string `json:"content"`
    Reasoning string `json:"reasoning"`
    Truncated bool `json:"truncated"`
    Tools ToolActivities `json:"tools,omitempty"`
    Usage TokenUsage `json:"usage"`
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
    raw, err := jsonColumn(source, "swipes")
    if err != nil || raw == nil {
        *swipes = Swipes{}
        return err
    }

    return json.Unmarshal(raw, (*[]Swipe)(swipes))
}

type Images []string

func (images Images) Value() (driver.Value, error) {
    if images == nil {
        images = Images{}
    }

    raw, err := json.Marshal([]string(images))
    return string(raw), err
}

func (images *Images) Scan(source any) error {
    raw, err := jsonColumn(source, "images")
    if err != nil || raw == nil {
        *images = Images{}
        return err
    }

    return json.Unmarshal(raw, (*[]string)(images))
}

const (
    ToolRunning = "running"
    ToolDone = "done"
    ToolFailed = "failed"
)

type ToolSource struct {
    Title string `json:"title"`
    URL string `json:"url"`
}

type ToolActivity struct {
    ID string `json:"id"`
    Name string `json:"name"`
    Query string `json:"query,omitempty"`
    URL string `json:"url,omitempty"`
    Status string `json:"status"`
    Sources []ToolSource `json:"sources,omitempty"`
    Error string `json:"error,omitempty"`
}

type ToolActivities []ToolActivity

func (activities ToolActivities) Value() (driver.Value, error) {
    if activities == nil {
        activities = ToolActivities{}
    }

    raw, err := json.Marshal([]ToolActivity(activities))
    return string(raw), err
}

func (activities *ToolActivities) Scan(source any) error {
    raw, err := jsonColumn(source, "tools")
    if err != nil || raw == nil {
        *activities = ToolActivities{}
        return err
    }

    return json.Unmarshal(raw, (*[]ToolActivity)(activities))
}

type TokenUsage struct {
    Input int `json:"input"`
    Cached int `json:"cached"`
    Output int `json:"output"`
    Reasoning int `json:"reasoning"`
    Context int `json:"context"`
    Calls int `json:"calls,omitempty"`
    Estimated bool `json:"estimated,omitempty"`
}

func (usage TokenUsage) Add(other TokenUsage) TokenUsage {
    return TokenUsage{
        Input: usage.Input + other.Input, Cached: usage.Cached + other.Cached,
        Output: usage.Output + other.Output, Reasoning: usage.Reasoning + other.Reasoning,
        Context: other.Context, Calls: usage.Calls + other.Calls, Estimated: usage.Estimated || other.Estimated,
    }
}

func (usage TokenUsage) Value() (driver.Value, error) {
    raw, err := json.Marshal(usage)
    return string(raw), err
}

func (usage *TokenUsage) Scan(source any) error {
    raw, err := jsonColumn(source, "usage")
    if err != nil || raw == nil {
        *usage = TokenUsage{}
        return err
    }

    return json.Unmarshal(raw, usage)
}

func jsonColumn(source any, column string) ([]byte, error) {
    switch value := source.(type) {
    case nil:
        return nil, nil
    case []byte:
        return value, nil
    case string:
        return []byte(value), nil
    }

    return nil, errors.New(column + ": unsupported type")
}

func (message ChatMessage) Current() Swipe {
    return Swipe{Content: message.Content, Reasoning: message.Reasoning, Truncated: message.Truncated, Tools: message.Tools, Usage: message.Usage}
}

func (message *ChatMessage) Select(index int) {
    message.SwipeIndex = index
    swipe := message.Swipes[index]
    message.Content, message.Reasoning, message.Truncated, message.Tools = swipe.Content, swipe.Reasoning, swipe.Truncated, swipe.Tools
    message.Usage = swipe.Usage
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
    message.Content, message.Reasoning, message.Truncated, message.Tools = swipe.Content, swipe.Reasoning, swipe.Truncated, swipe.Tools
    message.Usage = swipe.Usage
    if len(message.Swipes) > 0 {
        message.Swipes[message.SwipeIndex] = swipe
    }
}

func (ChatMessage) TableName() string { return "chat_messages" }

const (
    MemoryFact = "fact"
    MemoryChapter = "chapter"
    MemoryByUser = "user"
    MemoryByAuto = "auto"
)

type MemoryEntry struct {
    ID int64 `gorm:"column:id;primaryKey" json:"id"`
    ChatID string `gorm:"column:chat_id;type:uuid" json:"-"`
    Kind string `gorm:"column:kind" json:"kind"`
    Source string `gorm:"column:source" json:"source"`
    FromMessage *int64 `gorm:"column:from_message" json:"-"`
    ToMessage *int64 `gorm:"column:to_message" json:"-"`
    Position int `gorm:"column:position" json:"position"`
    Content string `gorm:"column:content" json:"content"`
    CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (MemoryEntry) TableName() string { return "memory_entries" }
