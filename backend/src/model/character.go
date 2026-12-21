package model

import (
	"time"

	"github.com/lib/pq"
)

type Character struct {
	ID        string `gorm:"column:id;primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	CreatorID int64  `gorm:"column:creator_id" json:"creator_id"`
	// CreatorName is the creator's username, filled by list queries (read-only).
	CreatorName       string         `gorm:"->;column:creator_name" json:"creator_name,omitempty"`
	Name              string         `gorm:"column:name" json:"name"`
	ChatName          string         `gorm:"column:chat_name" json:"chat_name"`
	Tagline           string         `gorm:"column:tagline" json:"tagline"`
	DescriptionMD     string         `gorm:"column:description_md" json:"description_md"`
	Personality       string         `gorm:"column:personality" json:"personality"`
	Scenario          string         `gorm:"column:scenario" json:"scenario"`
	ExampleDialogue   string         `gorm:"column:example_dialogue" json:"example_dialogue"`
	AvatarURL         *string        `gorm:"column:avatar_url" json:"avatar_url"`
	CoverURL          *string        `gorm:"column:cover_url" json:"cover_url"`
	Tags              pq.StringArray `gorm:"column:tags;type:text[]" json:"tags"`
	ContentRating     string         `gorm:"column:content_rating" json:"content_rating"` // "limited" | "limitless"
	IsPublic          bool           `gorm:"column:is_public" json:"is_public"`
	DefinitionVisible bool           `gorm:"column:definition_visible" json:"definition_visible"`
	CreatedAt         time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`

	Greetings []CharacterGreeting `gorm:"foreignKey:CharacterID" json:"greetings,omitempty"`
	// Scripts are loaded separately (ScriptRepository.ForCharacter), in order.
	Scripts []Script `gorm:"-" json:"scripts,omitempty"`
}

func (Character) TableName() string { return "characters" }

// PromptName is the name used for {{char}}: the chat name when set.
func (c Character) PromptName() string {
	if c.ChatName != "" {
		return c.ChatName
	}
	return c.Name
}

type CharacterGreeting struct {
	ID          int64  `gorm:"column:id;primaryKey" json:"id"`
	CharacterID string `gorm:"column:character_id;type:uuid" json:"-"`
	Position    int    `gorm:"column:position" json:"position"`
	Content     string `gorm:"column:content" json:"content"`
}

func (CharacterGreeting) TableName() string { return "character_greetings" }
