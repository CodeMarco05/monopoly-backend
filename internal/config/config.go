// Package config reads the application settings from the environment.
package config

import (
	"os"
	"path/filepath"
)

// Config holds all runtime settings.
type Config struct {
	Addr         string // ADDR: listen address
	DataDir      string // DATA_DIR: directory for persistent files
	DatabasePath string // DATABASE_PATH: SQLite file, inside DataDir by default
}

// Load reads the configuration. Unset or empty variables use defaults.
func Load() Config {
	dataDir := getEnv("DATA_DIR", "data")
	return Config{
		Addr:         getEnv("ADDR", ":8080"),
		DataDir:      dataDir,
		DatabasePath: getEnv("DATABASE_PATH", filepath.Join(dataDir, "monopoly.db")),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
