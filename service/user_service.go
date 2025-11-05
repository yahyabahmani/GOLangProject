package service

import (
	"GO_lang_project/models"
	"GO_lang_project/repository"
	"fmt"
)

type UserService struct {
	userRepository *repository.UserRepository
}

func NewUserService(userRepository *repository.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (u *UserService) Register(name, email, password string) error {
	user := models.User{Name: name, Email: email, Password: password}
	return u.userRepository.CreateUser(&user)
}

func (u *UserService) LoginUser(email, password string) (*models.User, error) {
	user, err := u.userRepository.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}

	if user.Password != password {
		return nil, fmt.Errorf("invalid credentials")
	}

	return user, nil
}
