package routes

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func UserRoutes(r *gin.RouterGroup, db *gorm.DB) {
	r.GET("/users", func(c *gin.Context) {
		// Get all users (admin only)
	})
	r.PUT("/users/:id", func(c *gin.Context) {
		// Update user role (admin only)
	})
	r.DELETE("/users/:id", func(c *gin.Context) {
		// Delete user (admin only)
	})
	r.PUT("/users/:id/password", func(c *gin.Context) {
		// Change user password
	})
}
