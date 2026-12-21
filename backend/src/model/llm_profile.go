package model

import "time"

// LLMProfile is one OpenAI-compatible endpoint a user has set up. The API key
// is stored encrypted and never serialised; use APIKeyHint to show it.
type LLMProfile struct {
	ID         int64  `gorm:"column:id;primaryKey" json:"id"`
	UserID     int64  `gorm:"column:user_id" json:"-"`
	Name       string `gorm:"column:name" json:"name"`
	BaseURL    string `gorm:"column:base_url" json:"base_url"`
	APIKeyEnc  []byte `gorm:"column:api_key_enc" json:"-"`
	APIKeyHint string `gorm:"column:api_key_hint" json:"api_key_hint"`
	Model      string `gorm:"column:model" json:"model"`
	// CustomPrompt is legacy: prompts moved to the prompts table (migration
	// 007). Kept so existing rows load; never shown or used.
	CustomPrompt string    `gorm:"column:custom_prompt" json:"-"`
	IsActive     bool      `gorm:"column:is_active" json:"is_active"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (LLMProfile) TableName() string { return "llm_profiles" }

// HasAPIKey reports whether a key is stored, for the JSON view.
func (p LLMProfile) HasAPIKey() bool { return len(p.APIKeyEnc) > 0 }
