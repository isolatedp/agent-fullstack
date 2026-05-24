package v1

import (
	"agent-fullstack-backend/controllers"
	"agent-fullstack-backend/core/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	authController := controllers.NewAuthController()
	userController := controllers.NewUserController()

	// Public Routes
	rg.GET("/health", func(c *gin.Context) {
		// We can use the HealthCheck from router.go or just define it here.
		c.JSON(200, gin.H{"status": 1, "message": "OK"})
	})

	auth := rg.Group("/auth")
	{
		auth.POST("/login", authController.Login)
		auth.POST("/logout", authController.Logout)
		auth.POST("/refresh", authController.Refresh)
	}

	// Protected Routes
	protected := rg.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		users := protected.Group("/users")
		{
			users.POST("/", middleware.RoleMiddleware("user_create"), userController.Create)
			users.GET("/:id", middleware.RoleMiddleware("user_read"), userController.Get)
			users.PUT("/:id", middleware.RoleMiddleware("user_update"), userController.Update)
			users.DELETE("/:id", middleware.RoleMiddleware("user_delete"), userController.Delete)
			users.POST("/:id/role", middleware.RoleMiddleware("user_assign_role"), userController.AssignRole)
		}
		
		// Agent management routes would go here
	}
}
