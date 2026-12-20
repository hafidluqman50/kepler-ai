package model

import "time"

type Persona struct {
	ID          int64     `gorm:"column:id;primaryKey" json:"id"`
	UserID      int64     `gorm:"column:user_id" json:"-"`
	Name        string    `gorm:"column:name" json:"name"`
	Description string    `gorm:"column:description" json:"description"`
	AvatarURL   *string   `gorm:"column:avatar_url" json:"avatar_url"`
	IsDefault   bool      `gorm:"column:is_default" json:"is_default"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Persona) TableName() string { return "personas" }
