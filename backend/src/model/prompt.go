package model

import "time"

type Prompt struct {
    ID int64 `gorm:"column:id;primaryKey" json:"id"`
    UserID int64 `gorm:"column:user_id" json:"-"`
    Title string `gorm:"column:title" json:"title"`
    Content string `gorm:"column:content" json:"content"`
    IsActive bool `gorm:"column:is_active" json:"is_active"`
    CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
    UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Prompt) TableName() string { return "prompts" }
