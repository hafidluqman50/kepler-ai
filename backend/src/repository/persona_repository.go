package repository

import (
	"context"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"gorm.io/gorm"
)

type PersonaRepository struct {
	DB *gorm.DB
}

func (r *PersonaRepository) ListByUser(ctx context.Context, userID int64) ([]model.Persona, error) {
	var personas []model.Persona
	err := r.DB.WithContext(ctx).Where("user_id = ?", userID).Order("is_default DESC, id ASC").Find(&personas).Error
	return personas, err
}

func (r *PersonaRepository) FindOwned(ctx context.Context, userID, id int64) (model.Persona, bool, error) {
	var persona model.Persona
	ok, err := found(r.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&persona).Error)
	return persona, ok, err
}

func (r *PersonaRepository) FindDefault(ctx context.Context, userID int64) (model.Persona, bool, error) {
	var persona model.Persona
	ok, err := found(r.DB.WithContext(ctx).Where("user_id = ? AND is_default", userID).First(&persona).Error)
	return persona, ok, err
}

// Save inserts or updates a persona. When it is marked default, every other
// persona of the same user loses the flag in the same transaction, which keeps
// the partial unique index personas_one_default_idx satisfied.
func (r *PersonaRepository) Save(ctx context.Context, persona *model.Persona) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if persona.IsDefault {
			q := tx.Model(&model.Persona{}).Where("user_id = ? AND is_default", persona.UserID)
			if persona.ID != 0 {
				q = q.Where("id <> ?", persona.ID)
			}
			if err := q.Update("is_default", false).Error; err != nil {
				return err
			}
		}
		return tx.Save(persona).Error
	})
}

func (r *PersonaRepository) Delete(ctx context.Context, userID, id int64) error {
	return r.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&model.Persona{}).Error
}
