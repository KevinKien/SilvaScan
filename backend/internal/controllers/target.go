// backend/internal/controllers/target.go
package controllers

import (
	"net/http"
	"strconv"

	"asmbackend/internal/services"

	"github.com/gin-gonic/gin"
)

type TargetController struct {
	Service *services.TargetService
}

func NewTargetController(service *services.TargetService) *TargetController {
	return &TargetController{Service: service}
}

func (c *TargetController) AddTarget(ctx *gin.Context) {
	var req struct {
		TargetValue string `json:"target_value" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	target, err := c.Service.AddTarget(req.TargetValue)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, target)
}

func (c *TargetController) UpdateTarget(ctx *gin.Context) {
	var req struct {
		TargetValue string `json:"target_value" binding:"required"`
	}

	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 32) // Changed to ParseUint
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	id := uint(id64) // Convert to uint

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	target, err := c.Service.UpdateTarget(id, req.TargetValue)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, target)
}

func (c *TargetController) GetAllTargets(ctx *gin.Context) {
	targets, err := c.Service.GetAllTargets()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch targets"})
		return
	}

	ctx.JSON(http.StatusOK, targets)
}

func (c *TargetController) DeleteTarget(ctx *gin.Context) {
	id64, err := strconv.ParseUint(ctx.Param("id"), 10, 32) // Changed to ParseUint
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target ID"})
		return
	}
	id := uint(id64) // Convert to uint

	err = c.Service.DeleteTarget(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Target deleted successfully"})
}
