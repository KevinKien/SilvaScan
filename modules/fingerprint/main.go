package main

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"gopkg.in/yaml.v2"
)

// Config struct to hold configuration from config.yaml
type ConfigStruct struct {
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

var Config ConfigStruct
var DB *sql.DB

// LoadConfig loads configuration from config.yaml
func LoadConfig() {
	file, err := os.Open("config.yaml")
	if err != nil {
		log.Fatalf("Failed to open config file: %v", err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&Config); err != nil {
		log.Fatalf("Failed to decode config file: %v", err)
	}

	// Validate API key
	if Config.APIKey == "" {
		log.Fatalf("api_key is required in config")
	}
}

// ConnectDB connects to the MySQL database
func ConnectDB() {
	var err error
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s",
		Config.DBUser,
		Config.DBPassword,
		Config.DBHost,
		Config.DBPort,
		Config.DBName,
	)
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Database connection established.")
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

// FingerprintResult struct to map the fingerprint_results table
type FingerprintResult struct {
	ID          int
	TargetID    int
	SubdomainID int
	Category    string
	Application string
	Version     string
	Title       string
	MatchedAt   string
	CreatedAt   string
}

// RunFingerPrint handles the /api/v1/run endpoint
func RunFingerPrint(c *gin.Context) {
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
	c.JSON(http.StatusOK, gin.H{"message": "Scan started"})

	// Run the background task
	go func() {
		var subdomains []Subdomain
		var err error

		if input.Mode == "single" {
			// Lấy domain gốc từ bảng targets
			var domain string
			err := DB.QueryRow("SELECT target_value FROM targets WHERE id = ?", input.TargetID).Scan(&domain)
			if err != nil {
				log.Printf("Error fetching domain for TargetID %d: %v", input.TargetID, err)
				return
			}

			var existingID int
			err = DB.QueryRow("SELECT id FROM subdomains WHERE subdomain = ? AND target_id = ?", domain, input.TargetID).Scan(&existingID)

			if err == sql.ErrNoRows {
				// Chưa tồn tại, insert vào subdomains
				res, err := DB.Exec(`
					INSERT INTO subdomains (target_id, subdomain, status_code, has_https, created_at)
					VALUES (?, ?, ?, ?, NOW())
				`, input.TargetID, domain, 0, false)
				if err != nil {
					log.Printf("Failed to insert root domain into subdomains: %v", err)
					return
				}

				insertedID, err := res.LastInsertId()
				if err != nil {
					log.Printf("Failed to retrieve inserted subdomain ID: %v", err)
					return
				}

				subdomains = append(subdomains, Subdomain{
					ID:        int(insertedID),
					TargetID:  input.TargetID,
					Subdomain: domain,
				})
			} else if err != nil {
				log.Printf("Failed to check for existing subdomain: %v", err)
				return
			} else {
				// Đã tồn tại rồi
				subdomains = append(subdomains, Subdomain{
					ID:        existingID,
					TargetID:  input.TargetID,
					Subdomain: domain,
				})
			}
		} else {
			subdomains, err = fetchSubdomains(input.TargetID)
			if err != nil {
				log.Printf("Error fetching subdomains for TargetID %d: %v", input.TargetID, err)
				return
			}
		}

		// Create wait group for concurrency
		var wg sync.WaitGroup
		sem := make(chan struct{}, Config.MaxThreads)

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
		log.Printf("Background task completed for TargetID %d, RunID %d", input.TargetID, input.RunID)
	}()
}

func fetchSubdomains(targetID int) ([]Subdomain, error) {
	rows, err := DB.Query("SELECT * FROM subdomains WHERE target_id = ?", targetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subdomains []Subdomain
	for rows.Next() {
		var s Subdomain
		if err := rows.Scan(&s.ID, &s.TargetID, &s.Subdomain, &s.StatusCode, &s.HasHTTPS, &s.CertExpiry, &s.SSLVersion, &s.CreatedAt); err != nil {
			return nil, err
		}
		subdomains = append(subdomains, s)
	}
	return subdomains, nil
}

func processSubdomain(subdomain Subdomain, targetID int, runID int) {
	// Determine the OS and set the appropriate commands
	var webanalyzeCmdPath, observerCmdPath string
	if runtime.GOOS == "windows" {
		webanalyzeCmdPath = "tool/webanalyze.exe"
		observerCmdPath = "tool/observer_ward.exe"
	} else {
		webanalyzeCmdPath = "tool/webanalyze"
		observerCmdPath = "tool/observer_ward"
	}

	// Update webanalyze tool
	log.Println("Updating webanalyze tool...")
	webanalyzeUpdateCmd := exec.Command(webanalyzeCmdPath, "-update")
	if err := webanalyzeUpdateCmd.Run(); err != nil {
		log.Printf("Error updating webanalyze: %v", err)
	}

	// Update observer_ward tool
	log.Println("Updating observer_ward tool...")
	observerUpdateCmd := exec.Command(observerCmdPath, "-u")
	if err := observerUpdateCmd.Run(); err != nil {
		log.Printf("Error updating observer_ward (-u): %v", err)
	}
	observerSelfUpdateCmd := exec.Command(observerCmdPath, "--update-self")
	if err := observerSelfUpdateCmd.Run(); err != nil {
		log.Printf("Error updating observer_ward (--update-self): %v", err)
	}

	// Run webanalyze
	log.Printf("Running webanalyze for %s...", subdomain.Subdomain)
	webanalyzeCmd := exec.Command(webanalyzeCmdPath, "-host", subdomain.Subdomain, "-output", "csv")
	webanalyzeOutput, err := webanalyzeCmd.Output()
	if err != nil {
		log.Printf("Error running webanalyze for %s: %v", subdomain.Subdomain, err)
		return
	}
	saveWebAnalyzeOutput(webanalyzeOutput, targetID, subdomain.ID, runID)

	// Run observer_ward
	log.Printf("Running observer_ward for %s...", subdomain.Subdomain)
	observerCmd := exec.Command(observerCmdPath, "-t", subdomain.Subdomain, "--format", "json")
	observerOutput, err := observerCmd.Output()
	if err != nil {
		log.Printf("Error running observer_ward for %s: %v", subdomain.Subdomain, err)
		return
	}
	saveObserverWardOutput(observerOutput, targetID, subdomain.ID, runID)
}

func saveWebAnalyzeOutput(output []byte, targetID, subdomainID int, runID int) {
	// Parse CSV output
	reader := csv.NewReader(strings.NewReader(string(output)))
	records, err := reader.ReadAll()
	if err != nil {
		log.Printf("Error parsing webanalyze output CSV: %v", err)
		return
	}

	// Iterate through each record and save to database
	for _, record := range records {
		// Ensure the record has the required fields
		if len(record) < 4 {
			log.Printf("Skipping invalid record in webanalyze output: %v", record)
			continue
		}

		category := record[1]    // e.g., "JavaScript frameworks"
		application := record[2] // e.g., "React"
		version := record[3]     // e.g., "16.13.1"

		// Insert into database
		_, err := DB.Exec(`
			INSERT INTO fingerprint_results (target_id, subdomain_id, run_id, category, application, version, created_at)
			VALUES (?, ?, ?, ?, ?, ?, NOW())
		`, targetID, subdomainID, runID, category, application, version)
		if err != nil {
			log.Printf("Error inserting webanalyze result into database: %v", err)
		}
	}
	log.Printf("Webanalyze results saved for subdomain ID %d", subdomainID)
}

// saveObserverWardOutput saves the output of observer_ward to the database
func saveObserverWardOutput(output []byte, targetID, subdomainID int, runID int) {
	// Convert output to string
	outputStr := string(output)

	// Find the JSON part by searching for the first '{' and last '}'
	startIdx := strings.Index(outputStr, "{")
	endIdx := strings.LastIndex(outputStr, "}")
	if startIdx == -1 || endIdx == -1 {
		log.Printf("Error: No JSON found in observer_ward output for subdomain ID %d", subdomainID)
		return
	}

	// Extract the JSON part
	jsonPart := outputStr[startIdx : endIdx+1]

	// Parse JSON
	var parsedOutput map[string]interface{}
	err := json.Unmarshal([]byte(jsonPart), &parsedOutput)
	if err != nil {
		log.Printf("Error parsing observer_ward output JSON: %v", err)
		return
	}

	// Iterate through the parsed JSON
	for url, data := range parsedOutput {
		dataMap, ok := data.(map[string]interface{})
		if !ok {
			log.Printf("Skipping invalid data for URL %s", url)
			continue
		}

		// Extract title
		title := ""
		if titles, exists := dataMap["title"].([]interface{}); exists && len(titles) > 0 {
			title = titles[0].(string)
		}

		// Extract fingerprints
		if fingerprints, exists := dataMap["fingerprints"].([]interface{}); exists {
			for _, fingerprint := range fingerprints {
				fpMap, ok := fingerprint.(map[string]interface{})
				if !ok {
					continue
				}

				// Extract details from fingerprint
				category := "Unknown"
				if matcherResults, exists := fpMap["matcher-results"].([]interface{}); exists && len(matcherResults) > 0 {
					if template, exists := matcherResults[0].(map[string]interface{})["template"].(string); exists {
						category = template
					}
				}

				application := ""
				if info, exists := fpMap["info"].(map[string]interface{}); exists {
					application = info["name"].(string)
				}

				matchedAt := ""
				if matchedAtVal, exists := fpMap["matched-at"].(string); exists {
					matchedAt = matchedAtVal
				}

				// Insert into database
				_, err := DB.Exec(`
					INSERT INTO fingerprint_results (target_id, subdomain_id, run_id, category, application, title, matched_at, created_at)
					VALUES (?, ?, ?, ?, ?, ?, ?, NOW())
				`, targetID, subdomainID, runID, category, application, title, matchedAt)
				if err != nil {
					log.Printf("Error inserting observer_ward result into database: %v", err)
				}
			}
		}
	}
	log.Printf("Observer_ward results saved for subdomain ID %d", subdomainID)
}

func notifyCallback(targetID, runID int) {
	data := map[string]interface{}{
		"target_id":     targetID,
		"run_id":        runID,
		"activity_name": "scan_fingerprint",
		"status":        "completed",
	}

	jsonData, _ := json.Marshal(data)
	req, err := http.NewRequest("POST", Config.CallbackURL, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Failed to create request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", Config.APIKey)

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
	LoadConfig()

	// Connect to the database
	ConnectDB()
	defer DB.Close()

	// Initialize router
	router := gin.Default()
	router.POST("/api/v1/run", RunFingerPrint)

	// Start server
	log.Printf("Starting server on port %s...", Config.ServerPort)
	if err := router.Run(Config.ServerPort); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
