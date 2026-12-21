package repository

import (
	"errors"

	"gorm.io/gorm"
)

type Registry struct {
	DB        *gorm.DB
	User      *UserRepository
	Persona   *PersonaRepository
	Prompt    *PromptRepository
	Character *CharacterRepository
	Chat      *ChatRepository
	LLM       *LLMProfileRepository
	Script    *ScriptRepository
}

func NewRegistry(db *gorm.DB) *Registry {
	return &Registry{
		DB:        db,
		User:      &UserRepository{DB: db},
		Persona:   &PersonaRepository{DB: db},
		Prompt:    &PromptRepository{DB: db},
		Character: &CharacterRepository{DB: db},
		Chat:      &ChatRepository{DB: db},
		LLM:       &LLMProfileRepository{DB: db},
		Script:    &ScriptRepository{DB: db},
	}
}

// found turns gorm's not-found error into (false, nil) so callers branch on a bool.
func found(err error) (bool, error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return err == nil, err
}
