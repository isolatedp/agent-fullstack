package logics

import (
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/models"
	"agent-fullstack-backend/repositories"
	"agent-fullstack-backend/services"
	"time"
)

type AuthLogic struct {
	authService  *services.AuthService
	jwtService   *services.JWTService
	tokenService *services.TokenService
	tokenRepo    *repositories.TokenRepository
	userRepo     *repositories.UserRepository
}

func NewAuthLogic() *AuthLogic {
	return &AuthLogic{
		authService:  services.NewAuthService(),
		jwtService:   services.NewJWTService(),
		tokenService: services.NewTokenService(),
		tokenRepo:    repositories.NewTokenRepository(),
		userRepo:     repositories.NewUserRepository(),
	}
}

func (l *AuthLogic) Login(username, password, ip string) (string, dto.InternalResponse) {
	user, resp := l.authService.Authenticate(username, password)
	if !resp.Status {
		return "", resp
	}

	token, err := l.jwtService.GenerateToken(user.ID)
	if err != nil {
		return "", dto.NewInternalResponse(false, "Failed to generate token: "+err.Error(), nil)
	}

	tokenHash := l.tokenService.HashToken(token)

	userToken := &models.UserToken{
		TokenHash: tokenHash,
		UserID:    user.ID,
		LoginIP:   ip,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	resp = l.tokenRepo.Create(userToken)
	if !resp.Status {
		return "", resp
	}

	return token, dto.NewInternalResponse(true, "Login successful", nil)
}

func (l *AuthLogic) Logout(token string) dto.InternalResponse {
	tokenHash := l.tokenService.HashToken(token)
	return l.tokenRepo.DeleteByHash(tokenHash)
}

func (l *AuthLogic) RefreshToken(token string, ip string) (string, dto.InternalResponse) {
	tokenHash := l.tokenService.HashToken(token)

	userToken, resp := l.tokenRepo.GetByHash(tokenHash)
	if !resp.Status {
		return "", resp
	}

	if userToken.LoginIP != ip {
		return "", dto.NewInternalResponse(false, "Invalid request IP", nil)
	}

	// Delete old token
	l.tokenRepo.DeleteByHash(tokenHash)

	// Generate new token
	newToken, err := l.jwtService.GenerateToken(userToken.UserID)
	if err != nil {
		return "", dto.NewInternalResponse(false, "Failed to generate new token: "+err.Error(), nil)
	}

	// Save new token
	newTokenHash := l.tokenService.HashToken(newToken)

	newUserToken := &models.UserToken{
		TokenHash: newTokenHash,
		UserID:    userToken.UserID,
		LoginIP:   ip,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	resp = l.tokenRepo.Create(newUserToken)
	if !resp.Status {
		return "", dto.NewInternalResponse(false, "Failed to save new token: "+resp.Message, nil)
	}

	return newToken, dto.NewInternalResponse(true, "Token refreshed successfully", nil)
}
