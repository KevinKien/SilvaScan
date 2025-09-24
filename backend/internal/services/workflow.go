package services

import (
	"asmbackend/config"
	"asmbackend/internal/models"
	"asmbackend/internal/repositories"
	"asmbackend/internal/utils"
	"fmt"
	"log"
	"strings"
	"sync"

	"gopkg.in/yaml.v2"
)

type WorkflowService struct {
	repo    repositories.WorkflowRepository
	runRepo repositories.RunRepository
	config  *config.Config
}

// WorkflowDefinition represents the complete workflow structure
type WorkflowDefinition struct {
	Settings WorkflowSettings         `yaml:"settings"`
	Steps    []map[string]interface{} `yaml:"steps"`
}

// WorkflowSettings represents global workflow settings
type WorkflowSettings struct {
	Mode              string `yaml:"mode"`
	ParallelExecution bool   `yaml:"parallel_execution"`
	Timeout           string `yaml:"timeout,omitempty"`
}

func NewWorkflowService(repo repositories.WorkflowRepository, runRepo repositories.RunRepository, config *config.Config) *WorkflowService {
	return &WorkflowService{
		repo:    repo,
		runRepo: runRepo,
		config:  config,
	}
}

func (w *WorkflowService) StartWorkflow(workflowID string, steps []map[string]string) {
	for _, step := range steps {
		stepData := fmt.Sprintf("%s:%s", workflowID, step["activity_name"])
		err := utils.AddToQueue("workflow_queue", stepData)
		if err != nil {
			log.Printf("Failed to enqueue step: %v", err)
			continue
		}
	}
	err := utils.UpdateWorkflowState(workflowID, "pending")
	if err != nil {
		log.Printf("Failed to update workflow state: %v", err)
	}
}

func (w *WorkflowService) ProcessWorkflow() {
	for {
		step, err := utils.GetFromQueue("workflow_queue")
		if err != nil {
			log.Printf("Queue is empty: %v", err)
			break
		}

		log.Printf("Processing step: %s", step)
		workflowID := strings.Split(step, ":")[0]
		utils.UpdateWorkflowState(workflowID, "running")
		utils.UpdateWorkflowState(workflowID, "completed") // Simulate step completion
	}
}

func (w *WorkflowService) ProcessStepResponse(targetID, runID uint, activityName, status string) error {
	// Update the current activity's status to "completed" in Redis
	if status == "completed" {
		err := utils.MarkStepAsCompleted(int(runID), activityName) // Convert uint to int for Redis function
		if err != nil {
			return fmt.Errorf("failed to mark step '%s' as completed in Redis: %v", activityName, err)
		}
		fmt.Printf("Activity '%s' status updated to 'completed' in Redis\n", activityName)
	}

	// Fetch run details to get the workflowID
	run, err := w.runRepo.GetWorkflowRunByID(runID)
	if err != nil {
		return fmt.Errorf("failed to fetch run details: %v", err)
	}
	workflowID := run.WorkflowID

	// Fetch workflow details from the database
	workflow, err := w.repo.GetWorkflowByID(workflowID)
	if err != nil {
		return fmt.Errorf("failed to fetch workflow: %v", err)
	}

	// Parse workflow YAML content using shared model
	var parsedWorkflow models.WorkflowDefinition
	err = yaml.Unmarshal([]byte(workflow.YAMLContent), &parsedWorkflow)
	if err != nil {
		return fmt.Errorf("failed to parse workflow YAML: %v", err)
	}

	// Get workflow settings with defaults
	workflowMode := parsedWorkflow.GetWorkflowMode()
	parallelExecution := parsedWorkflow.GetParallelExecution()

	fmt.Printf("Workflow settings - Mode: %s, Parallel: %t\n", workflowMode, parallelExecution)

	// Get child_activity steps
	childActivitySteps := parsedWorkflow.GetChildActivitySteps()
	if len(childActivitySteps) == 0 {
		fmt.Printf("No child_activity steps found in workflow '%d'\n", workflowID)
		return nil
	}

	// Handle parallel vs sequential execution
	if parallelExecution {
		return w.processStepsParallel(targetID, runID, workflowID, childActivitySteps, &parsedWorkflow)
	} else {
		return w.processStepsSequential(targetID, runID, workflowID, childActivitySteps, &parsedWorkflow)
	}
}

