package config

import "os"

// Config contains runtime settings for the API service.
type Config struct {
	HTTPPort    string
	DatabaseDSN string
	Environment string
	AutoMigrate bool
	EnablePprof bool
}

// Load reads configuration from environment variables and applies defaults for local development.
func Load() Config {
	return Config{
		HTTPPort:    getenv("HTTP_PORT", "8080"),
		DatabaseDSN: getenv("DATABASE_DSN", "postgres://todo:todo@localhost:5432/todo?sslmode=disable"),
		Environment: getenv("APP_ENV", "development"),
		AutoMigrate: getenv("AUTO_MIGRATE", "false") == "true",
		EnablePprof: getenv("ENABLE_PPROF", "false") == "true",
	}
}

func getenv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
