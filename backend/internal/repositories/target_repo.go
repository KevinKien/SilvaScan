package repositories

import (
	"asmbackend/internal/models"
	"errors"

	"gorm.io/gorm"
)

type TargetRepository struct {
	DB *gorm.DB
}

func NewTargetRepository(db *gorm.DB) *TargetRepository {
	return &TargetRepository{DB: db}
}

func (r *TargetRepository) Create(target *models.Target) error {
	return r.DB.Create(target).Error
}

func (r *TargetRepository) Update(target *models.Target) error {
	return r.DB.Save(target).Error
}

func (r *TargetRepository) GetByID(id uint) (*models.Target, error) { // Changed to uint
	var target models.Target
	if err := r.DB.First(&target, id).Error; err != nil {
		return nil, err
	}
	return &target, nil
}

func (r *TargetRepository) GetAll() ([]models.Target, error) {
	var targets []models.Target
	if err := r.DB.Find(&targets).Error; err != nil {
		return nil, err
	}
	return targets, nil
}

func (r *TargetRepository) DeleteTarget(id uint) error { // Changed to uint
	return r.DB.Delete(&models.Target{}, id).Error
}

func (r *TargetRepository) GetByValue(targetValue string) (*models.Target, error) {
	var target models.Target
	if err := r.DB.Where("target_value = ?", targetValue).First(&target).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Không tìm thấy target
		}
		return nil, err // Lỗi khác
	}
	return &target, nil
}

// CheckSubdomainExists checks if a subdomain already exists for the given target
func (r *TargetRepository) CheckSubdomainExists(targetID uint, subdomain string) (bool, error) { // Changed to uint
	var count int64
	err := r.DB.Table("subdomains").
		Where("target_id = ? AND subdomain = ?", targetID, subdomain).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// CreateSubdomain creates a new subdomain record
func (r *TargetRepository) CreateSubdomain(subdomain *models.Subdomain) error {
	return r.DB.Create(subdomain).Error
}