// processStepsSequential handles sequential step execution
func (w *WorkflowService) processStepsSequential(targetID, runID, workflowID uint, childActivitySteps []map[string]interface{}, parsedWorkflow *models.WorkflowDefinition) error {
	allStepsCompleted := true

	for _, step := range childActivitySteps {
		stepName := step["name"].(string)
		childActivityName, ok := step["activity_name"].(string)
		if !ok {
			return fmt.Errorf("invalid or missing activity_name for step '%s'", stepName)
		}

		// Get effective mode for this step
		stepMode := parsedWorkflow.GetEffectiveMode(step)

		// Check the current status of this child activity
		stepStatus, err := utils.CheckChildActivityStatus(int(runID), childActivityName) // Convert uint to int
		if err != nil {
			return err
		}

		if stepStatus == "" {
			// This is the first unprocessed step → execute it, then break
			fmt.Printf("Executing child activity (sequential): '%s' with mode '%s'\n", childActivityName, stepMode)

			err := utils.CallAPI(childActivityName, int(targetID), int(runID), stepMode, w.config) // Convert uint to int
			if err != nil {
				return fmt.Errorf("failed to call API for child activity '%s': %v", childActivityName, err)
			}

			err = utils.MarkChildActivityAsRunning(int(runID), childActivityName) // Convert uint to int
			if err != nil {
				return fmt.Errorf("failed to mark activity '%s' as running: %v", childActivityName, err)
			}

			fmt.Printf("Child activity '%s' started and marked as 'running' in Redis (sequential)\n", childActivityName)
			allStepsCompleted = false
			break // Stop after executing the first unprocessed step
		} else if stepStatus != "completed" {
			allStepsCompleted = false
		} else {
			// Step already completed, skip
			fmt.Printf("Child activity '%s' already processed with status '%s'. Skipping.\n", childActivityName, stepStatus)
		}
	}

	// Check if all steps are completed
	return w.checkWorkflowCompletion(runID, workflowID, allStepsCompleted)
}

// processStepsParallel handles parallel step execution
func (w *WorkflowService) processStepsParallel(targetID, runID, workflowID uint, childActivitySteps []map[string]interface{}, parsedWorkflow *models.WorkflowDefinition) error {
	var pendingSteps []map[string]interface{}
	allStepsCompleted := true

	// First, check status of all steps and collect pending ones
	for _, step := range childActivitySteps {
		stepName := step["name"].(string)
		childActivityName, ok := step["activity_name"].(string)
		if !ok {
			return fmt.Errorf("invalid or missing activity_name for step '%s'", stepName)
		}

		stepStatus, err := utils.CheckChildActivityStatus(int(runID), childActivityName) // Convert uint to int
		if err != nil {
			return err
		}

		if stepStatus == "" {
			// This step hasn't been started yet
			pendingSteps = append(pendingSteps, step)
			allStepsCompleted = false
		} else if stepStatus != "completed" {
			// This step is running but not completed
			allStepsCompleted = false
		} else {
			fmt.Printf("Child activity '%s' already completed. Skipping.\n", childActivityName)
		}
	}

	// Execute all pending steps in parallel
	if len(pendingSteps) > 0 {
		fmt.Printf("Executing %d child activities in parallel\n", len(pendingSteps))

		var wg sync.WaitGroup
		var mu sync.Mutex
		var executionErrors []error

		for _, step := range pendingSteps {
			wg.Add(1)
			go func(step map[string]interface{}) {
				defer wg.Done()

				childActivityName := step["activity_name"].(string)

				// Get effective mode for this step
				stepMode := parsedWorkflow.GetEffectiveMode(step)

				fmt.Printf("Executing child activity (parallel): '%s' with mode '%s'\n", childActivityName, stepMode)

				// Mark as running first
				err := utils.MarkChildActivityAsRunning(int(runID), childActivityName) // Convert uint to int
				if err != nil {
					mu.Lock()
					executionErrors = append(executionErrors, fmt.Errorf("failed to mark activity '%s' as running: %v", childActivityName, err))
					mu.Unlock()
					return
				}

				// Execute the activity
				err = utils.CallAPI(childActivityName, int(targetID), int(runID), stepMode, w.config) // Convert uint to int
				if err != nil {
					mu.Lock()
					executionErrors = append(executionErrors, fmt.Errorf("failed to call API for child activity '%s': %v", childActivityName, err))
					mu.Unlock()
					return
				}

				fmt.Printf("Child activity '%s' started successfully (parallel)\n", childActivityName)
			}(step)
		}

		// Wait for all parallel executions to complete
		wg.Wait()

		// Check for any execution errors
		if len(executionErrors) > 0 {
			errorMessages := make([]string, len(executionErrors))
			for i, err := range executionErrors {
				errorMessages[i] = err.Error()
			}
			return fmt.Errorf("parallel execution errors: %s", strings.Join(errorMessages, "; "))
		}

		allStepsCompleted = false // Since we just started new activities
	}

	// Check if all steps are completed
	return w.checkWorkflowCompletion(runID, workflowID, allStepsCompleted)
}

