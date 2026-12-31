package config

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port                 string
	DatabaseURL          string
	AdminInitialUsername string
	AdminInitialPassword string
	TokenSecret          string
	AllowedOrigins       string
	HomeShareDir         string
	HomeShareLanIP       string
	HomeShareWebPort     string
	HomeShareQuotaGB     int64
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

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" && strings.TrimSpace(os.Getenv("PGHOST")) != "" {
		pgHost := getEnv("PGHOST", "localhost")
		pgPort := getEnv("PGPORT", "5432")
		pgUser := getEnv("PGUSER", "brexitrade")
		pgPass, hasPass := os.LookupEnv("PGPASSWORD")
		if !hasPass || pgPass == "" {
			pgPass = "brexitrade"
		}
		pgDB := getEnv("PGDATABASE", "brexitrade")
		pgSSL := getEnv("PGSSLMODE", "disable")
		u := &url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(pgUser, pgPass),
			Host:     net.JoinHostPort(pgHost, pgPort),
			Path:     "/" + pgDB,
			RawQuery: "sslmode=" + url.QueryEscape(pgSSL),
		}
		dbURL = u.String()
	}
	if dbURL == "" {
		dbURL = "postgres://brexitrade:brexitrade@localhost:5432/brexitrade?sslmode=disable"
	}

	quotaGB := int64(1024) // Default 1 TB (1024 GiB) HomeShare folder quota
	if rawQuota, ok := os.LookupEnv("HOMESHARE_QUOTA_GB"); ok && strings.TrimSpace(rawQuota) != "" {
		if parsed, err := strconv.ParseInt(strings.TrimSpace(rawQuota), 10, 64); err == nil && parsed >= 0 {
			quotaGB = parsed
		}
	}

	return Config{
		Port:                 getEnv("PORT", getEnv("BACKEND_PORT", "4040")),
		DatabaseURL:          dbURL,
		AdminInitialUsername: getEnv("ADMIN_INITIAL_USERNAME", "admin"),
		AdminInitialPassword: initPass,
		TokenSecret:          secret,
		AllowedOrigins:       getEnv("ALLOWED_ORIGINS", "*"),
		HomeShareDir:         getEnv("HOMESHARE_INTERNAL_DIR", getEnv("HOMESHARE_DIR", "./homeshare_data")),
		HomeShareLanIP:       strings.TrimSpace(os.Getenv("HOMESHARE_LAN_IP")),
		HomeShareWebPort:     getEnv("HOMESHARE_WEB_PORT", "8088"),
		HomeShareQuotaGB:     quotaGB,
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
