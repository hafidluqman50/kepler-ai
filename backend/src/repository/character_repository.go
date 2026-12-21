package repository

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "strings"

    "gorm.io/gorm"
)

type CharacterRepository struct {
    DB *gorm.DB
}

type CharacterFilter struct {
    Query string
    Tags []string
    Limit int
    Offset int
    IncludeLimitless bool
}

func (repository *CharacterRepository) ListPublic(ctx context.Context, filter CharacterFilter) ([]model.Character, error) {
    statement := repository.DB.WithContext(ctx).Model(&model.Character{}).
        Select("characters.*, users.username AS creator_name").
        Joins("JOIN users ON users.id = characters.creator_id").
        Where("characters.is_public")
    if query := strings.TrimSpace(filter.Query); strings.HasPrefix(query, "@") && len(query) > 1 {
        statement = statement.Where("users.username ILIKE ?", likePattern(strings.TrimPrefix(query, "@")))
    } else if query != "" {
        like := likePattern(query)
        statement = statement.Where(`characters.name ILIKE ? OR characters.chat_name ILIKE ? OR characters.tagline ILIKE ?
            OR users.username ILIKE ? OR EXISTS (SELECT 1 FROM unnest(characters.tags) t WHERE t ILIKE ?)`,
            like, like, like, like, like)
    }

    for _, tag := range filter.Tags {
        statement = statement.Where("EXISTS (SELECT 1 FROM unnest(characters.tags) t WHERE LOWER(t) = LOWER(?))", tag)
    }

    if !filter.IncludeLimitless {
        statement = statement.Where("characters.content_rating = ?", "limited")
    }

    if filter.Limit <= 0 || filter.Limit > 50 {
        filter.Limit = 24
    }

    if filter.Offset < 0 {
        filter.Offset = 0
    }

    characters := []model.Character{}
    err := statement.Order("characters.updated_at DESC, characters.id").Limit(filter.Limit).Offset(filter.Offset).Find(&characters).Error
    return characters, err
}

type TagCount struct {
    Tag string `json:"tag"`
    Count int `json:"count"`
}

func (repository *CharacterRepository) PublicTags(ctx context.Context, includeLimitless bool, limit int) ([]TagCount, error) {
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
    output := []TagCount{}
    err := repository.DB.WithContext(ctx).Raw(sql, limit).Scan(&output).Error
    return output, err
}

func (repository *CharacterRepository) ListByCreator(ctx context.Context, creatorID int64) ([]model.Character, error) {
    var characters []model.Character
    err := repository.DB.WithContext(ctx).Where("creator_id = ?", creatorID).Order("updated_at DESC").Find(&characters).Error
    return characters, err
}

func (repository *CharacterRepository) FindWithDefinition(ctx context.Context, id string) (model.Character, bool, error) {
    var character model.Character
    ok, err := found(repository.DB.WithContext(ctx).
        Preload("Greetings", func(db *gorm.DB) *gorm.DB { return db.Order("position ASC") }).
        Where("id = ?", id).First(&character).Error)
    return character, ok, err
}

func (repository *CharacterRepository) ScriptIDs(ctx context.Context, characterID string) ([]int64, error) {
    var ids []int64
    err := repository.DB.WithContext(ctx).Model(&model.CharacterScript{}).Where("character_id = ?", characterID).
        Order("position ASC").Pluck("script_id", &ids).Error
    return ids, err
}

func (repository *CharacterRepository) Save(ctx context.Context, character *model.Character) error {
    return repository.DB.WithContext(ctx).Omit("Greetings").Save(character).Error
}

func (repository *CharacterRepository) DeleteGreetings(ctx context.Context, characterID string) error {
    return repository.DB.WithContext(ctx).Where("character_id = ?", characterID).Delete(&model.CharacterGreeting{}).Error
}

func (repository *CharacterRepository) CreateGreetings(ctx context.Context, greetings []model.CharacterGreeting) error {
    if len(greetings) == 0 {
        return nil
    }

    return repository.DB.WithContext(ctx).Create(&greetings).Error
}

func (repository *CharacterRepository) DeleteScriptLinks(ctx context.Context, characterID string) error {
    return repository.DB.WithContext(ctx).Where("character_id = ?", characterID).Delete(&model.CharacterScript{}).Error
}

func (repository *CharacterRepository) CreateScriptLinks(ctx context.Context, links []model.CharacterScript) error {
    if len(links) == 0 {
        return nil
    }

    return repository.DB.WithContext(ctx).Create(&links).Error
}

func (repository *CharacterRepository) Delete(ctx context.Context, creatorID int64, id string) (bool, error) {
    result := repository.DB.WithContext(ctx).Where("creator_id = ? AND id = ?", creatorID, id).Delete(&model.Character{})
    return result.RowsAffected > 0, result.Error
}
