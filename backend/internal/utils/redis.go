package utils

import (
	"asmbackend/config" // Ensure the Config is imported
	"bytes"
	"context"
	"encoding/json" // Import json package
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/go-redis/redis/v8"
)

var RedisClient *redis.Client
var ctx = context.Background()

func InitRedis(host, port, password string, db int) {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       db,
	})
}

func AddToQueue(queueName string, value string) error {
	return RedisClient.RPush(ctx, queueName, value).Err()
}

func GetFromQueue(queueName string) (string, error) {
	return RedisClient.LPop(ctx, queueName).Result()
}

func UpdateWorkflowState(workflowID string, state string) error {
	return RedisClient.Set(ctx, fmt.Sprintf("workflow:%s", workflowID), state, 0).Err()
}

func GetWorkflowState(workflowID string) (string, error) {
	return RedisClient.Get(ctx, fmt.Sprintf("workflow:%s", workflowID)).Result()
}

func GetNextStep(workflowID string, currentStep string) (string, error) {
	key := fmt.Sprintf("workflow:%s:steps", workflowID)
	steps, err := RedisClient.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return "", err
	}

	for i, step := range steps {
		if step == currentStep && i+1 < len(steps) {
			return steps[i+1], nil
		}
	}
	return "", nil
}

func MarkStepAsCompleted(runID int, activityName string) error {
	key := fmt.Sprintf("run:%d:activity:%s:status", runID, activityName)
	err := RedisClient.Set(ctx, key, "completed", 0).Err()
	if err != nil {
		return fmt.Errorf("failed to mark step '%s' as completed in Redis: %v", activityName, err)
	}
	return nil
}

func MarkChildActivityAsRunning(runID int, activityName string) error {
	key := fmt.Sprintf("run:%d:activity:%s:status", runID, activityName)
	err := RedisClient.Set(ctx, key, "running", 0).Err()
	if err != nil {
		return fmt.Errorf("failed to set status in Redis for child activity '%s': %v", activityName, err)
	}
	return nil
}

func CheckChildActivityStatus(runID int, childActivityName string) (string, error) {
	key := fmt.Sprintf("run:%d:activity:%s:status", runID, childActivityName)
	status, err := RedisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	} else if err != nil {
		return "", fmt.Errorf("failed to get status for activity '%s': %v", childActivityName, err)
	}
	return status, nil
}

func CallAPI(activityName string, targetID, runID int, mode string, cfg *config.Config) error {
	// Fetch the endpoint for the activity
	endpoint, exists := cfg.Activities[activityName]
	if !exists {
		return fmt.Errorf("no endpoint configured for activity: %s", activityName)
	}

	log.Printf("Calling API for activity '%s' at endpoint '%s' with target_id=%d and run_id=%d", activityName, endpoint, targetID, runID)

	payload := map[string]interface{}{
		"target_id": targetID,
		"run_id":    runID,
		"mode":      mode,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to serialize payload for activity '%s': %v", activityName, err)
	}

	resp, err := http.Post(endpoint, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("failed to call API for activity '%s' at '%s': %v", activityName, endpoint, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API call to '%s' returned status %d: %s", endpoint, resp.StatusCode, string(body))
	}

	log.Printf("Successfully executed activity '%s'", activityName)
	return nil
}

func CleanupWorkflowKeys(runID int) error {
	// Pattern to match keys related to the runID
	pattern := fmt.Sprintf("run:%d:*", runID)

	// Find all keys matching the pattern
	keys, err := RedisClient.Keys(ctx, pattern).Result() // Use RedisClient directly
	if err != nil {
		return fmt.Errorf("failed to fetch keys for cleanup: %v", err)
	}

	// Delete all matching keys
	if len(keys) > 0 {
		_, err := RedisClient.Del(ctx, keys...).Result() // Use RedisClient directly
		if err != nil {
			return fmt.Errorf("failed to delete keys: %v", err)
		}
	}

	fmt.Printf("Cleaned up Redis keys for run '%d'\n", runID)
	return nil
}
