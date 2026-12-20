package repository

import (
	"context"

	"github.com/hafidluqman50/keplerai-backend/src/model"
	"gorm.io/gorm"
)

type LLMProfileRepository struct {
	DB *gorm.DB
}

func (r *LLMProfileRepository) ListByUser(ctx context.Context, userID int64) ([]model.LLMProfile, error) {
	var list []model.LLMProfile
	err := r.DB.WithContext(ctx).Where("user_id = ?", userID).Order("is_active DESC, id ASC").Find(&list).Error
	return list, err
}

func (r *LLMProfileRepository) FindOwned(ctx context.Context, userID, id int64) (model.LLMProfile, bool, error) {
	var p model.LLMProfile
	ok, err := found(r.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&p).Error)
	return p, ok, err
}

func (r *LLMProfileRepository) FindActive(ctx context.Context, userID int64) (model.LLMProfile, bool, error) {
	var p model.LLMProfile
	ok, err := found(r.DB.WithContext(ctx).Where("user_id = ? AND is_active", userID).First(&p).Error)
	return p, ok, err
}

func (r *LLMProfileRepository) Count(ctx context.Context, userID int64) (int64, error) {
	var n int64
	err := r.DB.WithContext(ctx).Model(&model.LLMProfile{}).Where("user_id = ?", userID).Count(&n).Error
	return n, err
}

// Save inserts or updates a profile. When it is active, the user's other
// profiles are deactivated in the same transaction (llm_profiles_one_active_idx).
func (r *LLMProfileRepository) Save(ctx context.Context, p *model.LLMProfile) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if p.IsActive {
			q := tx.Model(&model.LLMProfile{}).Where("user_id = ? AND is_active", p.UserID)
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

// Delete removes the profile and, if it was active, activates the oldest remaining one.
func (r *LLMProfileRepository) Delete(ctx context.Context, userID, id int64) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var p model.LLMProfile
		if ok, err := found(tx.Where("user_id = ? AND id = ?", userID, id).First(&p).Error); err != nil || !ok {
			return err
		}
		if err := tx.Delete(&p).Error; err != nil {
			return err
		}
		if !p.IsActive {
			return nil
		}
		var next model.LLMProfile
		if ok, err := found(tx.Where("user_id = ?", userID).Order("id ASC").First(&next).Error); err != nil || !ok {
			return err
		}
		return tx.Model(&next).Update("is_active", true).Error
	})
}
