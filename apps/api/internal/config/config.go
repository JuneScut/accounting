package config

import "os"

type Config struct {
	Address      string
	DatabasePath string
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
		Address:      address,
		DatabasePath: databasePath,
	}
}
