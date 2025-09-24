package models

type Subdomain struct {
	ID         uint   `json:"id"`
	TargetID   uint   `json:"target_id"`
	Subdomain  string `json:"subdomain"`
	StatusCode int    `json:"status_code"`
	HasHTTPS   bool   `json:"has_https"`
	CertExpiry string `json:"cert_expiry"`
	SSLVersion string `json:"ssl_version"`
}
