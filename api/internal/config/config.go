// Package config loads runtime environment settings and PostgreSQL connections.
package config

import "os"

// Config holds application runtime settings loaded from environment variables.
type Config struct {
	Port        string
	DatabaseURL string
	CORSOrigin  string
}

// Load reads configuration from environment variables with local defaults.
func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://fintu:fintu@localhost:5433/fintu?sslmode=disable"),
		CORSOrigin:  getEnv("CORS_ORIGIN", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
