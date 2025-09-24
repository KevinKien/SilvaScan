package utils

import (
	"gopkg.in/yaml.v2"
)

func ParseWorkflowYAML(yamlContent string) ([]map[string]string, error) {
	var workflow struct {
		Steps []map[string]string `yaml:"steps"`
	}

	err := yaml.Unmarshal([]byte(yamlContent), &workflow)
	if err != nil {
		return nil, err
	}

	return workflow.Steps, nil
}
