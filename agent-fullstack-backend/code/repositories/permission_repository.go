package repositories

import (
	"agent-fullstack-backend/core/config"
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/models"
	"gorm.io/gorm"
)

type PermissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository() *PermissionRepository {
	return &PermissionRepository{db: config.DB}
}

func (r *PermissionRepository) Create(perm *models.Permission) dto.InternalResponse {
	if err := r.db.Create(perm).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to create permission: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "Permission created successfully", nil)
}

func (r *PermissionRepository) GetByID(id uint) (*models.Permission, dto.InternalResponse) {
	var perm models.Permission
	if err := r.db.First(&perm, id).Error; err != nil {
		return nil, dto.NewInternalResponse(false, "Permission not found: "+err.Error(), nil)
	}
	return &perm, dto.NewInternalResponse(true, "Permission found", nil)
}

func (r *PermissionRepository) GetByName(name string) (*models.Permission, dto.InternalResponse) {
	var perm models.Permission
	if err := r.db.Where("feature_name = ?", name).First(&perm).Error; err != nil {
		return nil, dto.NewInternalResponse(false, "Permission not found: "+err.Error(), nil)
	}
	return &perm, dto.NewInternalResponse(true, "Permission found", nil)
}

func (r *PermissionRepository) Update(perm *models.Permission) dto.InternalResponse {
	if err := r.db.Save(perm).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to update permission: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "Permission updated successfully", nil)
}

func (r *PermissionRepository) Delete(id uint) dto.InternalResponse {
	if err := r.db.Delete(&models.Permission{}, id).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to delete permission: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "Permission deleted successfully", nil)
}
