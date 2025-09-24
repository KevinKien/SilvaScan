// backend/internal/models/migrate.go
package models

import (
	"asmbackend/internal/utils"
	"errors"
	"log"

	"gorm.io/gorm"
)

// DropForeignKeys xóa tất cả foreign keys trước khi migration
func DropForeignKeys(db *gorm.DB) error {
	log.Println("Dropping existing foreign key constraints...")

	// List of all possible foreign key constraints to drop
	foreignKeys := []struct {
		table      string
		constraint string
	}{
		// Runs table
		{"runs", "fk_runs_target"},
		{"runs", "fk_runs_workflow"},
		{"runs", "runs_ibfk_1"},
		{"runs", "runs_ibfk_2"},

		// Schedules table
		{"schedules", "fk_schedules_target"},
		{"schedules", "fk_schedules_workflow"},
		{"schedules", "schedules_ibfk_1"},
		{"schedules", "schedules_ibfk_2"},

		// Subdomains table
		{"subdomains", "fk_subdomains_target"},
		{"subdomains", "subdomains_ibfk_1"},

		// Ports table
		{"ports", "fk_ports_target"},
		{"ports", "fk_ports_subdomain"},
		{"ports", "fk_ports_run"},
		{"ports", "ports_ibfk_1"},
		{"ports", "ports_ibfk_2"},
		{"ports", "ports_ibfk_3"},

		// Dirsearch results table
		{"dirsearch_results", "fk_dirsearch_results_target"},
		{"dirsearch_results", "fk_dirsearch_results_subdomain"},
		{"dirsearch_results", "fk_dirsearch_results_run"},
		{"dirsearch_results", "dirsearch_results_ibfk_1"},
		{"dirsearch_results", "dirsearch_results_ibfk_2"},
		{"dirsearch_results", "dirsearch_results_ibfk_3"},

		// Fingerprint results table
		{"fingerprint_results", "fk_fingerprint_results_target"},
		{"fingerprint_results", "fk_fingerprint_results_subdomain"},
		{"fingerprint_results", "fk_fingerprint_results_run"},
		{"fingerprint_results", "fingerprint_results_ibfk_1"},
		{"fingerprint_results", "fingerprint_results_ibfk_2"},
		{"fingerprint_results", "fingerprint_results_ibfk_3"},

		// Nuclei results table
		{"nuclei_results", "fk_nuclei_results_target"},
		{"nuclei_results", "fk_nuclei_results_subdomain"},
		{"nuclei_results", "fk_nuclei_results_run"},
		{"nuclei_results", "nuclei_results_ibfk_1"},
		{"nuclei_results", "nuclei_results_ibfk_2"},
		{"nuclei_results", "nuclei_results_ibfk_3"},

		// JSFinder results table
		{"jsfinder_results", "fk_jsfinder_results_target"},
		{"jsfinder_results", "fk_jsfinder_results_subdomain"},
		{"jsfinder_results", "fk_jsfinder_results_run"},
		{"jsfinder_results", "jsfinder_results_ibfk_1"},
		{"jsfinder_results", "jsfinder_results_ibfk_2"},
		{"jsfinder_results", "jsfinder_results_ibfk_3"},
	}

	for _, fk := range foreignKeys {
		// Try to drop foreign key constraint - ignore errors if not exists
		sql := "ALTER TABLE " + fk.table + " DROP FOREIGN KEY " + fk.constraint
		db.Exec(sql)
	}

	log.Println("Foreign key constraints cleanup completed")
	return nil
}

// AutoMigrate tự động tạo các bảng từ struct models
func AutoMigrate(db *gorm.DB) error {
	log.Println("Starting database migration...")

	// First, drop foreign keys to avoid conflicts
	DropForeignKeys(db)

	// Migrate all tables in correct order (base tables first)
	err := db.AutoMigrate(
		// Base tables first
		&User{},
		&Target{},
		&Workflow{},

		// Tables with foreign keys
		&Subdomain{},
		&Run{},
		&Schedule{},

		// Result tables (depend on above tables)
		&Port{},
		&DirsearchResult{},
		&FingerprintResult{},
		&NucleiResult{},
		&JSFinderResult{},
	)

	if err != nil {
		log.Printf("Migration failed: %v", err)
		return err
	}

	log.Println("Database migration completed successfully")
	log.Printf("Total tables created/updated: %d", 11)
	return nil
}

