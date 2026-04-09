package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the application
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	MongoDB  MongoConfig
	Minio    MinioConfig
	JWT      JWTConfig
	LogLevel string
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port string
	Host string
}

// DatabaseConfig holds PostgreSQL configuration
type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// MongoConfig holds MongoDB configuration
type MongoConfig struct {
	URI      string
	Database string
}

// MinioConfig holds Minio configuration
type MinioConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	UseSSL          bool
	BucketName      string
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	SecretKey            string
	AccessTokenDuration  int // in minutes
	RefreshTokenDuration int // in hours
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port: getEnvAny([]string{"SERVER_PORT", "APP_PORT"}, "8080"),
			Host: getEnv("SERVER_HOST", "localhost"),
		},
		Database: DatabaseConfig{
			Host:     getEnvAny([]string{"DB_HOST", "POSTGRES_HOST"}, "localhost"),
			Port:     getEnvAsIntAny([]string{"DB_PORT", "POSTGRES_PORT"}, 5432),
			User:     getEnvAny([]string{"DB_USER", "POSTGRES_USER"}, "postgres"),
			Password: getEnvAny([]string{"DB_PASSWORD", "POSTGRES_PASSWORD"}, "postgres"),
			DBName:   getEnvAny([]string{"DB_NAME", "POSTGRES_DB"}, "baimir"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		MongoDB: MongoConfig{
			URI:      getEnvAny([]string{"MONGO_URI", "MONGODB_URI"}, "mongodb://localhost:27017"),
			Database: getEnvAny([]string{"MONGO_DATABASE", "MONGODB_DATABASE"}, "baimir_logs"),
		},
		Minio: MinioConfig{
			Endpoint:        getEnv("MINIO_ENDPOINT", "localhost:9000"),
			AccessKeyID:     getEnv("MINIO_ACCESS_KEY", "minioadmin"),
			SecretAccessKey: getEnv("MINIO_SECRET_KEY", "minioadmin"),
			UseSSL:          getEnvAsBool("MINIO_USE_SSL", false),
			BucketName:      getEnv("MINIO_BUCKET", "baimir-files"),
		},
		JWT: JWTConfig{
			SecretKey:            getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
			AccessTokenDuration:  getEnvAsMinutesAny([]string{"JWT_ACCESS_DURATION", "JWT_ACCESS_EXPIRY"}, 15),
			RefreshTokenDuration: getEnvAsHoursAny([]string{"JWT_REFRESH_DURATION", "JWT_REFRESH_EXPIRY"}, 168),
		},
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	return cfg, nil
}

// DSN returns PostgreSQL connection string
func (d *DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.DBName, d.SSLMode)
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAny(keys []string, defaultValue string) string {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsIntAny(keys []string, defaultValue int) int {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			if intValue, err := strconv.Atoi(value); err == nil {
				return intValue
			}
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvAsMinutesAny(keys []string, defaultValue int) int {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			if parsed, ok := parseDurationToMinutes(value); ok {
				return parsed
			}
		}
	}
	return defaultValue
}

func getEnvAsHoursAny(keys []string, defaultValue int) int {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			if parsed, ok := parseDurationToHours(value); ok {
				return parsed
			}
		}
	}
	return defaultValue
}

func parseDurationToMinutes(value string) (int, bool) {
	if parsed, err := strconv.Atoi(value); err == nil {
		return parsed, true
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, false
	}

	minutes := int(duration / time.Minute)
	if minutes <= 0 {
		return 0, false
	}

	return minutes, true
}

func parseDurationToHours(value string) (int, bool) {
	if parsed, err := strconv.Atoi(value); err == nil {
		return parsed, true
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, false
	}

	hours := int(duration / time.Hour)
	if hours <= 0 {
		return 0, false
	}

	return hours, true
}
