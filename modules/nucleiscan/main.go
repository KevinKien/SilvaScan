package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"gopkg.in/yaml.v2"
)

// Config struct to hold configuration from config.yaml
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

// Subdomain struct to map the subdomains table
type Subdomain struct {
	ID         int
	TargetID   int
	Subdomain  string
	StatusCode int
	HasHTTPS   bool
	CertExpiry string
	SSLVersion string
	CreatedAt  string
}

// ParsedNucleiResult struct for parsed text results
type ParsedNucleiResult struct {
	TemplateID string
	Type       string
	Severity   string
	Host       string
	Details    string
	RawLine    string
}

var config Config
var db *sql.DB

// LoadConfig loads configuration from config.yaml
func loadConfig() {
	file, err := os.Open("config.yaml")
	if err != nil {
		log.Fatalf("Failed to open config file: %v", err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		log.Fatalf("Failed to decode config file: %v", err)
	}

	// Validate API key
	if config.APIKey == "" {
		log.Fatalf("api_key is required in config")
	}
}

// ConnectDB connects to the MySQL database
func connectDB() {
	var err error
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s",
		config.DBUser,
		config.DBPassword,
		config.DBHost,
		config.DBPort,
		config.DBName,
	)
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Database connection established.")
}

// Get nuclei path
func getNucleiPath() string {
	if runtime.GOOS == "windows" {
		return "tool/nuclei.exe"
	}
	return "tool/nuclei"
}

// Test nuclei installation
func testNuclei() {
	nucleiPath := getNucleiPath()

	// Check if file exists
	if _, err := os.Stat(nucleiPath); os.IsNotExist(err) {
		log.Fatalf("Nuclei binary not found at %s", nucleiPath)
	}

	// Test nuclei version
	cmd := exec.Command(nucleiPath, "-version")
	output, err := cmd.Output()
	if err != nil {
		log.Fatalf("Error running nuclei -version: %v", err)
	}
	log.Printf("Nuclei version: %s", strings.TrimSpace(string(output)))
}

// RunNucleiScan handles the /api/v1/run endpoint
func runNucleiScan(c *gin.Context) {
	var input struct {
		TargetID int    `json:"target_id"`
		RunID    int    `json:"run_id"`
		Mode     string `json:"mode"`
	}

	// Parse the input JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Respond immediately to the client
	c.JSON(http.StatusOK, gin.H{"message": "Nuclei scan started"})

	// Run the background task
	go func() {
		log.Printf("Starting nuclei scan for target_id=%d, run_id=%d, mode=%s", input.TargetID, input.RunID, input.Mode)

		var subdomains []Subdomain
		var err error

		if input.Mode == "single" {
			// Get root domain from targets table
			var domain string
			err := db.QueryRow("SELECT target_value FROM targets WHERE id = ?", input.TargetID).Scan(&domain)
			if err != nil {
				log.Printf("Error fetching domain for TargetID %d: %v", input.TargetID, err)
				notifyCallback(input.TargetID, input.RunID)
				return
			}

			log.Printf("Single mode: scanning domain %s", domain)
			subdomains = append(subdomains, Subdomain{
				ID:        0, // Will be resolved later
				TargetID:  input.TargetID,
				Subdomain: domain,
			})
		} else {
			subdomains, err = fetchSubdomains(input.TargetID)
			if err != nil {
				log.Printf("Error fetching subdomains for TargetID %d: %v", input.TargetID, err)
				notifyCallback(input.TargetID, input.RunID)
				return
			}
		}

		if len(subdomains) == 0 {
			log.Printf("No subdomains found for target ID %d", input.TargetID)
			notifyCallback(input.TargetID, input.RunID)
			return
		}

		log.Printf("Found %d subdomains to scan", len(subdomains))

		// Create wait group for concurrency
		var wg sync.WaitGroup
		sem := make(chan struct{}, config.MaxThreads)

		for _, subdomain := range subdomains {
			wg.Add(1)
			sem <- struct{}{}

			go func(subdomain Subdomain) {
				defer wg.Done()
				processSubdomain(subdomain, input.TargetID, input.RunID)
				<-sem
			}(subdomain)
		}

		wg.Wait()

		// Notify callback
		notifyCallback(input.TargetID, input.RunID)
		log.Printf("Nuclei scan completed for TargetID %d, RunID %d", input.TargetID, input.RunID)
	}()
}

