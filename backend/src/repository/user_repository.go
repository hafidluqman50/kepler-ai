package repository

import (
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/model"
    "strings"

    "gorm.io/gorm"
)

type UserRepository struct {
    DB *gorm.DB
}

func (repository *UserRepository) Create(ctx context.Context, user *model.User) error {
    return repository.DB.WithContext(ctx).Create(user).Error
}

func (repository *UserRepository) FindByEmail(ctx context.Context, email string) (model.User, bool, error) {
    var user model.User
    ok, err := found(repository.DB.WithContext(ctx).Where("LOWER(email) = ?", strings.ToLower(email)).First(&user).Error)
    return user, ok, err
}

func (repository *UserRepository) FindByID(ctx context.Context, id int64) (model.User, bool, error) {
    var user model.User
    ok, err := found(repository.DB.WithContext(ctx).First(&user, id).Error)
    return user, ok, err
}

func (repository *UserRepository) ExistsByUsernameOrEmail(ctx context.Context, username, email string) (bool, error) {
    var count int64
    err := repository.DB.WithContext(ctx).Model(&model.User{}).
        Where("LOWER(username) = ? OR LOWER(email) = ?", strings.ToLower(username), strings.ToLower(email)).
        Count(&count).Error
    return count > 0, err
}
