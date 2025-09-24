package repositories

import (
	"asmbackend/internal/models"

	"gorm.io/gorm"
)

type ScheduleRepo struct {
	db *gorm.DB
}

func NewScheduleRepo(db *gorm.DB) *ScheduleRepo {
	return &ScheduleRepo{db: db}
}

func (r *ScheduleRepo) CreateSchedule(schedule *models.Schedule) error {
	return r.db.Create(schedule).Error
}

func (r *ScheduleRepo) GetPendingSchedules() ([]models.Schedule, error) {
	var schedules []models.Schedule
	err := r.db.Where("status = ? AND schedule_time <= NOW()", "scheduled").Find(&schedules).Error
	return schedules, err
}

func (r *ScheduleRepo) UpdateSchedule(scheduleID uint, scheduleTime, repeatInterval string) error { // Changed to uint
	return r.db.Model(&models.Schedule{}).Where("id = ?", scheduleID).Updates(map[string]interface{}{
		"schedule_time":   scheduleTime,
		"repeat_interval": repeatInterval,
	}).Error
}

// Thêm hàm UpdateScheduleStatus
func (r *ScheduleRepo) UpdateScheduleStatus(scheduleID uint, status string) error { // Changed to uint
	return r.db.Model(&models.Schedule{}).Where("id = ?", scheduleID).Update("status", status).Error
}

func (r *ScheduleRepo) DeleteSchedule(scheduleID uint) error { // Changed to uint
	return r.db.Delete(&models.Schedule{}, scheduleID).Error
}