// fetchSubdomains retrieves all subdomains for a given target ID
func fetchSubdomains(targetID int) ([]Subdomain, error) {
	rows, err := db.Query("SELECT id, target_id, subdomain FROM subdomains WHERE target_id = ?", targetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subdomains []Subdomain
	for rows.Next() {
		var s Subdomain
		if err := rows.Scan(&s.ID, &s.TargetID, &s.Subdomain); err != nil {
			return nil, err
		}
		subdomains = append(subdomains, s)
	}
	return subdomains, nil
}

// processSubdomain runs nuclei scan on a subdomain
func processSubdomain(subdomain Subdomain, targetID int, runID int) {
	cmd := "nuclei"
	if runtime.GOOS == "windows" {
		cmd = "tool/nuclei.exe"
	} else {
		cmd = "tool/nuclei"
	}

	// Check if nuclei exists
	if _, err := os.Stat(cmd); os.IsNotExist(err) {
		log.Printf("Nuclei binary not found at %s", cmd)
		return
	}

	target := fmt.Sprintf("https://%s", subdomain.Subdomain)
	args := []string{
		"-u", target,
		"-silent",   // Reduce output noise
		"-no-color", // No color output
	}

	log.Printf("Running nuclei scan for subdomain %s: %s %v", subdomain.Subdomain, cmd, args)

	// Set timeout context
	ctx, cancel := context.WithTimeout(context.Background(), 86400*time.Second) // 1 day timeout
	defer cancel()

	output, err := exec.CommandContext(ctx, cmd, args...).Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Printf("Nuclei scan timed out for subdomain %s", subdomain.Subdomain)
		} else {
			log.Printf("Error running nuclei for subdomain %s: %v", subdomain.Subdomain, err)
		}
		return
	}

	parseAndStoreNucleiResults(output, targetID, subdomain.ID, runID)
}

// ensureSubdomainRecord ensures a subdomain record exists and returns its ID
func ensureSubdomainRecord(targetID int, domain string) int {
	var subdomainID int

	// Try to get existing subdomain ID
	err := db.QueryRow("SELECT id FROM subdomains WHERE subdomain = ? AND target_id = ?", domain, targetID).Scan(&subdomainID)
	if err == sql.ErrNoRows {
		// Create new subdomain record
		res, err := db.Exec("INSERT INTO subdomains (target_id, subdomain, status_code, has_https, created_at) VALUES (?, ?, 0, true, NOW())", targetID, domain)
		if err != nil {
			log.Printf("Failed to create subdomain record: %v", err)
			return 0
		}
		id, _ := res.LastInsertId()
		subdomainID = int(id)
		log.Printf("Created subdomain record for %s with ID %d", domain, subdomainID)
	} else if err != nil {
		log.Printf("Error checking subdomain: %v", err)
		return 0
	}

	return subdomainID
}

// parseAndStoreNucleiResults parses nuclei text output and stores results in database
func parseAndStoreNucleiResults(output []byte, targetID, subdomainID int, runID int) {
	outputStr := string(output)
	lines := strings.Split(outputStr, "\n")

	log.Printf("Parsing nuclei output with %d lines", len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Parse nuclei result line format: [template-id:tag] [type] [severity] target [details]
		// Example: [dns-waf-detect:cloudflare] [dns] [info] kevinkkien.me
		// Example: [weak-cipher-suites:tls-1.0] [ssl] [low] kevinkkien.me:443 ["[tls10 TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA]"]

		if strings.HasPrefix(line, "[") && strings.Contains(line, "]") {
			result := parseNucleiLine(line)
			if result != nil {
				// Ensure subdomain ID exists
				actualSubdomainID := subdomainID
				if actualSubdomainID == 0 {
					actualSubdomainID = ensureSubdomainRecord(targetID, result.Host)
				}

				saveNucleiResult(targetID, actualSubdomainID, runID, result)
			}
		}
	}

	log.Printf("Completed parsing nuclei results for target_id=%d, subdomain_id=%d, run_id=%d", targetID, subdomainID, runID)
}

