package config

import "os"

type Config struct {
	Port           string
	DatabaseURL    string
	AdminPIN       string
	TokenSecret    string
	AllowedOrigins string
}

func Load() Config {
	return Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://brexitrade:brexitrade@localhost:5432/brexitrade?sslmode=disable"),
		AdminPIN:       getEnv("ADMIN_PIN", "24302697"),
		TokenSecret:    getEnv("TOKEN_SECRET", "brexitrade-erp-crm-secret-2026"),
		AllowedOrigins: getEnv("ALLOWED_ORIGINS", "*"),
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
