package repository

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "strings"

    "gorm.io/gorm"
)

type ScriptRepository struct {
    DB *gorm.DB
}

type ScriptFilter struct {
    Query string
    Kind string
    Limit int
    Offset int
}

const listColumns = `scripts.id, scripts.owner_id, scripts.name, scripts.kind, scripts.theme,
    scripts.description, scripts.image_url, scripts.message_depth, scripts.lore_placement,
    scripts.insert_depth, scripts.is_public,
    scripts.created_at, scripts.updated_at, users.username AS owner_name,
    (SELECT COUNT(*) FROM script_entries e WHERE e.script_id = scripts.id) AS entry_count,
    (SELECT COUNT(*) FROM character_scripts cs WHERE cs.script_id = scripts.id) AS used_by`

func (repository *ScriptRepository) list(ctx context.Context) *gorm.DB {
    return repository.DB.WithContext(ctx).Model(&model.Script{}).Select(listColumns).
        Joins("JOIN users ON users.id = scripts.owner_id")
}

func (repository *ScriptRepository) ListByOwner(ctx context.Context, ownerID int64) ([]model.Script, error) {
    var list []model.Script
    err := repository.list(ctx).Where("scripts.owner_id = ?", ownerID).Order("scripts.updated_at DESC").Find(&list).Error
    return list, err
}

func (repository *ScriptRepository) ListPublic(ctx context.Context, filter ScriptFilter) ([]model.Script, error) {
    if filter.Limit <= 0 || filter.Limit > 50 {
        filter.Limit = 24
    }

    statement := repository.list(ctx).Where("scripts.is_public")
    if text := strings.TrimSpace(filter.Query); text != "" {
        like := "%" + strings.NewReplacer("%", `\%`, "_", `\_`).Replace(text) + "%"
        statement = statement.Where("scripts.name ILIKE ? OR scripts.description ILIKE ?", like, like)
    }

    if filter.Kind != "" {
        statement = statement.Where("scripts.kind = ?", filter.Kind)
    }

    var list []model.Script
    err := statement.Order("scripts.updated_at DESC").Limit(filter.Limit).Offset(filter.Offset).Find(&list).Error
    return list, err
}

func (repository *ScriptRepository) Find(ctx context.Context, id int64) (model.Script, bool, error) {
    var script model.Script
    ok, err := found(repository.DB.WithContext(ctx).
        Preload("Entries", func(db *gorm.DB) *gorm.DB { return db.Order("position ASC, id ASC") }).
        First(&script, id).Error)
    if ok {
        var name string
        repository.DB.WithContext(ctx).Model(&model.User{}).Select("username").Where("id = ?", script.OwnerID).Scan(&name)
        script.OwnerName, script.EntryCount = name, len(script.Entries)
    }

    return script, ok, err
}

func (repository *ScriptRepository) FindMany(ctx context.Context, ids []int64) ([]model.Script, error) {
    var list []model.Script
    if len(ids) == 0 {
        return list, nil
    }

    err := repository.DB.WithContext(ctx).Select("id, owner_id, name, kind, is_public").Where("id IN ?", ids).Find(&list).Error
    return list, err
}

func (repository *ScriptRepository) Save(ctx context.Context, script *model.Script) error {
    return repository.DB.WithContext(ctx).Omit("Entries").Save(script).Error
}

func (repository *ScriptRepository) DeleteEntries(ctx context.Context, scriptID int64) error {
    return repository.DB.WithContext(ctx).Where("script_id = ?", scriptID).Delete(&model.ScriptEntry{}).Error
}

func (repository *ScriptRepository) CreateEntries(ctx context.Context, entries []model.ScriptEntry) error {
    if len(entries) == 0 {
        return nil
    }

    return repository.DB.WithContext(ctx).Create(&entries).Error
}

func (repository *ScriptRepository) Delete(ctx context.Context, ownerID, id int64) (bool, error) {
    result := repository.DB.WithContext(ctx).Where("owner_id = ? AND id = ?", ownerID, id).Delete(&model.Script{})
    return result.RowsAffected > 0, result.Error
}

func (repository *ScriptRepository) ForCharacter(ctx context.Context, characterID string) ([]model.Script, error) {
    var links []model.CharacterScript
    if err := repository.DB.WithContext(ctx).Where("character_id = ?", characterID).Order("position ASC").Find(&links).Error; err != nil {
        return nil, err
    }

    if len(links) == 0 {
        return nil, nil
    }

    ids := make([]int64, len(links))
    for linkIndex, characterScript := range links {
        ids[linkIndex] = characterScript.ScriptID
    }

    var list []model.Script
    if err := repository.DB.WithContext(ctx).
        Preload("Entries", func(db *gorm.DB) *gorm.DB { return db.Order("position ASC, id ASC") }).
        Where("id IN ?", ids).Find(&list).Error; err != nil {
        return nil, err
    }

    byID := make(map[int64]model.Script, len(list))
    for _, script := range list {
        script.EntryCount = len(script.Entries)
        byID[script.ID] = script
    }

    output := make([]model.Script, 0, len(ids))
    for _, id := range ids {
        if script, ok := byID[id]; ok {
            output = append(output, script)
        }
    }

    return output, nil
}
