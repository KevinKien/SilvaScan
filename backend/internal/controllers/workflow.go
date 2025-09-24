package controllers

import (
	"asmbackend/internal/models"
	"asmbackend/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type WorkflowController struct {
	service *services.WorkflowService
}

func NewWorkflowController(service *services.WorkflowService) *WorkflowController {
	return &WorkflowController{service: service}
}

func (c *WorkflowController) StartWorkflow(ctx *gin.Context) {
	var input struct {
		WorkflowID string              `json:"workflow_id" binding:"required"`
		Steps      []map[string]string `json:"steps" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	go c.service.StartWorkflow(input.WorkflowID, input.Steps)
	ctx.JSON(http.StatusOK, gin.H{"message": "Workflow started successfully"})
}

func (c *WorkflowController) Ping(ctx *gin.Context) {
	var input struct {
		TargetID     uint   `json:"target_id" binding:"required"` // Changed to uint
		RunID        uint   `json:"run_id" binding:"required"`    // Changed to uint
		ActivityName string `json:"activity_name" binding:"required"`
		Status       string `json:"status" binding:"required"` // "completed" or "failed"
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := c.service.ProcessStepResponse(input.TargetID, input.RunID, input.ActivityName, input.Status)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Step processed successfully"})
}

// CreateWorkflowHandler xử lý thêm workflow mới
func (c *WorkflowController) CreateWorkflowHandler(ctx *gin.Context) {
	var input models.Workflow
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	if err := c.service.CreateWorkflow(&input); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workflow"})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"message": "Workflow created successfully"})
}

// UpdateWorkflowHandler xử lý sửa workflow
func (c *WorkflowController) UpdateWorkflowHandler(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id64, err := strconv.ParseUint(idParam, 10, 32) // Changed to ParseUint
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workflow ID"})
		return
	}
	id := uint(id64) // Convert to uint

	var input struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		YAMLContent string `json:"yaml_content" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	updatedWorkflow := &models.Workflow{
		Name:        input.Name,
		Description: input.Description,
		YAMLContent: input.YAMLContent,
	}

	err = c.service.UpdateWorkflow(id, updatedWorkflow)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Workflow updated successfully"})
}

// DeleteWorkflowHandler xử lý xóa workflow
func (c *WorkflowController) DeleteWorkflowHandler(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id64, err := strconv.ParseUint(idParam, 10, 32) // Changed to ParseUint
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workflow ID"})
		return
	}
	id := uint(id64) // Convert to uint

	if err := c.service.DeleteWorkflow(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete workflow"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Workflow deleted successfully"})
}

// GetWorkflowHandler xử lý lấy thông tin chi tiết của workflow
func (c *WorkflowController) GetWorkflowHandler(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id64, err := strconv.ParseUint(idParam, 10, 32) // Changed to ParseUint
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workflow ID"})
		return
	}
	id := uint(id64) // Convert to uint

	workflow, err := c.service.GetWorkflowByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Workflow not found"})
		return
	}

	ctx.JSON(http.StatusOK, workflow)
}

func (c *WorkflowController) ListWorkflowsHandler(ctx *gin.Context) {
	workflows, err := c.service.ListWorkflows()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, workflows)
}