// checkWorkflowCompletion checks if workflow is complete and handles cleanup
func (w *WorkflowService) checkWorkflowCompletion(runID, workflowID uint, allStepsCompleted bool) error {
	if allStepsCompleted {
		fmt.Printf("All steps in workflow '%d' are completed. Updating status and cleaning up.\n", workflowID)

		// Update the status of the scan to "completed"
		err := w.runRepo.UpdateRunStatus(runID, "completed")
		if err != nil {
			return fmt.Errorf("failed to update run status to 'completed': %v", err)
		}

		// Clean up Redis keys related to this workflow
		err = utils.CleanupWorkflowKeys(int(runID)) // Convert uint to int
		if err != nil {
			return fmt.Errorf("failed to clean up Redis keys for run '%d': %v", runID, err)
		}

		fmt.Printf("Workflow '%d' completed and Redis keys cleaned up.\n", workflowID)
	}

	return nil
}

// CreateWorkflow adds a new workflow
func (w *WorkflowService) CreateWorkflow(workflow *models.Workflow) error {
	// Check if a workflow with the same name already exists
	exists, err := w.repo.IsWorkflowNameExists(workflow.Name, 0)
	if err != nil {
		return fmt.Errorf("failed to check for duplicate workflow name: %v", err)
	}
	if exists {
		return fmt.Errorf("a workflow with the name '%s' already exists", workflow.Name)
	}

	// Proceed with creating the workflow
	return w.repo.CreateWorkflow(workflow)
}

// UpdateWorkflow updates an existing workflow
func (w *WorkflowService) UpdateWorkflow(id uint, updatedWorkflow *models.Workflow) error {
	// Check if a workflow with the same name already exists (excluding the current workflow)
	exists, err := w.repo.IsWorkflowNameExists(updatedWorkflow.Name, id)
	if err != nil {
		return fmt.Errorf("failed to check for duplicate workflow name: %v", err)
	}
	if exists {
		return fmt.Errorf("a workflow with the name '%s' already exists", updatedWorkflow.Name)
	}

	// Proceed with updating the workflow
	return w.repo.UpdateWorkflow(id, updatedWorkflow)
}

// DeleteWorkflow deletes a workflow by ID
func (w *WorkflowService) DeleteWorkflow(id uint) error {
	return w.repo.DeleteWorkflow(id)
}

// GetWorkflowByID gets workflow details by ID
func (w *WorkflowService) GetWorkflowByID(id uint) (*models.Workflow, error) {
	return w.repo.GetWorkflowByID(id)
}

func (w *WorkflowService) ListWorkflows() ([]models.WorkflowSummary, error) {
	workflows, err := w.repo.GetAllWorkflows()
	if err != nil {
		return nil, err
	}

	// Map data to WorkflowSummary
	var summaries []models.WorkflowSummary
	for _, workflow := range workflows {
		summaries = append(summaries, models.WorkflowSummary{
			ID:          workflow.ID,
			Name:        workflow.Name,
			Description: workflow.Description,
			YAMLContent: workflow.YAMLContent,
			UpdatedAt:   workflow.UpdatedAt,
		})
	}

	return summaries, nil
}
