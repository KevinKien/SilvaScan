package services

import (
	"asmbackend/internal/models"
	"asmbackend/internal/repositories"
	"fmt"
	"time"
)

type ScheduleService struct {
	repo *repositories.ScheduleRepo
}

func NewScheduleService(repo *repositories.ScheduleRepo) *ScheduleService {
	return &ScheduleService{repo: repo}
}

func (s *ScheduleService) CreateSchedule(targetID, workflowID uint, scheduleTime, repeatInterval string) error { // Changed to uint
	parsedTime, err := time.Parse("2006-01-02T15:04:05", scheduleTime) // Sử dụng định dạng thời gian chuẩn ISO-8601
	if err != nil {
		return fmt.Errorf("invalid schedule time format: %v", err)
	}

	schedule := &models.Schedule{
		TargetID:       targetID,   // Now uint
		WorkflowID:     workflowID, // Now uint
		ScheduleTime:   parsedTime, // Sử dụng giá trị time.Time đã chuyển đổi
		RepeatInterval: repeatInterval,
		Status:         "scheduled",
	}
	return s.repo.CreateSchedule(schedule)
}

func (s *ScheduleService) GetPendingSchedules() ([]models.Schedule, error) {
	return s.repo.GetPendingSchedules()
}

func (s *ScheduleService) UpdateSchedule(scheduleID uint, scheduleTime, repeatInterval string) error { // Changed to uint
	return s.repo.UpdateSchedule(scheduleID, scheduleTime, repeatInterval)
}

func (s *ScheduleService) DeleteSchedule(scheduleID uint) error { // Changed to uint
	return s.repo.DeleteSchedule(scheduleID)
}

func (s *ScheduleService) UpdateScheduleStatus(scheduleID uint, status string) error { // Changed to uint
	return s.repo.UpdateScheduleStatus(scheduleID, status)
}
