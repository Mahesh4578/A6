package services

import (
	"errors"
	
	"github.com/leelamahesh/A6/backend/internal/models"
	"github.com/leelamahesh/A6/backend/internal/repository"
	"github.com/leelamahesh/A6/backend/internal/utils"
)

type UserService interface {
	Register(user *models.User) (*models.User, error)
	Login(email, password string) (string, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) Register(user *models.User) (*models.User, error) {
	// Validate password strength
	if err := utils.ValidatePasswordStrength(user.Password); err != nil {
		return nil, err
	}
	
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return nil, err
	}
	user.Password = hashedPassword
	return s.userRepo.CreateUser(user)
}

func (s *userService) Login(email, password string) (string, error) {
	user, err := s.userRepo.GetUserByEmail(email)
	if err != nil {
		return "", err
	}

	// Verify password using custom utility
	if !utils.VerifyPassword(password, user.Password) {
		return "", errors.New("invalid credentials")
	}

	// Generate JWT token using custom utility
	// Use the user's actual role from database, default to customer if empty
	role := user.Role
	if role == "" {
		role = "customer"
	}
	token, err := utils.GenerateJWT(user.ID, user.Email, role)
	if err != nil {
		return "", err
	}

	return token, nil
}
