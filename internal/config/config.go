// Package config reads the application settings from the environment.
package config

import (
	"net"
	"os"
	"path/filepath"
	"strings"
)

// Config holds all runtime settings.
type Config struct {
	Addr         string // HOST and PORT: listen address, all interfaces by default
	DataDir      string // DATA_DIR: directory for persistent files
	DatabasePath string // DATABASE_PATH: SQLite file, inside DataDir by default

	OIDCIssuer   string   // OIDC_ISSUER: URL of the identity provider
	OIDCAudience string   // OIDC_AUDIENCE: expected "aud" of access tokens
	CORSOrigins  []string // CORS_ORIGINS: comma separated browser origins

	LogLevel  string // LOG_LEVEL: debug, info, warn or error
	LogFormat string // LOG_FORMAT: pretty or json
	LogFile   string // LOG_FILE: log file, inside DataDir by default, "off" for none
}

// Load reads the configuration. Unset or empty variables use defaults.
func Load() Config {
	dataDir := getEnv("DATA_DIR", "data")
	logFile := getEnv("LOG_FILE", filepath.Join(dataDir, "logs", "server.log"))
	if logFile == "off" {
		logFile = ""
	}
	return Config{
		LogLevel:  getEnv("LOG_LEVEL", "info"),
		LogFormat: getEnv("LOG_FORMAT", "pretty"),
		LogFile:   logFile,

		Addr:         net.JoinHostPort(os.Getenv("HOST"), getEnv("PORT", "8080")),
		DataDir:      dataDir,
		DatabasePath: getEnv("DATABASE_PATH", filepath.Join(dataDir, "monopoly.db")),
		OIDCIssuer:   os.Getenv("OIDC_ISSUER"),
		OIDCAudience: os.Getenv("OIDC_AUDIENCE"),
		CORSOrigins: strings.FieldsFunc(os.Getenv("CORS_ORIGINS"), func(r rune) bool {
			return r == ',' || r == ' '
		}),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
