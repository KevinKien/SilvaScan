package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"gopkg.in/yaml.v2"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

type Config struct {
	DBUser      string `yaml:"db_user"`
	DBPassword  string `yaml:"db_password"`
	DBName      string `yaml:"db_name"`
	DBHost      string `yaml:"db_host"`
	DBPort      string `yaml:"db_port"`
	CallbackURL string `yaml:"callback_url"`
	MaxThreads  int    `yaml:"max_threads"`
	ServerPort  string `yaml:"server_port"`
	APIKey      string `yaml:"api_key"`
}

type Subdomain struct {
	ID         int
	TargetID   int
	Subdomain  string
	StatusCode int
	HasHTTPS   bool
}

type DirSearchResultOutput struct {
	Path       string
	StatusCode int
	Size       int
}

type DirSearchResult struct {
	TargetID    int
	SubdomainID int
	Path        string
	StatusCode  int
}

var config Config
var db *sql.DB

func loadConfig() {
	file, err := ioutil.ReadFile("config.yaml")
	if err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}
	if err := yaml.Unmarshal(file, &config); err != nil {
		log.Fatalf("Failed to parse config file: %v", err)
	}

	// Validate API key
	if config.APIKey == "" {
		log.Fatalf("api_key is required in config")
	}
}

func connectDB() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", config.DBUser, config.DBPassword, config.DBHost, config.DBPort, config.DBName)
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
}

func runDirSearch(targetID int, runID int, mode string) {
	var subdomains []Subdomain
	var err error

	if mode == "single" {
		// Lấy domain gốc từ targets
		var domain string
		err = db.QueryRow("SELECT target_value FROM targets WHERE id = ?", targetID).Scan(&domain)
		if err != nil {
			log.Printf("Error fetching target_value: %v", err)
			return
		}

		// Kiểm tra xem subdomain đã tồn tại chưa
		var subdomainID int
		err = db.QueryRow("SELECT id FROM subdomains WHERE target_id = ? AND subdomain = ?", targetID, domain).Scan(&subdomainID)
		if err == sql.ErrNoRows {
			// Chưa có thì insert
			res, err := db.Exec("INSERT INTO subdomains (target_id, subdomain, status_code, has_https) VALUES (?, ?, ?, ?)",
				targetID, domain, 0, false)
			if err != nil {
				log.Printf("Error inserting root domain into subdomains: %v", err)
				return
			}
			id, _ := res.LastInsertId()
			subdomainID = int(id)
		} else if err != nil {
			log.Printf("Error checking subdomain existence: %v", err)
			return
		}

		subdomains = []Subdomain{{ID: subdomainID, TargetID: targetID, Subdomain: domain}}
	} else {
		subdomains, err = getSubdomains(targetID)
		if err != nil {
			log.Printf("Error fetching subdomains: %v", err)
			return
		}
	}

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, config.MaxThreads)

	for _, sub := range subdomains {
		wg.Add(1)
		semaphore <- struct{}{}

		go func(sub Subdomain) {
			defer wg.Done()
			processSubdomain(sub, targetID, runID)
			<-semaphore
		}(sub)
	}

	wg.Wait()
	notifyCallback(targetID, runID)
}

func getSubdomains(targetID int) ([]Subdomain, error) {
	rows, err := db.Query("SELECT id, target_id, subdomain, status_code, has_https FROM subdomains WHERE target_id = ?", targetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subdomains []Subdomain
	for rows.Next() {
		var sub Subdomain
		if err := rows.Scan(&sub.ID, &sub.TargetID, &sub.Subdomain, &sub.StatusCode, &sub.HasHTTPS); err != nil {
			return nil, err
		}
		subdomains = append(subdomains, sub)
	}
	return subdomains, nil
}

func processSubdomain(sub Subdomain, targetID int, runID int) {
	cmd := "ffuf"
	if runtime.GOOS == "windows" {
		cmd = "tool/ffuf.exe"
	} else {
		cmd = "tool/ffuf"
	}

	args := []string{"-w", "wordlist/test.txt", "-u", fmt.Sprintf("http://%s/FUZZ", sub.Subdomain)}
	output, err := exec.Command(cmd, args...).Output()
	if err != nil {
		log.Printf("Error running ffuf for subdomain %s: %v", sub.Subdomain, err)
		return
	}

	parseAndStoreDirResults(output, targetID, sub.ID, runID)
}

func parseAndStoreDirResults(output []byte, targetID, subdomainID int, runID int) {
	// Parse ffuf output and store results in the database (example logic)
	results := parseFFUFOutput(output)
	log.Printf("%v", results)

	for _, result := range results {
		_, err := db.Exec("INSERT INTO dirsearch_results (target_id, subdomain_id, run_id, path, status_code) VALUES (?, ?, ?, ?, ?)",
			targetID, subdomainID, runID, result.Path, result.StatusCode)
		if err != nil {
			log.Printf("Error inserting dirsearch result: %v", err)
		}
	}
}

func parseFFUFOutput(output []byte) []DirSearchResult {
	// Define a regex to extract the necessary information from ffuf output
	expression := regexp.MustCompile(`(?m)^(\S+)\s+\[Status: (\d+), Size: (\d+),.*$`)

	results := []DirSearchResult{}
	lines := bytes.Split(output, []byte("\n"))

	for _, line := range lines {
		matches := expression.FindSubmatch(line)
		if len(matches) == 4 {
			path := strings.TrimSpace(string(matches[1]))
			statusCode, err1 := strconv.Atoi(string(matches[2]))
			// size is extracted but not used, so we ignore it to avoid unused variable errors
			_, err2 := strconv.Atoi(string(matches[3]))
			if err1 == nil && err2 == nil {
				results = append(results, DirSearchResult{
					Path:       path,
					StatusCode: statusCode,
				})
			}
		}
	}

	return results
}

func notifyCallback(targetID int, runID int) {
	data := map[string]interface{}{
		"target_id":     targetID,
		"run_id":        runID,
		"activity_name": "scan_dirsearch",
		"status":        "completed",
	}
	jsonData, _ := json.Marshal(data)

	req, err := http.NewRequest("POST", config.CallbackURL, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Failed to create request: %v", err)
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
	log.Printf("Callback response: %s", resp.Status)
}

func main() {
	loadConfig()
	connectDB()

	r := gin.Default()

	r.POST("/api/v1/run", func(c *gin.Context) {
		var request struct {
			TargetID int    `json:"target_id"`
			RunID    int    `json:"run_id"`
			Mode     string `json:"mode"` // full hoặc single
		}
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
			return
		}

		if request.Mode != "single" {
			request.Mode = "full"
		}

		go runDirSearch(request.TargetID, request.RunID, request.Mode)
		c.JSON(http.StatusOK, gin.H{"message": "Scan started", "mode": request.Mode})
	})

	r.Run(config.ServerPort)
}
