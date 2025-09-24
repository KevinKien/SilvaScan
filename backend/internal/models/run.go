package models

import "time"

type Run struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	TargetID    uint       `gorm:"not null;index" json:"target_id"`
	WorkflowID  uint       `gorm:"not null;index" json:"workflow_id"`
	Status      string     `gorm:"default:'pending'" json:"status"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
	CompletedAt *time.Time `gorm:"default:null" json:"completed_at"`

	// Relationships
	Target   Target   `json:"target" gorm:"foreignKey:TargetID"`
	Workflow Workflow `json:"workflow" gorm:"foreignKey:WorkflowID"`
}
