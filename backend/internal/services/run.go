package services

import (
	"asmbackend/config"
	"asmbackend/internal/models"
	"asmbackend/internal/repositories"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-redis/redis/v8"
	"gopkg.in/yaml.v2"
)

type RunService interface {
	StartRun(targetID uint, workflowID uint) (*models.Run, error) // Changed to uint
	GetRunsByTarget(targetID uint) ([]models.Run, error)          // Changed to uint
	UpdateRunStatus(id uint, status string) error                 // Changed to uint
	GetAllRuns() ([]map[string]interface{}, error)
	GetAllRunsWithPagination(limit int, offset int) (map[string]interface{}, error)
	DeleteRun(id uint) error                                                                  // Changed to uint
	GetScanPortResults(runID uint, subdomain string) ([]map[string]interface{}, error)        // Changed to uint
	GetScanDirsearchResults(runID uint, subdomain string) ([]map[string]interface{}, error)   // Changed to uint
	GetScanFingerprintResults(runID uint, subdomain string) ([]map[string]interface{}, error) // Changed to uint
	GetRunDetails(id uint) (interface{}, error)                                               // Changed to uint
	GetRunTemplate(runID uint) ([]string, error)                                              // Changed to uint
	GetScanNucleiResults(runID uint, subdomain string) ([]map[string]interface{}, error)      // Changed to uint
}

type runService struct {
	runRepo      repositories.RunRepository
	workflowRepo repositories.WorkflowRepository
	config       *config.Config
	redisClient  *redis.Client
}

func NewRunService(runRepo repositories.RunRepository, workflowRepo repositories.WorkflowRepository, config *config.Config, redisClient *redis.Client) RunService {
	return &runService{
		runRepo:      runRepo,
		workflowRepo: workflowRepo,
		config:       config,
		redisClient:  redisClient,
	}
}

func (s *runService) StartRun(targetID uint, workflowID uint) (*models.Run, error) {
	// Create a Run record with status 'pending'
	run := &models.Run{
		TargetID:   targetID,   // Now uint
		WorkflowID: workflowID, // Now uint
		Status:     "pending",
	}
	err := s.runRepo.CreateRun(run)
	if err != nil {
		return nil, err
	}

	// Fetch workflow details from the database
	workflow, err := s.workflowRepo.GetWorkflowByID(uint(workflowID)) // Convert to uint
	if err != nil {
		return nil, fmt.Errorf("failed to fetch workflow: %v", err)
	}

	// Parse workflow YAML content
	var parsedWorkflow models.WorkflowDefinition
	err = yaml.Unmarshal([]byte(workflow.YAMLContent), &parsedWorkflow)
	if err != nil {
		return nil, fmt.Errorf("failed to parse workflow YAML: %v", err)
	}

	mode := parsedWorkflow.GetWorkflowMode()

	// Execute each step in the workflow
	for _, step := range parsedWorkflow.Steps {
		fmt.Printf("execute step: %v\n", step)
		stepType, ok := step["type"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid step type")
		}

		stepName := step["name"].(string)
		fmt.Printf("Executing step: %s of type: %s\n", stepName, stepType)

		if stepType == "activity" {
			activityName := step["activity_name"].(string)
			fmt.Printf("activityName: %s\n", activityName)

			err := s.ExecuteActivityStep(targetID, run.ID, activityName, mode) // run.ID is now uint
			if err != nil {
				return nil, fmt.Errorf("failed to execute activity step %s: %v", stepName, err)
			}
		}
	}

	return run, nil
}

