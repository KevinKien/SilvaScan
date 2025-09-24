package models

import "time"

type Schedule struct {
	ID             uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	TargetID       uint      `gorm:"not null;index" json:"target_id"`
	WorkflowID     uint      `gorm:"not null;index" json:"workflow_id"`
	ScheduleTime   time.Time `gorm:"not null" json:"schedule_time"`
	RepeatInterval string    `gorm:"type:varchar(50)" json:"repeat_interval"`
	Status         string    `gorm:"default:'scheduled'" json:"status"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relationships
	Target   Target   `json:"target" gorm:"foreignKey:TargetID"`
	Workflow Workflow `json:"workflow" gorm:"foreignKey:WorkflowID"`
}
