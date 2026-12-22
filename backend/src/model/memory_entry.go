package model

import (
    "time"
)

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
