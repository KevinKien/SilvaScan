package repositories

import (
	"asmbackend/internal/models"
	"database/sql"

	"gorm.io/gorm"
)

type RunRepository interface {
	CreateRun(run *models.Run) error
	GetRunsByTarget(targetID uint) ([]models.Run, error) // Changed to uint
	GetRunByID(id uint) (*models.Run, error)             // Changed to uint
	UpdateRunStatus(id uint, status string) error        // Changed to uint
	GetWorkflowRunByID(runID uint) (*models.Run, error)  // Changed to uint
	GetAllRuns() ([]models.Run, error)
	GetAllRunsWithPagination(limit int, offset int) ([]models.Run, int64, error)
	DeleteRunbyID(id uint) error                                                              // Changed to uint
	GetScanPortResults(runID uint, subdomain string) ([]map[string]interface{}, error)        // Changed to uint
	GetScanDirsearchResults(runID uint, subdomain string) ([]map[string]interface{}, error)   // Changed to uint
	GetScanFingerprintResults(runID uint, subdomain string) ([]map[string]interface{}, error) // Changed to uint
	GetSubdomainsByTarget(targetID uint) ([]models.Subdomain, error)                          // Changed to uint
	GetTargetByID(targetID uint) (*models.Target, error)                                      // Changed to uint
	GetMatchingSubdomain(targetID uint, targetValue string) (*models.Subdomain, error)        // Changed to uint
	GetScanNucleiResults(runID uint, subdomain string) ([]map[string]interface{}, error)      // Changed to uint
}

type runRepository struct {
	db *gorm.DB
}

func NewRunRepository(db *gorm.DB) RunRepository {
	return &runRepository{db: db}
}

// Update all method signatures to use uint
func (r *runRepository) CreateRun(run *models.Run) error {
	if run.CompletedAt == nil {
		run.CompletedAt = nil
	}
	return r.db.Create(run).Error
}

func (r *runRepository) UpdateRunStatus(runID uint, status string) error {
	return r.db.Model(&models.Run{}).Where("id = ?", runID).Update("status", status).Error
}

func (r *runRepository) GetRunsByTarget(targetID uint) ([]models.Run, error) {
	var runs []models.Run
	err := r.db.Where("target_id = ?", targetID).Preload("Target").Preload("Workflow").Find(&runs).Error
	return runs, err
}

func (r *runRepository) GetRunByID(id uint) (*models.Run, error) {
	var run models.Run
	err := r.db.Preload("Target").Preload("Workflow").First(&run, id).Error
	if err != nil {
		return nil, err
	}
	return &run, nil
}

func (r *runRepository) GetWorkflowRunByID(runID uint) (*models.Run, error) {
	var run models.Run
	if err := r.db.Where("id = ?", runID).First(&run).Error; err != nil {
		return nil, err
	}
	return &run, nil
}

func (r *runRepository) GetAllRuns() ([]models.Run, error) {
	var runs []models.Run
	if err := r.db.Preload("Target").Preload("Workflow").Find(&runs).Error; err != nil {
		return nil, err
	}
	return runs, nil
}

func (r *runRepository) GetAllRunsWithPagination(limit int, offset int) ([]models.Run, int64, error) {
	var runs []models.Run
	var totalCount int64

	if err := r.db.Model(&models.Run{}).Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	query := r.db.Preload("Target").Preload("Workflow").Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&runs).Error; err != nil {
		return nil, 0, err
	}

	return runs, totalCount, nil
}

func (r *runRepository) DeleteRunbyID(id uint) error {
	return r.db.Delete(&models.Run{}, id).Error
}

func (r *runRepository) GetScanPortResults(runID uint, subdomain string) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	rows, err := r.db.Raw(`
        SELECT ports.port, ports.service_name, ports.version, ports.status
        FROM ports
        JOIN subdomains ON subdomains.id = ports.subdomain_id
        WHERE ports.run_id = ? AND subdomains.subdomain = ?
    `, runID, subdomain).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var port int
		var serviceName, version, status string
		if err := rows.Scan(&port, &serviceName, &version, &status); err != nil {
			return nil, err
		}
		results = append(results, map[string]interface{}{
			"port":         port,
			"service_name": serviceName,
			"version":      version,
			"status":       status,
		})
	}

	return results, nil
}

