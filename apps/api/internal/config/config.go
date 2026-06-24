package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Address                   string
	DatabasePath              string
	DeepSeekAPIKey            string
	DeepSeekBaseURL           string
	DeepSeekModel             string
	DeepSeekBatchSize         int
	DeepSeekTimeout           time.Duration
	DeepSeekMinimumConfidence float64
}

func Load() Config {
	address := os.Getenv("API_ADDRESS")
	if address == "" {
		address = ":8080"
	}

	databasePath := os.Getenv("DATABASE_PATH")
	if databasePath == "" {
		databasePath = "./accounting.db"
	}

	return Config{
		Address:                   address,
		DatabasePath:              databasePath,
		DeepSeekAPIKey:            os.Getenv("DEEPSEEK_API_KEY"),
		DeepSeekBaseURL:           envString("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		DeepSeekModel:             envString("DEEPSEEK_MODEL", "deepseek-v4-flash"),
		DeepSeekBatchSize:         envInt("DEEPSEEK_BATCH_SIZE", 20),
		DeepSeekTimeout:           time.Duration(envInt("DEEPSEEK_TIMEOUT_SECONDS", 15)) * time.Second,
		DeepSeekMinimumConfidence: envFloat("DEEPSEEK_MIN_CONFIDENCE", 0.65),
	}
}

func envString(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func envFloat(key string, fallback float64) float64 {
	value, err := strconv.ParseFloat(os.Getenv(key), 64)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
