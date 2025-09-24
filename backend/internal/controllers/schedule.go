package controllers

import (
	"asmbackend/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ScheduleController struct {
	service *services.ScheduleService
}

func NewScheduleController(service *services.ScheduleService) *ScheduleController {
	return &ScheduleController{service: service}
}

func (c *ScheduleController) CreateSchedule(ctx *gin.Context) {
	var input struct {
		TargetID       string `json:"target_id" binding:"required"`   // Accept as string first
		WorkflowID     string `json:"workflow_id" binding:"required"` // Accept as string first
		ScheduleTime   string `json:"schedule_time" binding:"required"`
		RepeatInterval string `json:"repeat_interval"`
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert to uint
	targetID64, err := strconv.ParseUint(input.TargetID, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target_id"})
		return
	}
	targetID := uint(targetID64)

	workflowID64, err := strconv.ParseUint(input.WorkflowID, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workflow_id"})
		return
	}
	workflowID := uint(workflowID64)

	err = c.service.CreateSchedule(targetID, workflowID, input.ScheduleTime, input.RepeatInterval)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Schedule created successfully"})
}

func (c *ScheduleController) UpdateSchedule(ctx *gin.Context) {
	scheduleID64, err := strconv.ParseUint(ctx.Param("id"), 10, 32) // Changed to ParseUint
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid schedule ID"})
		return
	}
	scheduleID := uint(scheduleID64) // Convert to uint

	var input struct {
		ScheduleTime   string `json:"schedule_time" binding:"required"`
		RepeatInterval string `json:"repeat_interval"`
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = c.service.UpdateSchedule(scheduleID, input.ScheduleTime, input.RepeatInterval)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Schedule updated successfully"})
}

func (c *ScheduleController) DeleteSchedule(ctx *gin.Context) {
	scheduleID64, err := strconv.ParseUint(ctx.Param("id"), 10, 32) // Changed to ParseUint
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid schedule ID"})
		return
	}
	scheduleID := uint(scheduleID64) // Convert to uint

	err = c.service.DeleteSchedule(scheduleID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Schedule deleted successfully"})
}
