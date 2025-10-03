package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort  string
	APIBaseURL  string
	Timeout     time.Duration
	LogFilePath string
}

func Load() *Config {

	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using default values")
	}

	timeoutStr := getEnv("REQUEST_TIMEOUT", "5s")
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		timeout = 5 * time.Second
		log.Printf("Invalid timeout format, using default: %v", timeout)
	}

	return &Config{
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		APIBaseURL:  getEnv("API_BASE_URL", "https://latest.currency-api.pages.dev/v1/currencies"),
		Timeout:     timeout,
		LogFilePath: getEnv("LOG_FILE_PATH", "server.log"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
