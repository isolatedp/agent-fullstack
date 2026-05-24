package repositories

import (
	"agent-fullstack-backend/core/config"
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/models"
	"gorm.io/gorm"
)

type RoleRepository struct {
	db *gorm.DB
}

func NewRoleRepository() *RoleRepository {
	return &RoleRepository{db: config.DB}
}

func (r *RoleRepository) Create(role *models.Role) dto.InternalResponse {
	if err := r.db.Create(role).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to create role: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "Role created successfully", nil)
}

func (r *RoleRepository) GetByID(id uint) (*models.Role, dto.InternalResponse) {
	var role models.Role
	if err := r.db.First(&role, id).Error; err != nil {
		return nil, dto.NewInternalResponse(false, "Role not found: "+err.Error(), nil)
	}
	return &role, dto.NewInternalResponse(true, "Role found", nil)
}

func (r *RoleRepository) GetByName(name string) (*models.Role, dto.InternalResponse) {
	var role models.Role
	if err := r.db.Where("role_name = ?", name).First(&role).Error; err != nil {
		return nil, dto.NewInternalResponse(false, "Role not found: "+err.Error(), nil)
	}
	return &role, dto.NewInternalResponse(true, "Role found", nil)
}

func (r *RoleRepository) Update(role *models.Role) dto.InternalResponse {
	if err := r.db.Save(role).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to update role: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "Role updated successfully", nil)
}

func (r *RoleRepository) Delete(id uint) dto.InternalResponse {
	if err := r.db.Delete(&models.Role{}, id).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to delete role: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "Role deleted successfully", nil)
}

func (r *RoleRepository) GetWithPermissions(id uint) (*models.Role, dto.InternalResponse) {
	var role models.Role
	if err := r.db.Preload("Permissions").First(&role, id).Error; err != nil {
		return nil, dto.NewInternalResponse(false, "Role not found: "+err.Error(), nil)
	}
	return &role, dto.NewInternalResponse(true, "Role found with permissions", nil)
}
