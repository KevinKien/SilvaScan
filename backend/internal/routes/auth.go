package routes

import (
	"asmbackend/internal/controllers"
	"asmbackend/internal/middlewares"
	"asmbackend/internal/repositories"
	"asmbackend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AuthRoutes(router *gin.RouterGroup, db *gorm.DB) {
	// Khởi tạo Repository, Service và Controller
	userRepo := repositories.NewUserRepository(db)
	authService := services.NewAuthService(userRepo)
	authController := controllers.NewAuthController(authService)

	auth := router.Group("/auth")
	{
		auth.POST("/register", authController.Register)
		auth.POST("/login", authController.Login)
		auth.GET("/refresh-token", authController.RefreshToken)
		auth.PUT("/change-password", middlewares.AuthMiddleware(), authController.ChangePassword)
	}
}
