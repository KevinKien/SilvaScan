package routes

import (
	"asmbackend/internal/controllers"
	"asmbackend/internal/middlewares"
	"asmbackend/internal/repositories"
	"asmbackend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TargetRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	repo := repositories.NewTargetRepository(db)
	service := services.NewTargetService(repo)
	controller := controllers.NewTargetController(service)

	target := rg.Group("/targets")
	target.Use(middlewares.AuthMiddleware())
	{
		target.POST("/", controller.AddTarget)
		target.PUT("/:id", controller.UpdateTarget)
		target.GET("/", controller.GetAllTargets)
		target.DELETE("/:id", controller.DeleteTarget)
	}
}
