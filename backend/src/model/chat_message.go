package model

import (
    "time"

    "gorm.io/gorm"
)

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
    Scene *Scene `gorm:"column:scene;type:jsonb" json:"scene"`
    SilenceHours int `gorm:"column:silence_hours" json:"silence_hours"`
    CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (ChatMessage) TableName() string { return "chat_messages" }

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

func (message ChatMessage) Current() Swipe {
    return Swipe{Content: message.Content, Reasoning: message.Reasoning, Truncated: message.Truncated, Tools: message.Tools, Usage: message.Usage, Scene: message.Scene}
}

func (message *ChatMessage) Select(index int) {
    message.SwipeIndex = index
    swipe := message.Swipes[index]
    message.Content, message.Reasoning, message.Truncated, message.Tools = swipe.Content, swipe.Reasoning, swipe.Truncated, swipe.Tools
    message.Usage, message.Scene = swipe.Usage, swipe.Scene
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
    message.Usage, message.Scene = swipe.Usage, swipe.Scene
    if len(message.Swipes) > 0 {
        message.Swipes[message.SwipeIndex] = swipe
    }
}
