package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v2"

	_ "github.com/go-sql-driver/mysql"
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

type Subdomain struct {
	ID        int    `json:"id"`
	TargetID  int    `json:"target_id"`
	Subdomain string `json:"subdomain"`
}

type Port struct {
	TargetID    int    `json:"target_id"`
	SubdomainID int    `json:"subdomain_id"`
	RunID       int    `json:"run_id"`
	Port        int    `json:"port"`
	ServiceName string `json:"service_name"`
	Version     string `json:"version"`
	Status      string `json:"status"`
}

var config Config

func loadConfig() {
	file, err := os.Open("config.yaml")
	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	err = decoder.Decode(&config)
	if err != nil {
		log.Fatalf("Error decoding config file: %v", err)
	}

	// Validate API key
	if config.APIKey == "" {
		log.Fatalf("api_key is required in config")
	}

}

func getDBConnection() (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", config.DBUser, config.DBPassword, config.DBHost, config.DBPort, config.DBName)
	return sql.Open("mysql", dsn)
}

// Sửa lỗi: Bỏ tham số wg ra khỏi hàm scanSubdomain
func scanSubdomain(subdomain Subdomain, runID int, db *sql.DB) {
	// Step 1: Use RustScan to find open ports
	command := "rustscan"
	args := []string{"-a", subdomain.Subdomain}
	if runtime.GOOS == "windows" {
		command = "tool/rustscan.exe"
	} else {
		command = "tool/rustscan"
	}

	cmd := exec.Command(command, args...)
	var rustScanOutput bytes.Buffer
	cmd.Stdout = &rustScanOutput

	if err := cmd.Run(); err != nil {
		log.Printf("Error running RustScan for %s: %v", subdomain.Subdomain, err)
		return
	}

	openPorts := parseRustScanOutput(rustScanOutput.String())

	// Step 2: Use Nmap to detect service name and version for each port
	for _, port := range openPorts {
		nmapCmd := exec.Command("nmap", "-sV", "-p", fmt.Sprintf("%d", port), subdomain.Subdomain)
		var nmapOutput bytes.Buffer
		nmapCmd.Stdout = &nmapOutput

		if err := nmapCmd.Run(); err != nil {
			log.Printf("Error running Nmap for %s on port %d: %v", subdomain.Subdomain, port, err)
			continue
		}

		serviceName, version := parseNmapOutput(nmapOutput.String())

		// Step 3: Insert into database
		_, err := db.Exec(`INSERT INTO ports (target_id, subdomain_id, run_id, port, service_name, version, status) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			subdomain.TargetID, subdomain.ID, runID, port, serviceName, version, "open")
		if err != nil {
			log.Printf("Error inserting port data for subdomain %s: %v", subdomain.Subdomain, err)
		}
	}
}

func parseRustScanOutput(output string) []int {
	var ports []int
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		// Look for lines starting with "Open" and extract the port
		if strings.HasPrefix(line, "Open") {
			fields := strings.Fields(line)
			if len(fields) > 1 {
				// Extract the part after "Open" (e.g., "172.67.141.105:80")
				addressPort := fields[1]
				parts := strings.Split(addressPort, ":")
				if len(parts) == 2 {
					port, err := strconv.Atoi(parts[1]) // Get the port part
					if err != nil {
						log.Printf("Skipping invalid port data: %v", err)
						continue
					}
					ports = append(ports, port)
				}
			}
		}
	}

	return ports
}

func parseNmapOutput(output string) (string, string) {
	// Example parsing logic (replace with actual parsing)
	serviceName := "unknown"
	version := "unknown"
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "/tcp open") {
			fields := strings.Fields(line)
			if len(fields) > 2 {
				serviceName = fields[2]
			}
			if len(fields) > 3 {
				version = strings.Join(fields[3:], " ")
			}
		}
	}
	return serviceName, version
}

func atoi(s string) int {
	result, err := strconv.Atoi(s)
	if err != nil {
		log.Printf("Error converting string to int: %v", err)
		return 0
	}
	return result
}

func runScan(c *gin.Context) {
	var request struct {
		TargetID int    `json:"target_id"`
		RunID    int    `json:"run_id"`
		Mode     string `json:"mode"` // "full" or "single"
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Scan started", "target_id": request.TargetID, "run_id": request.RunID})

	go func(targetID, runID int, mode string) {
		db, err := getDBConnection()
		if err != nil {
			log.Printf("Error connecting to DB: %v", err)
			return
		}
		defer db.Close()

		var subdomains []Subdomain

		if mode == "single" {
			var domain string
			err := db.QueryRow("SELECT target_value FROM targets WHERE id = ?", targetID).Scan(&domain)
			if err != nil {
				log.Printf("Error getting domain: %v", err)
				return
			}
			subdomains = append(subdomains, Subdomain{ID: 0, TargetID: targetID, Subdomain: domain})
		} else {
			rows, err := db.Query("SELECT id, target_id, subdomain FROM subdomains WHERE target_id = ?", targetID)
			if err != nil {
				log.Printf("Error querying subdomains: %v", err)
				return
			}
			defer rows.Close()

			for rows.Next() {
				var s Subdomain
				if err := rows.Scan(&s.ID, &s.TargetID, &s.Subdomain); err == nil {
					subdomains = append(subdomains, s)
				}
			}
		}

		var wg sync.WaitGroup
		sem := make(chan struct{}, config.MaxThreads)

		for _, sub := range subdomains {
			wg.Add(1)
			sem <- struct{}{}
			go func(sub Subdomain) {
				defer func() {
					if r := recover(); r != nil {
						log.Printf("Recovered from panic: %v", r)
					}
					wg.Done() // Đảm bảo Done() luôn được gọi
					<-sem
				}()
				// Gọi scanSubdomain mà không cần truyền wg
				scanSubdomain(sub, runID, db)
			}(sub)
		}

		wg.Wait()
		notifyCallback("scan_port", targetID, runID)

	}(request.TargetID, request.RunID, request.Mode)
}

func notifyCallback(activity string, targetID, runID int) {
	data := map[string]interface{}{
		"activity_name": "scan_port",
		"target_id":     targetID,
		"run_id":        runID,
		"status":        "completed",
	}
	body, _ := json.Marshal(data)
	req, err := http.NewRequest("POST", config.CallbackURL, bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Error creating callback request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", config.APIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error sending callback: %v", err)
		return
	}
	defer resp.Body.Close()
	log.Printf("Callback sent: %s", resp.Status)
}

func main() {
	loadConfig()

	r := gin.Default()
	r.POST("/api/v1/run", runScan)

	if err := r.Run(config.ServerPort); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
