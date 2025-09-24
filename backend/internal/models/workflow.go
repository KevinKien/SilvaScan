package models

type Workflow struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string `gorm:"type:varchar(255);not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	YAMLContent string `gorm:"type:text" json:"yaml_content"`
	FilePath    string `gorm:"type:varchar(255)" json:"file_path"`
	CreatedAt   string `gorm:"type:varchar(50)" json:"created_at"`
	UpdatedAt   string `gorm:"type:varchar(50)" json:"updated_at"`
}

type WorkflowSummary struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	YAMLContent string `json:"yaml_content"`
	UpdatedAt   string `json:"updated_time"`
}
