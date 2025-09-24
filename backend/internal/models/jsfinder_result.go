package models

import "time"

type JSFinderResult struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	TargetID    uint      `gorm:"not null;index" json:"target_id"`
	SubdomainID uint      `gorm:"not null;index" json:"subdomain_id"`
	RunID       uint      `gorm:"not null;index" json:"run_id"`
	JSURL       string    `gorm:"type:varchar(255);not null" json:"js_url"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relationships
	Target    Target    `gorm:"foreignKey:TargetID" json:"target,omitempty"`
	Subdomain Subdomain `gorm:"foreignKey:SubdomainID" json:"subdomain,omitempty"`
	Run       Run       `gorm:"foreignKey:RunID" json:"run,omitempty"`
}
