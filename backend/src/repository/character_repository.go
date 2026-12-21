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
	// Query matches name, chat name, tagline, any tag or the creator's
	// username; "@name" matches the creator only.
	Query string
	// Tags keeps characters that carry every tag (case-insensitive).
	Tags   []string
	Limit  int
	Offset int
	// IncludeLimitless is false for signed-out viewers, who only see "limited" characters.
	IncludeLimitless bool
}

func (r *CharacterRepository) ListPublic(ctx context.Context, f CharacterFilter) ([]model.Character, error) {
	q := r.DB.WithContext(ctx).Model(&model.Character{}).
		Select("characters.*, users.username AS creator_name").
		Joins("JOIN users ON users.id = characters.creator_id").
		Where("characters.is_public")
	if query := strings.TrimSpace(f.Query); strings.HasPrefix(query, "@") && len(query) > 1 {
		q = q.Where("users.username ILIKE ?", likePattern(strings.TrimPrefix(query, "@")))
	} else if query != "" {
		like := likePattern(query)
		q = q.Where(`characters.name ILIKE ? OR characters.chat_name ILIKE ? OR characters.tagline ILIKE ?
			OR users.username ILIKE ? OR EXISTS (SELECT 1 FROM unnest(characters.tags) t WHERE t ILIKE ?)`,
			like, like, like, like, like)
	}
	for _, tag := range f.Tags {
		q = q.Where("EXISTS (SELECT 1 FROM unnest(characters.tags) t WHERE LOWER(t) = LOWER(?))", tag)
	}
	if !f.IncludeLimitless {
		q = q.Where("characters.content_rating = ?", "limited")
	}
	if f.Limit <= 0 || f.Limit > 50 {
		f.Limit = 24
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	characters := []model.Character{}
	err := q.Order("characters.updated_at DESC, characters.id").Limit(f.Limit).Offset(f.Offset).Find(&characters).Error
	return characters, err
}

// TagCount is one tag and how many visible public characters carry it.
type TagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// PublicTags lists the tags of public characters the viewer may see, most
// used first. Tags are grouped case-insensitively and shown in their most
// common spelling. limit is clamped to 1–100 (default 30).
func (r *CharacterRepository) PublicTags(ctx context.Context, includeLimitless bool, limit int) ([]TagCount, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rating := ""
	if !includeLimitless {
		rating = "AND c.content_rating = 'limited'"
	}
	sql := `SELECT mode() WITHIN GROUP (ORDER BY t) AS tag, COUNT(DISTINCT c.id) AS count
	FROM characters c, unnest(c.tags) t
	WHERE c.is_public ` + rating + `
	GROUP BY LOWER(t)
	ORDER BY count DESC, LOWER(t) ASC
	LIMIT ?`
	out := []TagCount{} // [] rather than null when nothing is visible
	err := r.DB.WithContext(ctx).Raw(sql, limit).Scan(&out).Error
	return out, err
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
