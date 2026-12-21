package repository

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"

    "gorm.io/gorm"
)

type PromptRepository struct {
    DB *gorm.DB
}

func (repository *PromptRepository) ListByUser(ctx context.Context, userID int64) ([]model.Prompt, error) {
    var prompts []model.Prompt
    err := repository.DB.WithContext(ctx).Where("user_id = ?", userID).Order("is_active DESC, updated_at DESC, id DESC").Find(&prompts).Error
    return prompts, err
}

func (repository *PromptRepository) FindOwned(ctx context.Context, userID, id int64) (model.Prompt, bool, error) {
    var prompt model.Prompt
    ok, err := found(repository.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&prompt).Error)
    return prompt, ok, err
}

func (repository *PromptRepository) FindActive(ctx context.Context, userID int64) (model.Prompt, bool, error) {
    var prompt model.Prompt
    ok, err := found(repository.DB.WithContext(ctx).Where("user_id = ? AND is_active", userID).First(&prompt).Error)
    return prompt, ok, err
}

func (repository *PromptRepository) ClearActive(ctx context.Context, userID int64, exceptID int64) error {
    return repository.DB.WithContext(ctx).Model(&model.Prompt{}).Where("user_id = ? AND is_active AND id <> ?", userID, exceptID).Update("is_active", false).Error
}

func (repository *PromptRepository) Save(ctx context.Context, prompt *model.Prompt) error {
    return repository.DB.WithContext(ctx).Save(prompt).Error
}

func (repository *PromptRepository) Activate(ctx context.Context, userID int64, id int64) (bool, error) {
    result := repository.DB.WithContext(ctx).Model(&model.Prompt{}).Where("user_id = ? AND id = ?", userID, id).Update("is_active", true)
    return result.RowsAffected > 0, result.Error
}

func (repository *PromptRepository) Delete(ctx context.Context, userID, id int64) error {
    return repository.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&model.Prompt{}).Error
}
