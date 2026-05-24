package middleware

import (
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/repositories"
	"github.com/gin-gonic/gin"
	"net/http"
)

func RoleMiddleware(requiredRole string) gin.HandlerFunc {
	userRepo := repositories.NewUserRepository()

	return func(c *gin.Context) {
		userIDVal, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, dto.ToApiResponse(dto.NewInternalResponse(false, "Unauthorized", nil), -5))
			c.Abort()
			return
		}

		userID, ok := userIDVal.(uint)
		if !ok {
			c.JSON(http.StatusUnauthorized, dto.ToApiResponse(dto.NewInternalResponse(false, "Unauthorized", nil), -5))
			c.Abort()
			return
		}

		user, resp := userRepo.GetWithRoles(userID)
		if !resp.Status {
			c.JSON(http.StatusUnauthorized, dto.ToApiResponse(dto.NewInternalResponse(false, "Unauthorized", nil), -5))
			c.Abort()
			return
		}

		for _, role := range user.Roles {
			if role.RoleName == requiredRole {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, dto.ToApiResponse(dto.NewInternalResponse(false, "Insufficient permissions", nil), -5))
		c.Abort()
	}
}
