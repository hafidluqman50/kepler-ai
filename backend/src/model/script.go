package model

import (
	"time"

	"github.com/lib/pq"
)

const (
	ScriptLorebook = "lorebook"
	ScriptAdvanced = "advanced"
)

// Script is a reusable lorebook or advanced (JavaScript) script. Characters
// use scripts through character_scripts, in order.
type Script struct {
	ID           int64         `gorm:"column:id;primaryKey" json:"id"`
	OwnerID      int64         `gorm:"column:owner_id" json:"owner_id"`
	Name         string        `gorm:"column:name" json:"name"`
	Kind         string        `gorm:"column:kind" json:"kind"`
	Theme        string        `gorm:"column:theme" json:"theme"`
	Description  string        `gorm:"column:description" json:"description"`
	ImageURL     *string       `gorm:"column:image_url" json:"image_url"`
	MessageDepth int           `gorm:"column:message_depth" json:"message_depth"`
	Code         string        `gorm:"column:code" json:"code,omitempty"`
	IsPublic     bool          `gorm:"column:is_public" json:"is_public"`
	CreatedAt    time.Time     `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time     `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	Entries      []ScriptEntry `gorm:"foreignKey:ScriptID" json:"entries,omitempty"`

	OwnerName  string `gorm:"column:owner_name;->;-:migration" json:"owner_name,omitempty"`
	EntryCount int    `gorm:"column:entry_count;->;-:migration" json:"entry_count"`
	UsedBy     int    `gorm:"column:used_by;->;-:migration" json:"used_by"`
}

func (Script) TableName() string { return "scripts" }

type ScriptEntry struct {
	ID           int64          `gorm:"column:id;primaryKey" json:"id"`
	ScriptID     int64          `gorm:"column:script_id" json:"-"`
	Title        string         `gorm:"column:title" json:"title"`
	Keys         pq.StringArray `gorm:"column:keys;type:text[]" json:"keys"`
	Content      string         `gorm:"column:content" json:"content"`
	AlwaysActive bool           `gorm:"column:always_active" json:"always_active"`
	Enabled      bool           `gorm:"column:enabled" json:"enabled"`
	Priority     int            `gorm:"column:priority" json:"priority"`
	Position     int            `gorm:"column:position" json:"position"`
}

func (ScriptEntry) TableName() string { return "script_entries" }

// CharacterScript links a character to a script, in order.
type CharacterScript struct {
	CharacterID string `gorm:"column:character_id;primaryKey;type:uuid"`
	ScriptID    int64  `gorm:"column:script_id;primaryKey"`
	Position    int    `gorm:"column:position"`
}

func (CharacterScript) TableName() string { return "character_scripts" }
