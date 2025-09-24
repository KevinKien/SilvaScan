package main

import (
	"bytes"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql" // Import MySQL driver
	"gopkg.in/yaml.v2"
)

type Config struct {
	DBUser      string `yaml:"db_user"`
	DBPassword  string `yaml:"db_password"`
	DBName      string `yaml:"db_name"`
	DBHost      string `yaml:"db_host"`
	DBPort      int    `yaml:"db_port"`
	CallbackURL string `yaml:"callback_url"`
	MaxThreads  int    `yaml:"max_threads"`
	ServerPort  string `yaml:"server_port"`
	APIKey      string `yaml:"api_key"`
}

type Target struct {
	ID          int
	TargetType  string
	TargetValue string
}

type SubdomainRecord struct {
	ID         int
	TargetID   int
	Subdomain  string
	StatusCode int
	HasHTTPS   bool
	CertExpiry sql.NullTime
	SSLVersion sql.NullString
	CreatedAt  time.Time
}

var (
	db     *sql.DB
	config Config
)

func loadConfig() error {
	file, err := os.Open("config.yaml")
	if err != nil {
		return fmt.Errorf("failed to open config file: %v", err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		return fmt.Errorf("failed to parse config file: %v", err)
	}

	// Validate API key
	if config.APIKey == "" {
		return fmt.Errorf("api_key is required in config")
	}

	return nil
}

func init() {
	if err := loadConfig(); err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", config.DBUser, config.DBPassword, config.DBHost, config.DBPort, config.DBName)
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
}

func fetchTarget(targetID int) (*Target, error) {
	query := "SELECT id, target_type, target_value FROM targets WHERE id = ?"
	row := db.QueryRow(query, targetID)

	target := &Target{}
	if err := row.Scan(&target.ID, &target.TargetType, &target.TargetValue); err != nil {
		return nil, err
	}
	return target, nil
}

// Check if subdomain already exists for a target
func subdomainExists(targetID int, subdomain string) (bool, *SubdomainRecord, error) {
	query := `SELECT id, target_id, subdomain, status_code, has_https, cert_expiry, ssl_version, created_at 
			FROM subdomains WHERE target_id = ? AND subdomain = ?`
	row := db.QueryRow(query, targetID, subdomain)

	record := &SubdomainRecord{}
	err := row.Scan(&record.ID, &record.TargetID, &record.Subdomain, &record.StatusCode,
		&record.HasHTTPS, &record.CertExpiry, &record.SSLVersion, &record.CreatedAt)

	if err == sql.ErrNoRows {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}
	return true, record, nil
}

// Check if we should update the existing record (e.g., if it's been a while since last update)
func shouldUpdateRecord(record *SubdomainRecord) bool {
	// Update if record is older than 24 hours
	return time.Since(record.CreatedAt) > 24*time.Hour
}

func fetchSubdomainsFromCrtsh(domain string) ([]string, error) {
	url := fmt.Sprintf("https://crt.sh/?q=%s&output=json", domain)

	// Create a client with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to make request to crt.sh: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Log the error but don't fail completely - we can still use findomain
		log.Printf("crt.sh returned status %d, skipping crt.sh results", resp.StatusCode)
		return []string{}, nil
	}

	contentType := resp.Header.Get("Content-Type")
	if !containsString(contentType, "application/json") {
		// Log the error but don't fail completely
		log.Printf("crt.sh returned unexpected content type: %s, skipping crt.sh results", contentType)
		return []string{}, nil
	}

	var results []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		log.Printf("Failed to decode JSON from crt.sh: %v, skipping crt.sh results", err)
		return []string{}, nil
	}

	subdomains := make(map[string]struct{})
	for _, result := range results {
		if name, ok := result["name_value"].(string); ok {
			subdomains[name] = struct{}{}
		}
	}

	subdomainList := make([]string, 0, len(subdomains))
	for subdomain := range subdomains {
		subdomainList = append(subdomainList, subdomain)
	}
	return subdomainList, nil
}

func containsString(str, substr string) bool {
	return len(str) >= len(substr) && (str == substr ||
		(len(str) > len(substr) && (str[:len(substr)] == substr || str[len(str)-len(substr):] == substr ||
			(len(str) > len(substr)*2 && str[len(str)/2-len(substr)/2:len(str)/2+len(substr)/2+len(substr)%2] == substr))))
}

func fetchSubdomainsFromFindomain(domain string) ([]string, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("tool/findomain.exe", "-t", domain)
	} else {
		cmd = exec.Command("tool/findomain-linux", "-t", domain)
	}

	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	subdomains := []string{}
	for _, line := range bytes.Split(out.Bytes(), []byte("\n")) {
		if len(line) > 0 {
			subdomains = append(subdomains, string(line))
		}
	}
	return subdomains, nil
}

func checkStatusAndCert(subdomain string) (int, bool, time.Time, string, error) {
	// Try HTTPS first
	url := fmt.Sprintf("https://%s", subdomain)
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	resp, err := client.Get(url)
	if err == nil {
		defer resp.Body.Close()
		hasHTTPS := resp.TLS != nil
		certExpiry := time.Time{}
		sslVersion := ""
		if hasHTTPS && len(resp.TLS.PeerCertificates) > 0 {
			certExpiry = resp.TLS.PeerCertificates[0].NotAfter
			sslVersion = tlsVersion(resp.TLS.Version)
		}
		return resp.StatusCode, hasHTTPS, certExpiry, sslVersion, nil
	}

	// If HTTPS fails, try HTTP
	url = fmt.Sprintf("http://%s", subdomain)
	resp, err = client.Get(url)
	if err != nil {
		return 0, false, time.Time{}, "", err
	}
	defer resp.Body.Close()

	return resp.StatusCode, false, time.Time{}, "", nil
}

