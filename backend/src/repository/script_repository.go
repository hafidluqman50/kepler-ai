package repository

import (
	"context"
	"strings"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"gorm.io/gorm"
)

type ScriptRepository struct {
	DB *gorm.DB
}

type ScriptFilter struct {
	Query  string
	Kind   string
	Limit  int
	Offset int
}

// listColumns adds owner name, entry count and how many characters use it.
const listColumns = `scripts.id, scripts.owner_id, scripts.name, scripts.kind, scripts.theme,
	scripts.description, scripts.image_url, scripts.message_depth, scripts.is_public,
	scripts.created_at, scripts.updated_at, users.username AS owner_name,
	(SELECT COUNT(*) FROM script_entries e WHERE e.script_id = scripts.id) AS entry_count,
	(SELECT COUNT(*) FROM character_scripts cs WHERE cs.script_id = scripts.id) AS used_by`

func (r *ScriptRepository) list(ctx context.Context) *gorm.DB {
	return r.DB.WithContext(ctx).Model(&model.Script{}).Select(listColumns).
		Joins("JOIN users ON users.id = scripts.owner_id")
}

func (r *ScriptRepository) ListByOwner(ctx context.Context, ownerID int64) ([]model.Script, error) {
	var list []model.Script
	err := r.list(ctx).Where("scripts.owner_id = ?", ownerID).Order("scripts.updated_at DESC").Find(&list).Error
	return list, err
}

func (r *ScriptRepository) ListPublic(ctx context.Context, f ScriptFilter) ([]model.Script, error) {
	if f.Limit <= 0 || f.Limit > 50 {
		f.Limit = 24
	}
	q := r.list(ctx).Where("scripts.is_public")
	if s := strings.TrimSpace(f.Query); s != "" {
		like := "%" + strings.NewReplacer("%", `\%`, "_", `\_`).Replace(s) + "%"
		q = q.Where("scripts.name ILIKE ? OR scripts.description ILIKE ?", like, like)
	}
	if f.Kind != "" {
		q = q.Where("scripts.kind = ?", f.Kind)
	}
	var list []model.Script
	err := q.Order("scripts.updated_at DESC").Limit(f.Limit).Offset(f.Offset).Find(&list).Error
	return list, err
}

// Find loads a script with its entries in order.
func (r *ScriptRepository) Find(ctx context.Context, id int64) (model.Script, bool, error) {
	var s model.Script
	ok, err := found(r.DB.WithContext(ctx).
		Preload("Entries", func(db *gorm.DB) *gorm.DB { return db.Order("position ASC, id ASC") }).
		First(&s, id).Error)
	if ok {
		var name string
		r.DB.WithContext(ctx).Model(&model.User{}).Select("username").Where("id = ?", s.OwnerID).Scan(&name)
		s.OwnerName, s.EntryCount = name, len(s.Entries)
	}
	return s, ok, err
}

// FindMany returns the scripts with these ids (no entries), in any order.
func (r *ScriptRepository) FindMany(ctx context.Context, ids []int64) ([]model.Script, error) {
	var list []model.Script
	if len(ids) == 0 {
		return list, nil
	}
	err := r.DB.WithContext(ctx).Select("id, owner_id, name, kind, is_public").Where("id IN ?", ids).Find(&list).Error
	return list, err
}

// SaveWithEntries writes the script and replaces its entries.
func (r *ScriptRepository) SaveWithEntries(ctx context.Context, s *model.Script) error {
	entries := s.Entries
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Entries").Save(s).Error; err != nil {
			return err
		}
		if err := tx.Where("script_id = ?", s.ID).Delete(&model.ScriptEntry{}).Error; err != nil {
			return err
		}
		for i := range entries {
			entries[i].ID, entries[i].ScriptID, entries[i].Position = 0, s.ID, i
		}
		if len(entries) > 0 {
			if err := tx.Create(&entries).Error; err != nil {
				return err
			}
		}
		s.Entries, s.EntryCount = entries, len(entries)
		return nil
	})
}

func (r *ScriptRepository) Delete(ctx context.Context, ownerID, id int64) (bool, error) {
	res := r.DB.WithContext(ctx).Where("owner_id = ? AND id = ?", ownerID, id).Delete(&model.Script{})
	return res.RowsAffected > 0, res.Error
}

// ForCharacter returns the character's scripts in their attached order,
// with entries. Code is included: the caller decides who may see it.
func (r *ScriptRepository) ForCharacter(ctx context.Context, characterID string) ([]model.Script, error) {
	var links []model.CharacterScript
	if err := r.DB.WithContext(ctx).Where("character_id = ?", characterID).Order("position ASC").Find(&links).Error; err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return nil, nil
	}
	ids := make([]int64, len(links))
	for i, l := range links {
		ids[i] = l.ScriptID
	}
	var list []model.Script
	if err := r.DB.WithContext(ctx).
		Preload("Entries", func(db *gorm.DB) *gorm.DB { return db.Order("position ASC, id ASC") }).
		Where("id IN ?", ids).Find(&list).Error; err != nil {
		return nil, err
	}
	byID := make(map[int64]model.Script, len(list))
	for _, s := range list {
		s.EntryCount = len(s.Entries)
		byID[s.ID] = s
	}
	out := make([]model.Script, 0, len(ids))
	for _, id := range ids {
		if s, ok := byID[id]; ok {
			out = append(out, s)
		}
	}
	return out, nil
}
