package repository

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"

    "gorm.io/gorm"
)

type LLMProfileRepository struct {
    DB *gorm.DB
}

func (repository *LLMProfileRepository) ListByUser(ctx context.Context, userID int64) ([]model.LLMProfile, error) {
    var list []model.LLMProfile
    err := repository.DB.WithContext(ctx).Where("user_id = ?", userID).Order("is_active DESC, id ASC").Find(&list).Error
    return list, err
}

func (repository *LLMProfileRepository) FindOwned(ctx context.Context, userID, id int64) (model.LLMProfile, bool, error) {
    var profile model.LLMProfile
    ok, err := found(repository.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&profile).Error)
    return profile, ok, err
}

func (repository *LLMProfileRepository) FindActive(ctx context.Context, userID int64) (model.LLMProfile, bool, error) {
    var profile model.LLMProfile
    ok, err := found(repository.DB.WithContext(ctx).Where("user_id = ? AND is_active", userID).First(&profile).Error)
    return profile, ok, err
}

func (repository *LLMProfileRepository) Count(ctx context.Context, userID int64) (int64, error) {
    var count int64
    err := repository.DB.WithContext(ctx).Model(&model.LLMProfile{}).Where("user_id = ?", userID).Count(&count).Error
    return count, err
}

func (repository *LLMProfileRepository) ClearActive(ctx context.Context, userID int64, exceptID int64) error {
    return repository.DB.WithContext(ctx).Model(&model.LLMProfile{}).Where("user_id = ? AND is_active AND id <> ?", userID, exceptID).Update("is_active", false).Error
}

func (repository *LLMProfileRepository) Save(ctx context.Context, profile *model.LLMProfile) error {
    return repository.DB.WithContext(ctx).Save(profile).Error
}

func (repository *LLMProfileRepository) Delete(ctx context.Context, profile *model.LLMProfile) error {
    return repository.DB.WithContext(ctx).Delete(profile).Error
}

func (repository *LLMProfileRepository) FindOldest(ctx context.Context, userID int64) (model.LLMProfile, bool, error) {
    var profile model.LLMProfile
    ok, err := found(repository.DB.WithContext(ctx).Where("user_id = ?", userID).Order("id ASC").First(&profile).Error)
    return profile, ok, err
}

func (repository *LLMProfileRepository) SetActive(ctx context.Context, profile *model.LLMProfile) error {
    return repository.DB.WithContext(ctx).Model(profile).Update("is_active", true).Error
}
