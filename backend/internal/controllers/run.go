package controllers

import (
	"net/http"
	"strconv"

	"asmbackend/internal/services"

	"github.com/gin-gonic/gin"
)

type RunController struct {
	runService services.RunService
}

func NewRunController(runService services.RunService) *RunController {
	return &RunController{runService: runService}
}

func (c *RunController) RunScan(ctx *gin.Context) {
	var input struct {
		TargetID   string `json:"target_id" binding:"required"`
		WorkflowID string `json:"workflow_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert TargetID and WorkflowID to uint
	targetID64, err := strconv.ParseUint(input.TargetID, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid target_id, must be a positive integer"})
		return
	}
	targetID := uint(targetID64)

	workflowID64, err := strconv.ParseUint(input.WorkflowID, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid workflow_id, must be a positive integer"})
		return
	}
	workflowID := uint(workflowID64)

	run, err := c.runService.StartRun(targetID, workflowID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Run started successfully", "run_id": run.ID})
}

func (c *RunController) GetRunsByTarget(ctx *gin.Context) {
	targetID64, err := strconv.ParseUint(ctx.Param("target_id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid target ID"})
		return
	}
	targetID := uint(targetID64)

	runs, err := c.runService.GetRunsByTarget(targetID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, runs)
}

func (c *RunController) GetRunDetails(ctx *gin.Context) {
	runID64, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid run ID"})
		return
	}
	runID := uint(runID64)

	run, err := c.runService.GetRunDetails(runID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, run)
}

func (c *RunController) UpdateRunStatus(ctx *gin.Context) {
	runID64, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid run ID"})
		return
	}
	runID := uint(runID64)

	var input struct {
		Status string `json:"status" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = c.runService.UpdateRunStatus(runID, input.Status)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "run status updated"})
}

func (c *RunController) GetAllRuns(ctx *gin.Context) {
	// Parse query parameters for pagination
	limitStr := ctx.DefaultQuery("limit", "0")
	offsetStr := ctx.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit parameter, must be a non-negative integer"})
		return
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset parameter, must be a non-negative integer"})
		return
	}

	// If no pagination parameters provided, use original method
	if limit == 0 && offset == 0 {
		runs, err := c.runService.GetAllRuns()
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Ensure we return empty array instead of null
		if runs == nil {
			runs = []map[string]interface{}{}
		}

		ctx.JSON(http.StatusOK, gin.H{
			"data":  runs,
			"total": len(runs),
		})
		return
	}

	// Use pagination method
	result, err := c.runService.GetAllRunsWithPagination(limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Ensure pagination result has proper structure
	if result == nil {
		result = map[string]interface{}{
			"data": []map[string]interface{}{},
			"pagination": map[string]interface{}{
				"total_count":  0,
				"total_pages":  0,
				"current_page": 1,
				"limit":        limit,
				"offset":       offset,
			},
		}
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *RunController) DeleteRun(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid run ID"})
		return
	}
	id := uint(id64)

	err = c.runService.DeleteRun(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Run deleted successfully"})
}

func (c *RunController) GetScanPortResults(ctx *gin.Context) {
	runID64, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid run ID"})
		return
	}
	runID := uint(runID64)

	subdomain := ctx.Param("subdomain")

	results, err := c.runService.GetScanPortResults(runID, subdomain)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, results)
}

func (c *RunController) GetScanDirsearchResults(ctx *gin.Context) {
	runID64, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid run ID"})
		return
	}
	runID := uint(runID64)

	subdomain := ctx.Param("subdomain")

	results, err := c.runService.GetScanDirsearchResults(runID, subdomain)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, results)
}

func (c *RunController) GetScanFingerprintResults(ctx *gin.Context) {
	runID64, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid run ID"})
		return
	}
	runID := uint(runID64)

	subdomain := ctx.Param("subdomain")

	results, err := c.runService.GetScanFingerprintResults(runID, subdomain)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, results)
}

func (c *RunController) GetRunTemplate(ctx *gin.Context) {
	runID64, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid run ID"})
		return
	}
	runID := uint(runID64)

	activityNames, err := c.runService.GetRunTemplate(runID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"activity_names": activityNames})
}

func (c *RunController) GetScanNucleiResults(ctx *gin.Context) {
	runID64, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid run ID"})
		return
	}
	runID := uint(runID64)

	subdomain := ctx.Param("subdomain")

	results, err := c.runService.GetScanNucleiResults(runID, subdomain)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, results)
}
