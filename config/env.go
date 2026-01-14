package config

import (
	"os"

	"github.com/joho/godotenv"
)

type EmailSender struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type Config struct {
	AirByteBaseURL            string
	AirByteClientSecret       string
	AirByteWorkspaceID        string
	AirByteClientID           string
	ServerPort                string
	DBHost                    string
	DBPort                    string
	DBName                    string
	DBUser                    string
	DBPassword                string
	AllowedOrigins            string
	Environment               string
	Version                   string
	ErrorReportChannelWebhook string
}

func NewConfig() *Config {
	return &Config{}
}

// LoadConfig loads and validates environment variables, returning any errors encountered
func (c *Config) LoadConfig() error {
	_ = godotenv.Load()

	// Load environment variables
	c.AirByteBaseURL = getEnv("AIRBYTE_BASE_URL", "")
	c.AirByteClientID = getEnv("AIRBYTE_CLIENT_ID", "")
	c.AirByteClientSecret = getEnv("AIRBYTE_CLIENT_SECRET", "")
	c.AirByteWorkspaceID = getEnv("AIRBYTE_WORKSPACE_ID", "")
	c.ServerPort = getEnv("SERVER_PORT", "")
	c.DBHost = getEnv("DB_HOST", "")
	c.DBName = getEnv("DB_NAME", "")
	c.DBUser = getEnv("DB_USER", "")
	c.DBPassword = getEnv("DB_PASSWORD", "")
	c.DBPort = getEnv("DB_PORT", "5432")
	c.AllowedOrigins = getEnv("ALLOWED_ORIGINS", "*")
	c.Environment = getEnv("ENVIRONMENT", "local")
	c.Version = getEnv("VERSION", "1")
	c.ErrorReportChannelWebhook = getEnv("ERROR_REPORT_CHANNEL_WEBHOOK", "")

	return nil
}

// getEnv retrieves the value of the environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return defaultValue
	}
	return value
}

// mustGetEnv retrieves the value of the environment variable or returns an error if not set
func mustGetEnv(key string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		panic("required environment variable not set: " + key)
	}
	return value
}

// func getEnvAsSlice(key, defaultValue string) []string {
// 	value, exists := os.LookupEnv(key)
// 	if !exists || value == "" {
// 		return strings.Split(defaultValue, ",")
// 	}
// 	return strings.Split(value, ",")
// }
