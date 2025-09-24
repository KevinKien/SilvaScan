package routes

import (
	"asmbackend/config"
	"asmbackend/internal/controllers"
	"asmbackend/internal/middlewares"
	"asmbackend/internal/repositories"
	"asmbackend/internal/services"

	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

func WorkflowRoutes(rg *gin.RouterGroup, db *gorm.DB, appConfig *config.Config) {

	repo := repositories.NewWorkflowRepository(db)
	runRepo := repositories.NewRunRepository(db)
	// Pass redisClient and appConfig correctly
	service := services.NewWorkflowService(repo, runRepo, appConfig)
	controller := controllers.NewWorkflowController(service)

	workflow := rg.Group("/workflows")
	workflow.Use(middlewares.AuthMiddleware())
	{
		workflow.POST("/start", controller.StartWorkflow)
		//workflow.POST("/ping", middlewares.APIKeyAuthMiddleware(appConfig.APIKey.APIKey), controller.Ping) // Use API key auth
		workflow.POST("/", controller.CreateWorkflowHandler)
		workflow.PUT("/:id", controller.UpdateWorkflowHandler)
		workflow.DELETE("/:id", controller.DeleteWorkflowHandler)
		workflow.GET("/:id", controller.GetWorkflowHandler)
		workflow.GET("/", controller.ListWorkflowsHandler)
	}

	rg.POST("/workflows/ping", middlewares.APIKeyAuthMiddleware(appConfig.APIKey.APIKey), controller.Ping)
}
