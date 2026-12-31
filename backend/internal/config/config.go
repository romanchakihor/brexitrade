package config

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"strings"
)

type Config struct {
	Port                 string
	DatabaseURL          string
	AdminInitialUsername string
	AdminInitialPassword string
	TokenSecret          string
	AllowedOrigins       string
}

func Load() Config {
	loadDotEnvFile("../.env")
	loadDotEnvFile(".env")

	secret := strings.TrimSpace(os.Getenv("TOKEN_SECRET"))
	if secret == "" || strings.HasPrefix(secret, "CHANGE_ME") {
		var rnd [32]byte
		_, _ = rand.Read(rnd[:])
		secret = hex.EncodeToString(rnd[:])
		log.Println("[security] TOKEN_SECRET not configured in environment; generated ephemeral 256-bit secret for this process")
	}

	initPass := strings.TrimSpace(os.Getenv("ADMIN_INITIAL_PASSWORD"))
	if strings.HasPrefix(initPass, "CHANGE_ME") {
		initPass = ""
	}

	return Config{
		Port:                 getEnv("PORT", getEnv("BACKEND_PORT", "9000")),
		DatabaseURL:          getEnv("DATABASE_URL", "postgres://brexitrade:brexitrade@localhost:5432/brexitrade?sslmode=disable"),
		AdminInitialUsername: getEnv("ADMIN_INITIAL_USERNAME", "admin"),
		AdminInitialPassword: initPass,
		TokenSecret:          secret,
		AllowedOrigins:       getEnv("ALLOWED_ORIGINS", "*"),
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}

func loadDotEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		val = strings.Trim(val, `"'`)
		if _, exists := os.LookupEnv(key); !exists && key != "" {
			_ = os.Setenv(key, val)
		}
	}
}
