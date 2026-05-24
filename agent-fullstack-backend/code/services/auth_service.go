package services

import (
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/models"
	"agent-fullstack-backend/repositories"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repositories.UserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		userRepo: repositories.NewUserRepository(),
	}
}

func (s *AuthService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func (s *AuthService) CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func (s *AuthService) Authenticate(username, password string) (*models.User, dto.InternalResponse) {
	user, resp := s.userRepo.GetByUsername(username)
	if resp.Status == false {
		return nil, dto.NewInternalResponse(false, "Invalid username or password", nil)
	}

	if !s.CheckPasswordHash(password, user.PasswordHash) {
		return nil, dto.NewInternalResponse(false, "Invalid username or password", nil)
	}

	return user, dto.NewInternalResponse(true, "Authentication successful", user)
}