func (s *runService) ExecuteActivityStep(targetID uint, runID uint, activityName string, mode string) error {
	// Fetch the endpoint for the given activity name
	endpoint, exists := s.config.Activities[activityName]
	if !exists {
		return fmt.Errorf("no endpoint configured for activity: %s", activityName)
	}

	fmt.Printf("Calling API for activity '%s' at '%s'\n", activityName, endpoint)

	// Prepare payload
	payload := map[string]interface{}{
		"target_id": targetID,
		"run_id":    runID,
		"mode":      mode,
	}

	// Serialize payload to JSON
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to serialize payload: %v", err)
	}

	fmt.Printf("endpoint: %s, data: %s\n", endpoint, string(data))
	// Make the API call
	resp, err := http.Post(endpoint, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("API call to '%s' failed: %v", endpoint, err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API call to '%s' returned status %d: %s", endpoint, resp.StatusCode, string(body))
	}

	fmt.Printf("Activity '%s' executed successfully with mode '%s'\n", activityName, mode)

	// Store status in Redis
	key := fmt.Sprintf("run:%d:activity:%s:status", runID, activityName)
	value := "running"
	err = s.redisClient.Set(context.Background(), key, value, 0).Err()
	if err != nil {
		return fmt.Errorf("failed to set status in Redis: %v", err)
	}

	fmt.Printf("Status for activity '%s' set to 'running' in Redis\n", activityName)
	return nil
}

func (s *runService) GetRunsByTarget(targetID uint) ([]models.Run, error) {
	return s.runRepo.GetRunsByTarget(targetID)
}

func (s *runService) GetRunDetails(id uint) (interface{}, error) {
	// Fetch the run details
	run, err := s.runRepo.GetRunByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch run details: %v", err)
	}

	// Fetch the workflow details
	workflow, err := s.workflowRepo.GetWorkflowByID(uint(run.WorkflowID)) // Convert to uint
	if err != nil {
		return nil, fmt.Errorf("failed to fetch workflow details: %v", err)
	}

	// Parse the workflow YAML content
	var parsedWorkflow WorkflowDefinition
	err = yaml.Unmarshal([]byte(workflow.YAMLContent), &parsedWorkflow)
	if err != nil {
		return nil, fmt.Errorf("failed to parse workflow YAML: %v", err)
	}

	// Check if the workflow contains an activity named "scan_subdomain"
	hasScanSubdomain := false
	for _, step := range parsedWorkflow.Steps {
		if stepType, ok := step["type"].(string); ok && stepType == "activity" {
			if activityName, ok := step["activity_name"].(string); ok && activityName == "scan_subdomain" {
				hasScanSubdomain = true
				break
			}
		}
	}

	if hasScanSubdomain {
		// If "scan_subdomain" exists, fetch subdomain details
		subdomains, err := s.runRepo.GetSubdomainsByTarget(run.TargetID)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch subdomains: %v", err)
		}

		// Transform subdomain data
		var result []map[string]interface{}
		for _, subdomain := range subdomains {
			result = append(result, map[string]interface{}{
				"domain":      subdomain.Subdomain,
				"status_code": subdomain.StatusCode,
				"has_https":   subdomain.HasHTTPS,
				"cert_expiry": subdomain.CertExpiry,
				"ssl_version": subdomain.SSLVersion,
			})
		}
		return result, nil
	}

	// If "scan_subdomain" does not exist, match target_value with subdomain
	target, err := s.runRepo.GetTargetByID(run.TargetID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch target details: %v", err)
	}

	// Check if target_value matches any subdomain for the same target_id
	subdomain, err := s.runRepo.GetMatchingSubdomain(run.TargetID, target.TargetValue)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch matching subdomain: %v", err)
	}

	// Return the matching subdomain details
	return map[string]interface{}{
		"domain":      subdomain.Subdomain,
		"status_code": subdomain.StatusCode,
		"has_https":   subdomain.HasHTTPS,
		"cert_expiry": subdomain.CertExpiry,
		"ssl_version": subdomain.SSLVersion,
	}, nil
}

func (s *runService) UpdateRunStatus(id uint, status string) error {
	if status != "pending" && status != "running" && status != "completed" && status != "failed" {
		return errors.New("invalid status")
	}
	return s.runRepo.UpdateRunStatus(id, status)
}

