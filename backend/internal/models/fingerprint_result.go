package models

import "time"

type FingerprintResult struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	TargetID    uint      `gorm:"not null;index" json:"target_id"`
	SubdomainID uint      `gorm:"not null;index" json:"subdomain_id"`
	RunID       uint      `gorm:"index" json:"run_id"`
	Category    string    `gorm:"type:varchar(255)" json:"category"`
	Application string    `gorm:"type:varchar(255);not null" json:"application"`
	Version     string    `gorm:"type:varchar(255)" json:"version"`
	Title       string    `gorm:"type:varchar(255)" json:"title"`
	MatchedAt   string    `gorm:"type:varchar(255)" json:"matched_at"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relationships
	Target    Target    `gorm:"foreignKey:TargetID" json:"target,omitempty"`
	Subdomain Subdomain `gorm:"foreignKey:SubdomainID" json:"subdomain,omitempty"`
	Run       Run       `gorm:"foreignKey:RunID" json:"run,omitempty"`
}
