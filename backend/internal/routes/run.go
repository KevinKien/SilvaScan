package routes

import (
	"asmbackend/internal/controllers"
	"asmbackend/internal/middlewares"
	"asmbackend/internal/services"

	"github.com/gin-gonic/gin"
)

func RunRoutes(router *gin.RouterGroup, runService services.RunService) {
	runController := controllers.NewRunController(runService)

	runs := router.Group("/runs")
	runs.Use(middlewares.AuthMiddleware())
	{
		runs.POST("/", runController.RunScan)                         // Start a new run
		runs.GET("/target/:target_id", runController.GetRunsByTarget) // Get runs by target
		runs.GET("/:id", runController.GetRunDetails)                 // Get details of a specific run
		runs.PUT("/:id/status", runController.UpdateRunStatus)        // Update the status of a run
		runs.GET("/", runController.GetAllRuns)                       // Get all runs
		runs.DELETE("/:id", runController.DeleteRun)                  // Delete a specific run by ID

		// New routes for querying scan results
		runs.GET("/:id/subdomain/:subdomain/scan_port", runController.GetScanPortResults)
		runs.GET("/:id/subdomain/:subdomain/scan_dirsearch", runController.GetScanDirsearchResults)
		runs.GET("/:id/subdomain/:subdomain/scan_fingerprint", runController.GetScanFingerprintResults)
		runs.GET("/:id/subdomain/:subdomain/scan_nuclei", runController.GetScanNucleiResults)

		// New route for getting the template (activity names)
		runs.GET("/:id/template", runController.GetRunTemplate)
	}
}
