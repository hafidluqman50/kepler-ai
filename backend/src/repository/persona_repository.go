package repository

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"

    "gorm.io/gorm"
)

type PersonaRepository struct {
    DB *gorm.DB
}

func (repository *PersonaRepository) ListByUser(ctx context.Context, userID int64) ([]model.Persona, error) {
    var personas []model.Persona
    err := repository.DB.WithContext(ctx).Where("user_id = ?", userID).Order("is_default DESC, id ASC").Find(&personas).Error
    return personas, err
}

func (repository *PersonaRepository) FindOwned(ctx context.Context, userID, id int64) (model.Persona, bool, error) {
    var persona model.Persona
    ok, err := found(repository.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).First(&persona).Error)
    return persona, ok, err
}

func (repository *PersonaRepository) FindDefault(ctx context.Context, userID int64) (model.Persona, bool, error) {
    var persona model.Persona
    ok, err := found(repository.DB.WithContext(ctx).Where("user_id = ? AND is_default", userID).First(&persona).Error)
    return persona, ok, err
}

func (repository *PersonaRepository) ClearDefault(ctx context.Context, userID int64, exceptID int64) error {
    return repository.DB.WithContext(ctx).Model(&model.Persona{}).Where("user_id = ? AND is_default AND id <> ?", userID, exceptID).Update("is_default", false).Error
}

func (repository *PersonaRepository) Save(ctx context.Context, persona *model.Persona) error {
    return repository.DB.WithContext(ctx).Save(persona).Error
}

func (repository *PersonaRepository) Delete(ctx context.Context, userID, id int64) error {
    return repository.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Delete(&model.Persona{}).Error
}
