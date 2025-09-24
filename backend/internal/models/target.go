package models

type Target struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	TargetType  string `gorm:"type:enum('domain', 'ip');not null" json:"target_type"`
	TargetValue string `gorm:"type:varchar(255);not null" json:"target_value"`
}
