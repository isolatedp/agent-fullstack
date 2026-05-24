package logics

import (
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/models"
	"agent-fullstack-backend/repositories"
	"agent-fullstack-backend/services"
	"gorm.io/gorm"
)

type UserLogic struct {
	userRepo    *repositories.UserRepository
	authService *services.AuthService
}

func NewUserLogic() *UserLogic {
	return &UserLogic{
		userRepo:    repositories.NewUserRepository(),
		authService: services.NewAuthService(),
	}
}

func (l *UserLogic) CreateUser(username, password, email string) dto.InternalResponse {
	hashedPassword, err := l.authService.HashPassword(password)
	if err != nil {
		return dto.NewInternalResponse(false, "Failed to hash password: "+err.Error(), nil)
	}

	user := &models.User{
		Username:     username,
		PasswordHash: hashedPassword,
		Email:        email,
	}

	return l.userRepo.Create(user)
}

func (l *UserLogic) GetUser(id uint) (*models.User, dto.InternalResponse) {
	return l.userRepo.GetWithRoles(id)
}

func (l *UserLogic) UpdateUser(id uint, username, email string) dto.InternalResponse {
	user, resp := l.userRepo.GetByID(id)
	if !resp.Status {
		return resp
	}

	user.Username = username
	user.Email = email

	return l.userRepo.Update(user)
}

func (l *UserLogic) DeleteUser(id uint) dto.InternalResponse {
	return l.userRepo.Delete(id)
}

func (l *UserLogic) AssignRole(userID uint, roleID uint) dto.InternalResponse {
	user, resp := l.userRepo.GetWithRoles(userID)
	if !resp.Status {
		return resp
	}

	// Note: in a real app, we'd verify the role exists first.
	// For now, we'll just add it to the user's roles list.
	role := models.Role{Model: gorm.Model{ID: roleID}}
	user.Roles = append(user.Roles, role)

	return l.userRepo.Update(user)
}
