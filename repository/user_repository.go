package repository

import (
	"GO_lang_project/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (u *UserRepository) CreateUser(user *models.User) error {
	result := u.db.Create(user)
	return result.Error
}
func (u *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	result := u.db.Where("email = ?", email).First(&user)
	return &user, result.Error
}
