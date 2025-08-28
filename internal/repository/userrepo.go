package repository

import (
	"email-send/internal/model"
	"errors"
	"golang.org/x/net/context"
	"gorm.io/gorm"
)

type UserRepository struct {
	dbLink *gorm.DB
}

func NewUserRepository(dbLink *gorm.DB) *UserRepository {
	return &UserRepository{dbLink}
}

func (r *UserRepository) GetUserEmail(ctx context.Context, userId string) (*model.User, error) {
	var user model.User
	if err := r.dbLink.WithContext(ctx).
		Where(`"uid" = ?`, userId).
		First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
