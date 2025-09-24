package config

import (
	"log"
	"time"

	"github.com/spf13/viper"
)

// Config struct lưu trữ tất cả các cấu hình cần thiết
type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	Redis      RedisConfig
	JWT        JWTConfig
	Workflow   WorkflowConfig
	Activities map[string]string `mapstructure:"activities"` // Hoạt động với endpoint tương ứng
	APIKey     APIKeyConfig
}

// ServerConfig chứa cấu hình của server
type ServerConfig struct {
	Port           string
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	AllowedOrigins []string
}

// DatabaseConfig chứa cấu hình của database MySQL
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// RedisConfig chứa cấu hình của Redis
type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

// JWTConfig chứa cấu hình JWT
type JWTConfig struct {
	SecretKey     string
	TokenDuration time.Duration
}

type WorkflowConfig struct {
	FileDirectory string
}

type APIKeyConfig struct {
	APIKey string
}

// LoadConfig tải cấu hình từ file, biến môi trường hoặc giá trị mặc định
func LoadConfig() *Config {
	viper.SetConfigName("config")   // Tên file config (không cần đuôi)
	viper.SetConfigType("yaml")     // Định dạng file config
	viper.AddConfigPath(".")        // Đường dẫn tới file config
	viper.AddConfigPath("./config") // Dự phòng: thư mục config
	viper.SetDefault("workflow.file_directory", "workflows")

	// Đọc file cấu hình
	err := viper.ReadInConfig()
	if err != nil {
		log.Printf("Không tìm thấy file config, sử dụng biến môi trường. Lỗi: %v", err)
	}

	// Đọc giá trị từ môi trường
	viper.AutomaticEnv()

	// Ánh xạ các giá trị vào struct Config
	var config Config
	err = viper.Unmarshal(&config)
	if err != nil {
		log.Fatalf("Không thể ánh xạ cấu hình: %v", err)
	}

	return &config
}
