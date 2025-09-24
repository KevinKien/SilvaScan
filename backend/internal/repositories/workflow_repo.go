package repositories

import (
	"asmbackend/internal/models"

	"gorm.io/gorm"
)

// Interface WorkflowRepository
type WorkflowRepository interface {
	GetWorkflowByID(id uint) (*models.Workflow, error) // Changed to uint
	CreateWorkflow(workflow *models.Workflow) error
	UpdateWorkflow(id uint, updatedWorkflow *models.Workflow) error // Changed to uint
	DeleteWorkflow(id uint) error                                   // Changed to uint
	GetAllWorkflows() ([]models.Workflow, error)
	IsWorkflowNameExists(name string, excludeID uint) (bool, error) // Changed to uint
}

// Struct workflowRepository implements the interface
type workflowRepository struct {
	db *gorm.DB
}

// Hàm tạo mới repository, trả về interface
func NewWorkflowRepository(db *gorm.DB) WorkflowRepository {
	return &workflowRepository{db: db}
}

func (r *workflowRepository) GetWorkflowByID(id uint) (*models.Workflow, error) {
	var workflow models.Workflow
	err := r.db.First(&workflow, id).Error
	if err != nil {
		return nil, err
	}
	return &workflow, nil
}

func (r *workflowRepository) CreateWorkflow(workflow *models.Workflow) error {
	return r.db.Create(workflow).Error
}

func (r *workflowRepository) UpdateWorkflow(id uint, updatedWorkflow *models.Workflow) error {
	return r.db.Model(&models.Workflow{}).
		Where("id = ?", id).
		Select("name", "description", "yaml_content").
		Updates(updatedWorkflow).Error
}

func (r *workflowRepository) DeleteWorkflow(id uint) error {
	return r.db.Delete(&models.Workflow{}, id).Error
}

func (r *workflowRepository) GetAllWorkflows() ([]models.Workflow, error) {
	var workflows []models.Workflow
	if err := r.db.Find(&workflows).Error; err != nil {
		return nil, err
	}
	return workflows, nil
}

func (r *workflowRepository) IsWorkflowNameExists(name string, excludeID uint) (bool, error) {
	var count int64
	query := r.db.Model(&models.Workflow{}).Where("name = ?", name)
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}
	err := query.Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
