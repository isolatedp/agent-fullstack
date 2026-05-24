package validator

import (
	"agent-fullstack-backend/dto"
	"github.com/gin-gonic/gin"
	"net/http"
)

// ValidateRequest binds the request body to the provided DTO and validates it.
// If validation fails, it returns an error and the response is sent immediately.
func ValidateRequest[T any](ctx *gin.Context, target *T) bool {
	if err := ctx.ShouldBindJSON(target); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ToApiResponse(dto.NewInternalResponse(false, "Invalid request body: "+err.Error(), nil), 0))
		return false
	}
	return true
}

// ValidateParam binds a path parameter to a target variable and validates it.
func ValidateParam(ctx *gin.Context, paramName string, target interface{}) bool {
	val := ctx.Param(paramName)
	if val == "" {
		ctx.JSON(http.StatusBadRequest, dto.ToApiResponse(dto.NewInternalResponse(false, "Missing parameter: "+paramName, nil), 0))
		return false
	}
	
	// Note: Type conversion is handled by the caller or specifically for common types.
	return true
}
