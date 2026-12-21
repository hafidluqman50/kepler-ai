package model

import "time"

type WebSearchKey struct {
    UserID int64 `gorm:"column:user_id;primaryKey"`
    KeyEnc []byte `gorm:"column:key_enc"`
    KeyHint string `gorm:"column:key_hint"`
    UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (WebSearchKey) TableName() string { return "web_search_keys" }
