package service

import (
	"errors"
	"fmt"
	"session-17/model"
	"session-17/repository"
)

type AuthService interface {
	Login(email, password string) (*model.User, error)
}

type authService struct {
	Repo repository.Repository
}

func NewAuthService(repo repository.Repository) AuthService {
	return &authService{Repo: repo}
}

func (s *authService) Login(email, password string) (*model.User, error) {
	fmt.Printf("DEBUG: Searching user with email: %s\n", email)

	user, err := s.Repo.UserRepo.FindByEmail(email)
	if err != nil {
		fmt.Printf("DEBUG: Query error: %v\n", err)
		return nil, errors.New("user not found")
	}

	if user == nil {
		fmt.Printf("DEBUG: User is nil\n")
		return nil, errors.New("user not found")
	}

	fmt.Printf("DEBUG: User found - Email: %s, Password stored: %s\n", user.Email, user.Password)

	if user.Password != password {
		fmt.Printf("DEBUG: Password mismatch. Expected: %s, Got: %s\n", user.Password, password)
		return nil, errors.New("incorrect password")
	}

	return user, nil
}
