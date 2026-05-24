package repositories

import (
	"agent-fullstack-backend/core/config"
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository() *UserRepository {
	return &UserRepository{db: config.DB}
}

func (r *UserRepository) Create(user *models.User) dto.InternalResponse {
	if err := r.db.Create(user).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to create user: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "User created successfully", nil)
}

func (r *UserRepository) GetByID(id uint) (*models.User, dto.InternalResponse) {
	var user models.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, dto.NewInternalResponse(false, "User not found: "+err.Error(), nil)
	}
	return &user, dto.NewInternalResponse(true, "User found", nil)
}

func (r *UserRepository) GetByUsername(username string) (*models.User, dto.InternalResponse) {
	var user models.User
	if err := r.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, dto.NewInternalResponse(false, "User not found: "+err.Error(), nil)
	}
	return &user, dto.NewInternalResponse(true, "User found", nil)
}

func (r *UserRepository) Update(user *models.User) dto.InternalResponse {
	if err := r.db.Save(user).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to update user: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "User updated successfully", nil)
}

func (r *UserRepository) Delete(id uint) dto.InternalResponse {
	if err := r.db.Delete(&models.User{}, id).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to delete user: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "User deleted successfully", nil)
}

func (r *UserRepository) GetWithRoles(id uint) (*models.User, dto.InternalResponse) {
	var user models.User
	if err := r.db.Preload("Roles").First(&user, id).Error; err != nil {
		return nil, dto.NewInternalResponse(false, "User not found: "+err.Error(), nil)
	}
	return &user, dto.NewInternalResponse(true, "User found with roles", nil)
}
