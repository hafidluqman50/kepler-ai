package repository

import (
	"context"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"gorm.io/gorm"
)

type PromptRepository struct {
	DB *gorm.DB
}

func (r *PromptRepository) ListByUser(ctx context.Context, userID int64) ([]model.Prompt, error) {
	var prompts []model.Prompt
	err := r.DB.WithContext(ctx).Where("user_id = ?", userID).Order("is_active DESC, updated_at DESC, id DESC").Find(&prompts).Error
	return prompts, err
}

func (r *PromptRepository) FindOwned(ctx context.Context, userID, id int64) (model.Prompt, bool, error) {
	var p model.Prompt
	ok, err := found(r.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&p).Error)
	return p, ok, err
}

func (r *PromptRepository) FindActive(ctx context.Context, userID int64) (model.Prompt, bool, error) {
	var p model.Prompt
	ok, err := found(r.DB.WithContext(ctx).Where("user_id = ? AND is_active", userID).First(&p).Error)
	return p, ok, err
}

// Save inserts or updates a prompt. When it is active, every other prompt of
// the same user loses the flag in the same transaction (prompts_one_active_idx).
func (r *PromptRepository) Save(ctx context.Context, p *model.Prompt) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if p.IsActive {
			q := tx.Model(&model.Prompt{}).Where("user_id = ? AND is_active", p.UserID)
			if p.ID != 0 {
				q = q.Where("id <> ?", p.ID)
			}
			if err := q.Update("is_active", false).Error; err != nil {
				return err
			}
		}
		return tx.Save(p).Error
	})
}

// SetActive makes prompt id the user's active one; nil clears it (Kepler
// default). It reports false when id is not one of the user's prompts.
func (r *PromptRepository) SetActive(ctx context.Context, userID int64, id *int64) (bool, error) {
	ok := true
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Prompt{}).Where("user_id = ? AND is_active", userID).Update("is_active", false).Error; err != nil {
			return err
		}
		if id == nil {
			return nil
		}
		res := tx.Model(&model.Prompt{}).Where("user_id = ? AND id = ?", userID, *id).Update("is_active", true)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			ok = false
			return gorm.ErrRecordNotFound // roll back the clear
		}
		return nil
	})
	if !ok {
		return false, nil
	}
	return true, err
}

func (r *PromptRepository) Delete(ctx context.Context, userID, id int64) error {
	return r.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&model.Prompt{}).Error
}
