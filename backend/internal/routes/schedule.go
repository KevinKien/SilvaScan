package routes

import (
	"asmbackend/internal/controllers"
	"asmbackend/internal/middlewares"
	"asmbackend/internal/repositories"
	"asmbackend/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ScheduleRoutes(rg *gin.RouterGroup, db *gorm.DB) {
	repo := repositories.NewScheduleRepo(db)
	service := services.NewScheduleService(repo)
	controller := controllers.NewScheduleController(service)

	schedule := rg.Group("/schedule")
	schedule.Use(middlewares.AuthMiddleware())
	{
		schedule.POST("/", controller.CreateSchedule)
		schedule.PUT("/:id", controller.UpdateSchedule)    // Update schedule
		schedule.DELETE("/:id", controller.DeleteSchedule) // Delete schedule
	}
}
