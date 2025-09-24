// backend/internal/models/workflow_execution.go
package models

// WorkflowDefinition represents the complete workflow structure
type WorkflowDefinition struct {
	Settings *WorkflowSettings          `yaml:"settings,omitempty"`
	Steps    []map[string]interface{}   `yaml:"steps"`
}

// WorkflowSettings represents global workflow settings
type WorkflowSettings struct {
	Mode              string `yaml:"mode,omitempty"`
	ParallelExecution bool   `yaml:"parallel_execution,omitempty"`
	Timeout           string `yaml:"timeout,omitempty"`
	MaxRetries        int    `yaml:"max_retries,omitempty"`
}

// WorkflowStep represents a single step in the workflow
type WorkflowStep struct {
	ID           string            `yaml:"id"`
	Name         string            `yaml:"name"`
	Type         string            `yaml:"type"`
	ActivityName string            `yaml:"activity_name,omitempty"`
	Mode         string            `yaml:"mode,omitempty"`
	Dependencies []string          `yaml:"dependencies,omitempty"`
	Config       map[string]string `yaml:"config,omitempty"`
	Templates    []string          `yaml:"templates,omitempty"`
}

// GetEffectiveMode returns the effective mode for a step, 
// falling back to workflow default if not specified
func (wd *WorkflowDefinition) GetEffectiveMode(step map[string]interface{}) string {
	// Check step-level mode first
	if stepMode, ok := step["mode"].(string); ok && stepMode != "" {
		return stepMode
	}
	
	// Fall back to workflow settings
	if wd.Settings != nil && wd.Settings.Mode != "" {
		return wd.Settings.Mode
	}
	
	// Default mode
	return "full"
}

// GetParallelExecution returns whether parallel execution is enabled
func (wd *WorkflowDefinition) GetParallelExecution() bool {
	if wd.Settings != nil {
		return wd.Settings.ParallelExecution
	}
	return false
}

// GetChildActivitySteps filters and returns only child_activity steps
func (wd *WorkflowDefinition) GetChildActivitySteps() []map[string]interface{} {
	var childActivitySteps []map[string]interface{}
	
	for _, step := range wd.Steps {
		if stepType, ok := step["type"].(string); ok && stepType == "child_activity" {
			childActivitySteps = append(childActivitySteps, step)
		}
	}
	
	return childActivitySteps
}

// GetActivitySteps filters and returns only activity steps
func (wd *WorkflowDefinition) GetActivitySteps() []map[string]interface{} {
	var activitySteps []map[string]interface{}
	
	for _, step := range wd.Steps {
		if stepType, ok := step["type"].(string); ok && stepType == "activity" {
			activitySteps = append(activitySteps, step)
		}
	}
	
	return activitySteps
}

// GetAllExecutableSteps returns both activity and child_activity steps
func (wd *WorkflowDefinition) GetAllExecutableSteps() []map[string]interface{} {
	var executableSteps []map[string]interface{}
	
	for _, step := range wd.Steps {
		if stepType, ok := step["type"].(string); ok {
			if stepType == "activity" || stepType == "child_activity" {
				executableSteps = append(executableSteps, step)
			}
		}
	}
	
	return executableSteps
}

// IsBackwardCompatible checks if workflow has old format (no settings)
func (wd *WorkflowDefinition) IsBackwardCompatible() bool {
	return wd.Settings == nil
}

// GetWorkflowMode returns the workflow-level mode with fallback
func (wd *WorkflowDefinition) GetWorkflowMode() string {
	if wd.Settings != nil && wd.Settings.Mode != "" {
		return wd.Settings.Mode
	}
	return "full" // Default mode
}