func (r *runRepository) GetScanDirsearchResults(runID uint, subdomain string) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	rows, err := r.db.Raw(`
        SELECT dirsearch_results.path, dirsearch_results.status_code
        FROM dirsearch_results
        JOIN subdomains ON subdomains.id = dirsearch_results.subdomain_id
        WHERE dirsearch_results.run_id = ? AND subdomains.subdomain = ?
    `, runID, subdomain).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var path string
		var statusCode int
		if err := rows.Scan(&path, &statusCode); err != nil {
			return nil, err
		}
		results = append(results, map[string]interface{}{
			"path":        path,
			"status_code": statusCode,
		})
	}

	return results, nil
}

func (r *runRepository) GetScanFingerprintResults(runID uint, subdomain string) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	rows, err := r.db.Raw(`
        SELECT fingerprint_results.category, fingerprint_results.application, 
               fingerprint_results.version, fingerprint_results.title, 
               fingerprint_results.matched_at
        FROM fingerprint_results
        JOIN subdomains ON subdomains.id = fingerprint_results.subdomain_id
        WHERE fingerprint_results.run_id = ? AND subdomains.subdomain = ?
    `, runID, subdomain).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var category, application, version, title, matchedAt sql.NullString

		if err := rows.Scan(&category, &application, &version, &title, &matchedAt); err != nil {
			return nil, err
		}

		results = append(results, map[string]interface{}{
			"category":    nullableToString(category),
			"application": nullableToString(application),
			"version":     nullableToString(version),
			"title":       nullableToString(title),
			"matched_at":  nullableToString(matchedAt),
		})
	}

	return results, nil
}

func nullableToString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func (r *runRepository) GetSubdomainsByTarget(targetID uint) ([]models.Subdomain, error) {
	var subdomains []models.Subdomain
	err := r.db.Where("target_id = ?", targetID).Find(&subdomains).Error
	if err != nil {
		return nil, err
	}
	return subdomains, nil
}

func (r *runRepository) GetTargetByID(targetID uint) (*models.Target, error) {
	var target models.Target
	err := r.db.First(&target, targetID).Error
	if err != nil {
		return nil, err
	}
	return &target, nil
}

func (r *runRepository) GetMatchingSubdomain(targetID uint, targetValue string) (*models.Subdomain, error) {
	var subdomain models.Subdomain
	err := r.db.Where("target_id = ? AND subdomain = ?", targetID, targetValue).First(&subdomain).Error
	if err != nil {
		return nil, err
	}
	return &subdomain, nil
}

func (r *runRepository) GetScanNucleiResults(runID uint, subdomain string) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	rows, err := r.db.Raw(`
        SELECT nuclei_results.template_id, nuclei_results.vulnerability_name, 
               nuclei_results.description, nuclei_results.severity, nuclei_results.tags,
               nuclei_results.authors, nuclei_results.host, nuclei_results.matched_at,
               nuclei_results.extracted_results, nuclei_results.cve_ids, nuclei_results.cwe_ids,
               nuclei_results.cvss_score, nuclei_results.ip_address, nuclei_results.created_at
        FROM nuclei_results
        JOIN subdomains ON subdomains.id = nuclei_results.subdomain_id
        WHERE nuclei_results.run_id = ? AND subdomains.subdomain = ?
        ORDER BY nuclei_results.created_at DESC
    `, runID, subdomain).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var templateID, vulnerabilityName, description, severity, tags sql.NullString
		var authors, host, matchedAt, extractedResults, cveIDs, cweIDs sql.NullString
		var cvssScore sql.NullFloat64
		var ipAddress, createdAt sql.NullString

		if err := rows.Scan(&templateID, &vulnerabilityName, &description, &severity, &tags,
			&authors, &host, &matchedAt, &extractedResults, &cveIDs, &cweIDs,
			&cvssScore, &ipAddress, &createdAt); err != nil {
			return nil, err
		}

		result := map[string]interface{}{
			"template_id":        nullableToString(templateID),
			"vulnerability_name": nullableToString(vulnerabilityName),
			"description":        nullableToString(description),
			"severity":           nullableToString(severity),
			"tags":               nullableToString(tags),
			"authors":            nullableToString(authors),
			"host":               nullableToString(host),
			"matched_at":         nullableToString(matchedAt),
			"extracted_results":  nullableToString(extractedResults),
			"cve_ids":            nullableToString(cveIDs),
			"cwe_ids":            nullableToString(cweIDs),
			"ip_address":         nullableToString(ipAddress),
			"created_at":         nullableToString(createdAt),
		}

		if cvssScore.Valid {
			result["cvss_score"] = cvssScore.Float64
		} else {
			result["cvss_score"] = nil
		}

		results = append(results, result)
	}

	return results, nil
}
