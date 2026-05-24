package router

import (
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/router/v1"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Global Middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// API v1 Group
	v1Group := r.Group("/api/v1")
	{
		v1.RegisterRoutes(v1Group)
	}

	return r
}

func HealthCheck(c *gin.Context) {
	c.JSON(200, dto.ToApiResponse(dto.NewInternalResponse(true, "OK", nil), 1))
}
