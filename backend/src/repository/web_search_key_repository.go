package repository

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"

    "gorm.io/gorm"
    "gorm.io/gorm/clause"
)

type WebSearchKeyRepository struct {
    DB *gorm.DB
}

func (repository *WebSearchKeyRepository) Find(ctx context.Context, userID int64) (model.WebSearchKey, bool, error) {
    var key model.WebSearchKey
    ok, err := found(repository.DB.WithContext(ctx).Where("user_id = ?", userID).First(&key).Error)
    return key, ok, err
}

func (repository *WebSearchKeyRepository) Save(ctx context.Context, key *model.WebSearchKey) error {
    return repository.DB.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}}, DoUpdates: clause.AssignmentColumns([]string{"key_enc", "key_hint", "updated_at"})}).Create(key).Error
}

func (repository *WebSearchKeyRepository) Delete(ctx context.Context, userID int64) error {
    return repository.DB.WithContext(ctx).Where("user_id = ?", userID).Delete(&model.WebSearchKey{}).Error
}
