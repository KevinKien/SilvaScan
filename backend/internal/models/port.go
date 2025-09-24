package models

import "time"

type Port struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	TargetID    uint      `gorm:"not null;index" json:"target_id"`
	SubdomainID uint      `gorm:"not null;index" json:"subdomain_id"`
	RunID       uint      `gorm:"not null;index" json:"run_id"`
	Port        int       `gorm:"not null" json:"port"`
	ServiceName string    `gorm:"type:varchar(255)" json:"service_name"`
	Version     string    `gorm:"type:varchar(255)" json:"version"`
	Status      string    `gorm:"type:enum('open','closed','filtered');not null" json:"status"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relationships
	Target    Target    `gorm:"foreignKey:TargetID" json:"target,omitempty"`
	Subdomain Subdomain `gorm:"foreignKey:SubdomainID" json:"subdomain,omitempty"`
	Run       Run       `gorm:"foreignKey:RunID" json:"run,omitempty"`
}
