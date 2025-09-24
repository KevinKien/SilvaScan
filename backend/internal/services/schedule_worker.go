package services

import (
	"log"
	"time"
)

func (s *ScheduleService) StartScheduleWorker() {
	ticker := time.NewTicker(1 * time.Minute)
	for range ticker.C {
		schedules, err := s.GetPendingSchedules()
		if err != nil {
			log.Println("Error fetching pending schedules:", err)
			continue
		}

		for _, schedule := range schedules {
			log.Printf("Executing schedule ID: %d\n", schedule.ID)
			err := s.UpdateScheduleStatus(schedule.ID, "running") // schedule.ID is now uint
			if err != nil {
				log.Printf("Failed to update schedule status: %v", err)
				continue
			}

			// Trigger workflow execution and update status after completion
			log.Printf("Workflow for schedule ID %d started\n", schedule.ID)
		}
	}
}
