package repository

import (
	"context"
	"strings"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"gorm.io/gorm"
)

type CharacterRepository struct {
	DB *gorm.DB
}

type CharacterFilter struct {
	Query  string
	Tag    string
	Limit  int
	Offset int
	// IncludeLimitless is false for signed-out viewers, who only see "limited" characters.
	IncludeLimitless bool
}

func (r *CharacterRepository) ListPublic(ctx context.Context, f CharacterFilter) ([]model.Character, error) {
	q := r.DB.WithContext(ctx).Where("is_public")
	if f.Query != "" {
		like := "%" + strings.ToLower(f.Query) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(tagline) LIKE ?", like, like)
	}
	if f.Tag != "" {
		q = q.Where("? = ANY(tags)", f.Tag)
	}
	if !f.IncludeLimitless {
		q = q.Where("content_rating = ?", "limited")
	}
	if f.Limit <= 0 || f.Limit > 50 {
		f.Limit = 24
	}
	var characters []model.Character
	err := q.Order("updated_at DESC").Limit(f.Limit).Offset(f.Offset).Find(&characters).Error
	return characters, err
}

func (r *CharacterRepository) ListByCreator(ctx context.Context, creatorID int64) ([]model.Character, error) {
	var characters []model.Character
	err := r.DB.WithContext(ctx).Where("creator_id = ?", creatorID).Order("updated_at DESC").Find(&characters).Error
	return characters, err
}

// FindWithDefinition loads a character with its greetings, ordered by position.
// Scripts are loaded by ScriptRepository.ForCharacter.
func (r *CharacterRepository) FindWithDefinition(ctx context.Context, id string) (model.Character, bool, error) {
	var character model.Character
	ok, err := found(r.DB.WithContext(ctx).
		Preload("Greetings", func(db *gorm.DB) *gorm.DB { return db.Order("position ASC") }).
		Where("id = ?", id).First(&character).Error)
	return character, ok, err
}

// ScriptIDs returns the ids of the character's scripts in order.
func (r *CharacterRepository) ScriptIDs(ctx context.Context, characterID string) ([]int64, error) {
	var ids []int64
	err := r.DB.WithContext(ctx).Model(&model.CharacterScript{}).Where("character_id = ?", characterID).
		Order("position ASC").Pluck("script_id", &ids).Error
	return ids, err
}

// SaveWithDefinition writes the character and replaces its greetings and
// script links wholesale. The editor always sends the full set, so a replace
// is simpler and safer than diffing rows.
func (r *CharacterRepository) SaveWithDefinition(ctx context.Context, character *model.Character, scriptIDs []int64) error {
	greetings := character.Greetings
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Greetings").Save(character).Error; err != nil {
			return err
		}
		if err := tx.Where("character_id = ?", character.ID).Delete(&model.CharacterGreeting{}).Error; err != nil {
			return err
		}
		if err := tx.Where("character_id = ?", character.ID).Delete(&model.CharacterScript{}).Error; err != nil {
			return err
		}
		for i := range greetings {
			greetings[i].ID, greetings[i].CharacterID, greetings[i].Position = 0, character.ID, i
		}
		if len(greetings) > 0 {
			if err := tx.Create(&greetings).Error; err != nil {
				return err
			}
		}
		links := make([]model.CharacterScript, len(scriptIDs))
		for i, id := range scriptIDs {
			links[i] = model.CharacterScript{CharacterID: character.ID, ScriptID: id, Position: i}
		}
		if len(links) > 0 {
			if err := tx.Create(&links).Error; err != nil {
				return err
			}
		}
		character.Greetings = greetings
		return nil
	})
}

func (r *CharacterRepository) Delete(ctx context.Context, creatorID int64, id string) (bool, error) {
	res := r.DB.WithContext(ctx).Where("creator_id = ? AND id = ?", creatorID, id).Delete(&model.Character{})
	return res.RowsAffected > 0, res.Error
}
