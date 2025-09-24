// backend/internal/models/user.go
package models

import "time"

// User định nghĩa bảng user trong database
type User struct {
	ID        int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"unique;not null" json:"username"`
	Password  string    `gorm:"not null" json:"-"`    // Ẩn password khi serialize JSON
	Role      string    `gorm:"not null" json:"role"` // Admin, Member, Auditor
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
