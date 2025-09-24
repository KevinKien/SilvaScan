package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// JSONMap custom type for JSON fields
type JSONMap map[string]interface{}

// Scan implements the Scanner interface for database/sql
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONMap)
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, j)
	case string:
		return json.Unmarshal([]byte(v), j)
	default:
		return errors.New("cannot scan into JSONMap")
	}
}

// Value implements the driver Valuer interface
func (j JSONMap) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return json.Marshal(j)
}

type NucleiResult struct {
	ID                uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	TargetID          uint      `gorm:"not null;index:idx_target_run" json:"target_id"`
	SubdomainID       uint      `gorm:"not null;index:idx_subdomain_run" json:"subdomain_id"`
	RunID             uint      `gorm:"not null;index:idx_target_run,idx_subdomain_run" json:"run_id"`
	TemplateID        string    `gorm:"type:varchar(255);not null;index:idx_template_id" json:"template_id"`
	TemplateURL       string    `gorm:"type:varchar(500)" json:"template_url"`
	VulnerabilityName string    `gorm:"type:varchar(500);not null" json:"vulnerability_name"`
	Description       string    `gorm:"type:text" json:"description"`
	Severity          string    `gorm:"type:enum('critical','high','medium','low','info');not null;index:idx_severity" json:"severity"`
	Tags              string    `gorm:"type:text" json:"tags"`
	Authors           string    `gorm:"type:varchar(500)" json:"authors"`
	Host              string    `gorm:"type:varchar(255);not null" json:"host"`
	MatchedAt         string    `gorm:"type:varchar(500)" json:"matched_at"`
	ExtractedResults  JSONMap   `gorm:"type:json" json:"extracted_results"`
	RequestData       string    `gorm:"type:text" json:"request_data"`
	ResponseData      string    `gorm:"type:text" json:"response_data"`
	IPAddress         string    `gorm:"type:varchar(45)" json:"ip_address"`
	CVEIDs            string    `gorm:"type:varchar(500)" json:"cve_ids"`
	CWEIDs            string    `gorm:"type:varchar(500)" json:"cwe_ids"`
	CVSSScore         *float64  `gorm:"type:decimal(3,1)" json:"cvss_score"`
	CurlCommand       string    `gorm:"type:text" json:"curl_command"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relationships
	Target    Target    `gorm:"foreignKey:TargetID" json:"target,omitempty"`
	Subdomain Subdomain `gorm:"foreignKey:SubdomainID" json:"subdomain,omitempty"`
	Run       Run       `gorm:"foreignKey:RunID" json:"run,omitempty"`
}
