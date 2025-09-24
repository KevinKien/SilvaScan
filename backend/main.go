package main

import (
	"asmbackend/internal/models"
	"asmbackend/internal/repositories"
	"asmbackend/internal/services"
	"asmbackend/internal/utils"
	"fmt"
	"log"
	"net/http"

	"github.com/go-redis/redis/v8"

	"asmbackend/config"
	"asmbackend/internal/middlewares"
	"asmbackend/internal/routes"

	"github.com/gin-gonic/gin"
	//"github.com/go-redis/redis/v8"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	utils.InitRedis(cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.Password, cfg.Redis.DB)

	// Initialize JWT với SecretKey và TokenDuration từ cấu hình
	utils.InitJWT(cfg.JWT.SecretKey, cfg.JWT.TokenDuration)

	// Initialize MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Name,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Error connecting to MySQL: %v", err)
	}

	// Run automatic migration and setup
	log.Println("=== Starting Database Initialization ===")
	err = models.InitializeDatabase(db)
	if err != nil {
		log.Fatalf("Error initializing database: %v", err)
	}
	log.Println("=== Database Initialization Completed ===")

	// Run migrations
	//err = models.Migrate(db)
	//if err != nil {
	//	log.Fatalf("Error running migrations: %v", err)
	//}

	// Initialize Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// Initialize Gin router
	r := gin.Default()

	// Middleware
	r.Use(middlewares.CORS(cfg.Server.AllowedOrigins))
	r.Use(middlewares.Logger())

	// Initialize Repositories
	runRepo := repositories.NewRunRepository(db)
	workflowRepo := repositories.NewWorkflowRepository(db) // Khởi tạo WorkflowRepository

	// Initialize Services
	runService := services.NewRunService(runRepo, workflowRepo, cfg, rdb)

	// Routes
	api := r.Group("/api/v1")
	routes.AuthRoutes(api, db)
	routes.UserRoutes(api, db)
	routes.TargetRoutes(api, db)
	routes.RunRoutes(api, runService) // Truyền cả runRepo và workflowRepo
	routes.ScheduleRoutes(api, db)
	routes.WorkflowRoutes(api, db, cfg)

	// Start the server
	srv := &http.Server{
		Addr:           ":" + cfg.Server.Port,
		Handler:        r,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		MaxHeaderBytes: 1 << 20,
	}

	log.Printf("Server running on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}

	log.Printf("=== Server Starting ===")
	log.Printf("Server running on http://localhost:%s", cfg.Server.Port)
	log.Printf("Health check: http://localhost:%s/health", cfg.Server.Port)
	log.Printf("Default admin credentials: username=admin, password=admin")
	log.Printf("=====================")
}
