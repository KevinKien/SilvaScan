package services

import (
	"asmbackend/internal/models"
	"asmbackend/internal/repositories"
	"asmbackend/internal/utils"
	"errors"
)

type TargetService struct {
	repo *repositories.TargetRepository
}

func NewTargetService(repo *repositories.TargetRepository) *TargetService {
	return &TargetService{repo: repo}
}

func (s *TargetService) AddTarget(targetValue string) (*models.Target, error) {
	// Check if targetValue already exists
	existingTarget, err := s.repo.GetByValue(targetValue)
	if err == nil && existingTarget != nil {
		return nil, errors.New("target value already exists")
	}

	var targetType string
	if utils.IsDomain(targetValue) {
		targetType = "domain"
	} else if utils.IsIP(targetValue) {
		// Check if it's a single IP (not a range or CIDR)
		if !utils.IsSingleIP(targetValue) {
			return nil, errors.New("IP ranges and CIDR notation are not supported. Please use single IP addresses only")
		}
		targetType = "ip"
	} else {
		return nil, errors.New("invalid target value")
	}

	target := &models.Target{
		TargetType:  targetType,
		TargetValue: targetValue,
	}

	if err := s.repo.Create(target); err != nil {
		return nil, err
	}

	// If target is a single IP, add it to subdomains table
	if targetType == "ip" {
		if err := s.addToSubdomains(target); err != nil {
			// Log the error but don't fail the target creation
			// log.Printf("Failed to add IP target to subdomains: %v", err)
		}
	}

	return target, nil
}

// addToSubdomains adds an IP target to the subdomains table
func (s *TargetService) addToSubdomains(target *models.Target) error {
	// Check if subdomain already exists
	subdomainExists, err := s.repo.CheckSubdomainExists(target.ID, target.TargetValue)
	if err != nil {
		return err
	}

	if subdomainExists {
		// Already exists, no need to add again
		return nil
	}

	// Create subdomain record for the IP
	subdomain := &models.Subdomain{
		TargetID:   target.ID, // Both are uint now
		Subdomain:  target.TargetValue,
		StatusCode: 0,
		HasHTTPS:   false,
		CertExpiry: "",
		SSLVersion: "",
	}

	return s.repo.CreateSubdomain(subdomain)
}

func (s *TargetService) UpdateTarget(id uint, targetValue string) (*models.Target, error) { // Changed to uint
	// Check if targetValue already exists and is not the current target
	existingTarget, err := s.repo.GetByValue(targetValue)
	if err == nil && existingTarget != nil && existingTarget.ID != id {
		return nil, errors.New("target value already exists")
	}

	var targetType string
	if utils.IsDomain(targetValue) {
		targetType = "domain"
	} else if utils.IsIP(targetValue) {
		targetType = "ip"
	} else {
		return nil, errors.New("invalid target value")
	}

	target, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	target.TargetValue = targetValue
	target.TargetType = targetType

	if err := s.repo.Update(target); err != nil {
		return nil, err
	}

	return target, nil
}

func (s *TargetService) GetAllTargets() ([]models.Target, error) {
	return s.repo.GetAll()
}

func (s *TargetService) DeleteTarget(id uint) error { // Changed to uint
	return s.repo.DeleteTarget(id)
}