// parseNucleiLine parses a single nuclei result line
func parseNucleiLine(line string) *ParsedNucleiResult {
	// Pattern: [template-id:tag] [type] [severity] host [details]
	// Example: [dns-waf-detect:cloudflare] [dns] [info] kevinkkien.me

	parts := strings.Fields(line)
	if len(parts) < 4 {
		return nil
	}

	result := &ParsedNucleiResult{
		RawLine: line,
	}

	// Extract template ID (first bracketed part)
	if strings.HasPrefix(parts[0], "[") && strings.HasSuffix(parts[0], "]") {
		result.TemplateID = strings.Trim(parts[0], "[]")
	}

	// Extract type (second bracketed part)
	if len(parts) > 1 && strings.HasPrefix(parts[1], "[") && strings.HasSuffix(parts[1], "]") {
		result.Type = strings.Trim(parts[1], "[]")
	}

	// Extract severity (third bracketed part)
	if len(parts) > 2 && strings.HasPrefix(parts[2], "[") && strings.HasSuffix(parts[2], "]") {
		result.Severity = strings.Trim(parts[2], "[]")
	}

	// Extract host (fourth part, not bracketed)
	if len(parts) > 3 && !strings.HasPrefix(parts[3], "[") {
		result.Host = parts[3]
	}

	// Extract details (remaining parts)
	if len(parts) > 4 {
		result.Details = strings.Join(parts[4:], " ")
	}

	// Validate required fields
	if result.TemplateID == "" || result.Type == "" || result.Severity == "" || result.Host == "" {
		log.Printf("Invalid nuclei line format: %s", line)
		return nil
	}

	return result
}

// saveNucleiResult saves a parsed nuclei result to database
func saveNucleiResult(targetID, subdomainID, runID int, result *ParsedNucleiResult) {
	// Map nuclei types to vulnerability names
	vulnerabilityName := result.TemplateID
	switch result.Type {
	case "dns":
		vulnerabilityName = "DNS Security Check: " + result.TemplateID
	case "ssl":
		vulnerabilityName = "SSL/TLS Security Check: " + result.TemplateID
	case "http":
		vulnerabilityName = "HTTP Security Check: " + result.TemplateID
	default:
		vulnerabilityName = strings.Title(result.Type) + " Check: " + result.TemplateID
	}

	description := fmt.Sprintf("Nuclei scan detected: %s", result.RawLine)
	if result.Details != "" {
		description += fmt.Sprintf(" | Details: %s", result.Details)
	}

	_, err := db.Exec(`
		INSERT INTO nuclei_results (
			target_id, subdomain_id, run_id, template_id, vulnerability_name,
			severity, host, description, matched_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`, targetID, subdomainID, runID, result.TemplateID, vulnerabilityName,
		result.Severity, result.Host, description, result.Host)

	if err != nil {
		log.Printf("Error inserting nuclei result: %v", err)
	} else {
		log.Printf("Saved nuclei result: [%s] %s - %s (%s)", result.TemplateID, result.Type, result.Severity, result.Host)
	}
}

// notifyCallback sends a callback notification when scan is complete
func notifyCallback(targetID, runID int) {
	data := map[string]interface{}{
		"target_id":     targetID,
		"run_id":        runID,
		"activity_name": "scan_nuclei",
		"status":        "completed",
	}

	jsonData, _ := json.Marshal(data)
	req, err := http.NewRequest("POST", config.CallbackURL, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Failed to create callback request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", config.APIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Failed to call callback API: %v", err)
		return
	}
	defer resp.Body.Close()
	log.Printf("Callback notification sent, status: %s", resp.Status)
}

func main() {
	// Load configuration
	loadConfig()

	// Connect to the database
	connectDB()
	defer db.Close()

	// Test nuclei installation
	testNuclei()

	// Initialize router
	router := gin.Default()
	router.POST("/api/v1/run", runNucleiScan)

	// Add a test endpoint
	router.GET("/test", func(c *gin.Context) {
		nucleiPath := getNucleiPath()

		// Test nuclei with a simple command
		cmd := exec.Command(nucleiPath, "-version")
		output, err := cmd.Output()
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{
			"nuclei_path": nucleiPath,
			"version":     string(output),
			"status":      "ok",
		})
	})

	// Start server
	log.Printf("Starting nuclei scanner server on port %s...", config.ServerPort)
	if err := router.Run(config.ServerPort); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
