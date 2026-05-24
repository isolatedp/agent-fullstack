package middleware

import (
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/repositories"
	"agent-fullstack-backend/services"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

func AuthMiddleware() gin.HandlerFunc {
	jwtService := services.NewJWTService()
	tokenService := services.NewTokenService()
	tokenRepo := repositories.NewTokenRepository()

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, dto.ToApiResponse(dto.NewInternalResponse(false, "Authorization header missing", nil), -5))
			c.Abort()
			return
		}
		tokenString := authHeader[7:]

		claims, err := jwtService.ParseToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, dto.ToApiResponse(dto.NewInternalResponse(false, "Invalid or expired token", nil), -5))
			c.Abort()
			return
		}

		tokenHash := tokenService.HashToken(tokenString)
		_, resp := tokenRepo.GetByHash(tokenHash)
		if !resp.Status {
			c.JSON(http.StatusUnauthorized, dto.ToApiResponse(dto.NewInternalResponse(false, "Token has been revoked", nil), -5))
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Next()
	}
}