// CreateDefaultAdmin tạo tài khoản admin mặc định nếu chưa tồn tại
func CreateDefaultAdmin(db *gorm.DB) error {
	log.Println("Checking for default admin account...")

	// Kiểm tra xem đã có admin chưa
	var adminCount int64
	err := db.Model(&User{}).Where("role = ?", "admin").Count(&adminCount).Error
	if err != nil {
		log.Printf("Error checking admin count: %v", err)
		return err
	}

	// Nếu đã có admin thì bỏ qua
	if adminCount > 0 {
		log.Println("Admin account already exists, skipping creation")
		return nil
	}

	// Hash password cho admin
	hashedPassword, err := utils.HashPassword("admin")
	if err != nil {
		log.Printf("Error hashing admin password: %v", err)
		return err
	}

	// Tạo admin account
	admin := User{
		Username: "admin",
		Password: hashedPassword,
		Role:     "admin",
	}

	err = db.Create(&admin).Error
	if err != nil {
		log.Printf("Error creating admin account: %v", err)
		return err
	}

	log.Println("Default admin account created successfully (username: admin, password: admin)")
	return nil
}

// CreateDefaultWorkflows tạo một số workflow mẫu
func CreateDefaultWorkflows(db *gorm.DB) error {
	log.Println("Checking for default workflows...")

	// Kiểm tra xem đã có workflow nào chưa
	var workflowCount int64
	err := db.Model(&Workflow{}).Count(&workflowCount).Error
	if err != nil {
		log.Printf("Error checking workflow count: %v", err)
		return err
	}

	// Nếu đã có workflow thì bỏ qua
	if workflowCount > 0 {
		log.Println("Workflows already exist, skipping creation")
		return nil
	}

	// Tạo basic scan workflow
	basicScanYAML := `settings:
  mode: "full"
  parallel_execution: false

steps:
  - id: step_1
    name: "Scan Subdomain"
    type: activity
    activity_name: scan_subdomain
  - id: step_2
    name: "Scan Port"
    type: child_activity
    activity_name: scan_port
  - id: step_3
    name: "Directory Search"
    type: child_activity
    activity_name: scan_dirsearch
  - id: step_4
    name: "Fingerprint Scan"
    type: child_activity
    activity_name: scan_fingerprint
  - id: step_5
    name: "Nuclei Scan"
    type: child_activity
    activity_name: scan_nuclei`

	basicWorkflow := Workflow{
		Name:        "Basic Security Scan",
		Description: "A comprehensive security scan including subdomain enumeration, port scanning, directory search, fingerprinting, and vulnerability detection",
		YAMLContent: basicScanYAML,
	}

	// Tạo quick scan workflow
	quickScanYAML := `settings:
  mode: "single"
  parallel_execution: true

steps:
  - id: step_1
    name: "Quick Port Scan"
    type: activity
    activity_name: scan_port
    mode: "single"
  - id: step_2
    name: "Basic Fingerprint"
    type: child_activity
    activity_name: scan_fingerprint
    mode: "single"`

	quickWorkflow := Workflow{
		Name:        "Quick Scan",
		Description: "A fast scan for single targets with port scanning and basic fingerprinting",
		YAMLContent: quickScanYAML,
	}

	// Tạo deep scan workflow
	deepScanYAML := `settings:
  mode: "full"
  parallel_execution: true

steps:
  - id: step_1
    name: "Comprehensive Subdomain Scan"
    type: activity
    activity_name: scan_subdomain
  - id: step_2
    name: "Full Port Scan"
    type: child_activity
    activity_name: scan_port
  - id: step_3
    name: "Directory Enumeration"
    type: child_activity
    activity_name: scan_dirsearch
  - id: step_4
    name: "Technology Fingerprinting"
    type: child_activity
    activity_name: scan_fingerprint
  - id: step_5
    name: "Vulnerability Assessment"
    type: child_activity
    activity_name: scan_nuclei`

	deepWorkflow := Workflow{
		Name:        "Deep Security Assessment",
		Description: "A thorough security assessment with parallel execution for faster results",
		YAMLContent: deepScanYAML,
	}

	// Insert workflows
	workflows := []Workflow{basicWorkflow, quickWorkflow, deepWorkflow}

	for _, workflow := range workflows {
		err = db.Create(&workflow).Error
		if err != nil {
			log.Printf("Error creating workflow '%s': %v", workflow.Name, err)
			return err
		}
		log.Printf("Created default workflow: %s", workflow.Name)
	}

	log.Println("Default workflows created successfully")
	return nil
}

// InitializeDatabase khởi tạo hoàn chỉnh database
func InitializeDatabase(db *gorm.DB) error {
	log.Println("Initializing database...")

	// 1. Chạy migration
	if err := AutoMigrate(db); err != nil {
		return errors.New("failed to migrate database: " + err.Error())
	}

	// 2. Tạo admin account
	if err := CreateDefaultAdmin(db); err != nil {
		return errors.New("failed to create default admin: " + err.Error())
	}

	// 3. Tạo default workflows
	if err := CreateDefaultWorkflows(db); err != nil {
		return errors.New("failed to create default workflows: " + err.Error())
	}

	log.Println("Database initialization completed successfully")
	return nil
}