func tlsVersion(version uint16) string {
	switch version {
	case tls.VersionTLS13:
		return "TLS 1.3"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS10:
		return "TLS 1.0"
	default:
		return "Unknown"
	}
}

// Fixed saveSubdomain function to match the actual database schema
func saveSubdomain(targetID int, subdomain string, statusCode int, hasHTTPS bool, certExpiry time.Time, sslVersion string) error {
	// Check if subdomain already exists
	exists, existingRecord, err := subdomainExists(targetID, subdomain)
	if err != nil {
		return fmt.Errorf("failed to check if subdomain exists: %v", err)
	}

	var formattedCertExpiry interface{}
	if !certExpiry.IsZero() {
		formattedCertExpiry = certExpiry.Format("2006-01-02 15:04:05")
	} else {
		formattedCertExpiry = nil
	}

	if exists {
		// Check if we should update the existing record
		if shouldUpdateRecord(existingRecord) {
			log.Printf("Updating existing subdomain: %s", subdomain)
			query := `UPDATE subdomains SET status_code=?, has_https=?, cert_expiry=?, ssl_version=? 
					WHERE target_id=? AND subdomain=?`
			_, err = db.Exec(query, statusCode, hasHTTPS, formattedCertExpiry, sslVersion, targetID, subdomain)
			if err != nil {
				return fmt.Errorf("failed to update existing subdomain: %v", err)
			}
		} else {
			log.Printf("Subdomain %s already exists and is recent, skipping update", subdomain)
		}
	} else {
		// Insert new subdomain
		log.Printf("Inserting new subdomain: %s", subdomain)
		query := `INSERT INTO subdomains (target_id, subdomain, status_code, has_https, cert_expiry, ssl_version, created_at) 
				VALUES (?, ?, ?, ?, ?, ?, ?)`
		now := time.Now()
		_, err = db.Exec(query, targetID, subdomain, statusCode, hasHTTPS, formattedCertExpiry, sslVersion, now)
		if err != nil {
			return fmt.Errorf("failed to insert new subdomain: %v", err)
		}
	}

	return nil
}

func scanSubdomains(targetID, runID int) {
	target, err := fetchTarget(targetID)
	if err != nil {
		log.Printf("Failed to fetch target: %v", err)
		return
	}

	subdomains := map[string]struct{}{}

	// Try to get subdomains from crt.sh (with error handling)
	crtshSubdomains, err := fetchSubdomainsFromCrtsh(target.TargetValue)
	if err != nil {
		log.Printf("Failed to fetch subdomains from crt.sh: %v", err)
	} else {
		for _, sub := range crtshSubdomains {
			subdomains[sub] = struct{}{}
		}
		log.Printf("Found %d subdomains from crt.sh", len(crtshSubdomains))
	}

	// Try to get subdomains from findomain
	findomainSubdomains, err := fetchSubdomainsFromFindomain(target.TargetValue)
	if err != nil {
		log.Printf("Failed to fetch subdomains from findomain: %v", err)
	} else {
		for _, sub := range findomainSubdomains {
			subdomains[sub] = struct{}{}
		}
		log.Printf("Found %d subdomains from findomain", len(findomainSubdomains))
	}

	// If no subdomains found, at least scan the main domain
	if len(subdomains) == 0 {
		subdomains[target.TargetValue] = struct{}{}
		log.Printf("No subdomains found, scanning main domain: %s", target.TargetValue)
	}

	log.Printf("Total unique subdomains to scan: %d", len(subdomains))

	var wg sync.WaitGroup
	sem := make(chan struct{}, config.MaxThreads) // Use configured max threads

	for subdomain := range subdomains {
		wg.Add(1)
		sem <- struct{}{}
		go func(subdomain string) {
			defer wg.Done()
			defer func() { <-sem }()

			statusCode, hasHTTPS, certExpiry, sslVersion, err := checkStatusAndCert(subdomain)
			if err != nil {
				log.Printf("Failed to check subdomain %s: %v", subdomain, err)
				return
			}

			if statusCode != 0 {
				if err := saveSubdomain(targetID, subdomain, statusCode, hasHTTPS, certExpiry, sslVersion); err != nil {
					log.Printf("Failed to save subdomain %s: %v", subdomain, err)
				} else {
					log.Printf("Successfully saved subdomain %s (status: %d)", subdomain, statusCode)
				}
			}
		}(subdomain)
	}

	wg.Wait()

	// Send callback notification
	payload := map[string]interface{}{
		"target_id":     targetID,
		"run_id":        runID,
		"activity_name": "scan_subdomain",
		"status":        "completed",
	}
	jsonPayload, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", config.CallbackURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		log.Printf("Failed to create request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", config.APIKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Failed to call callback API: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("Callback notification sent successfully, status: %s", resp.Status)
	} else {
		log.Printf("Callback notification failed, status: %s", resp.Status)
		// Read response body for debugging
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Callback response body: %s", string(body))
	}
}

func main() {
	r := gin.Default()

	r.POST("/api/v1/run", func(c *gin.Context) {
		var payload struct {
			TargetID int `json:"target_id"`
			RunID    int `json:"run_id"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
			return
		}

		target, err := fetchTarget(payload.TargetID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Target not found or invalid"})
			return
		}

		if target.TargetType != "domain" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Target type must be domain"})
			return
		}

		go scanSubdomains(payload.TargetID, payload.RunID)
		c.JSON(http.StatusOK, gin.H{"message": "Scan started"})
	})

	log.Printf("Starting subdomain scanner on %s", config.ServerPort)
	r.Run(config.ServerPort)
}