// backend/internal/services/run.go - Updated GetAllRuns method
func (s *runService) GetAllRuns() ([]map[string]interface{}, error) {
	runs, err := s.runRepo.GetAllRuns()
	if err != nil {
		return nil, err
	}

	// Transform the data to include target and workflow details
	var result []map[string]interface{}

	// Ensure we always return an array, even if empty
	if runs == nil || len(runs) == 0 {
		return []map[string]interface{}{}, nil
	}

	for _, run := range runs {
		result = append(result, map[string]interface{}{
			"id":           run.ID,
			"status":       run.Status,
			"created_at":   run.CreatedAt,
			"completed_at": run.CompletedAt,
			"target": map[string]interface{}{
				"id":   run.Target.ID,
				"name": run.Target.TargetValue,
			},
			"workflow": map[string]interface{}{
				"id":   run.Workflow.ID,
				"name": run.Workflow.Name,
			},
		})
	}
	return result, nil
}

// Updated GetAllRunsWithPagination method
func (s *runService) GetAllRunsWithPagination(limit int, offset int) (map[string]interface{}, error) {
	runs, totalCount, err := s.runRepo.GetAllRunsWithPagination(limit, offset)
	if err != nil {
		return nil, err
	}

	// Transform the data to include target and workflow details
	var result []map[string]interface{}

	// Handle empty results
	if runs != nil && len(runs) > 0 {
		for _, run := range runs {
			result = append(result, map[string]interface{}{
				"id":           run.ID,
				"status":       run.Status,
				"created_at":   run.CreatedAt,
				"completed_at": run.CompletedAt,
				"target": map[string]interface{}{
					"id":   run.Target.ID,
					"name": run.Target.TargetValue,
				},
				"workflow": map[string]interface{}{
					"id":   run.Workflow.ID,
					"name": run.Workflow.Name,
				},
			})
		}
	} else {
		result = []map[string]interface{}{} // Ensure empty array
	}

	// Calculate pagination metadata
	totalPages := 0
	currentPage := 0
	if limit > 0 {
		totalPages = int((totalCount + int64(limit) - 1) / int64(limit))
		if offset >= 0 && limit > 0 {
			currentPage = (offset / limit) + 1
		}
	}

	return map[string]interface{}{
		"data": result,
		"pagination": map[string]interface{}{
			"total_count":  totalCount,
			"total_pages":  totalPages,
			"current_page": currentPage,
			"limit":        limit,
			"offset":       offset,
		},
	}, nil
}

func (s *runService) DeleteRun(id uint) error {
	return s.runRepo.DeleteRunbyID(id)
}

func (s *runService) GetScanPortResults(runID uint, subdomain string) ([]map[string]interface{}, error) {
	return s.runRepo.GetScanPortResults(runID, subdomain)
}

func (s *runService) GetScanDirsearchResults(runID uint, subdomain string) ([]map[string]interface{}, error) {
	return s.runRepo.GetScanDirsearchResults(runID, subdomain)
}

func (s *runService) GetScanFingerprintResults(runID uint, subdomain string) ([]map[string]interface{}, error) {
	return s.runRepo.GetScanFingerprintResults(runID, subdomain)
}

func (s *runService) GetRunTemplate(runID uint) ([]string, error) {
	// Fetch the run details
	run, err := s.runRepo.GetRunByID(runID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch run details: %v", err)
	}

	// Fetch the workflow details
	workflow, err := s.workflowRepo.GetWorkflowByID(uint(run.WorkflowID)) // Convert to uint
	if err != nil {
		return nil, fmt.Errorf("failed to fetch workflow details: %v", err)
	}

	// Parse the workflow YAML content
	var parsedWorkflow WorkflowDefinition
	err = yaml.Unmarshal([]byte(workflow.YAMLContent), &parsedWorkflow)
	if err != nil {
		return nil, fmt.Errorf("failed to parse workflow YAML: %v", err)
	}

	// Extract activity names (excluding scan_subdomain)
	var activityNames []string
	for _, step := range parsedWorkflow.Steps {
		if stepType, ok := step["type"].(string); ok {
			if stepType == "activity" || stepType == "child_activity" {
				if activityName, ok := step["activity_name"].(string); ok {
					if activityName != "scan_subdomain" {
						activityNames = append(activityNames, activityName)
					}
				}
			}
		}
	}

	return activityNames, nil
}

func (s *runService) GetScanNucleiResults(runID uint, subdomain string) ([]map[string]interface{}, error) {
	return s.runRepo.GetScanNucleiResults(runID, subdomain)
}
