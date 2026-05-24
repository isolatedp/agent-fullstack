package repositories

import (
	"agent-fullstack-backend/core/config"
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/models"
	"gorm.io/gorm"
)

type TokenRepository struct {
	db *gorm.DB
}

func NewTokenRepository() *TokenRepository {
	return &TokenRepository{db: config.DB}
}

func (r *TokenRepository) Create(token *models.UserToken) dto.InternalResponse {
	if err := r.db.Create(token).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to create token: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "Token created successfully", nil)
}

func (r *TokenRepository) GetByHash(hash string) (*models.UserToken, dto.InternalResponse) {
	var token models.UserToken
	if err := r.db.Where("token_hash = ?", hash).First(&token).Error; err != nil {
		return nil, dto.NewInternalResponse(false, "Token not found: "+err.Error(), nil)
	}
	return &token, dto.NewInternalResponse(true, "Token found", nil)
}

func (r *TokenRepository) DeleteByUserID(userID uint) dto.InternalResponse {
	if err := r.db.Where("user_id = ?", userID).Delete(&models.UserToken{}).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to delete user tokens: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "User tokens deleted successfully", nil)
}

func (r *TokenRepository) DeleteByHash(hash string) dto.InternalResponse {
	if err := r.db.Delete(&models.UserToken{}, "token_hash = ?", hash).Error; err != nil {
		return dto.NewInternalResponse(false, "Failed to delete token: "+err.Error(), nil)
	}
	return dto.NewInternalResponse(true, "Token deleted successfully", nil)
}
