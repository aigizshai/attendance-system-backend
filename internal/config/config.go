package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                  string
	DBURL                 string
	JWTSecret             string
	JWTExpiry             time.Duration
	MaxDevicesUnconfirmed int
	MaxLoginsPerDay       int
	AllowedSubnets        []string
}

func Load() (*Config, error) {
	// Загружаем .env файл (если есть)
	_ = godotenv.Load() // игнорируем ошибку, если файла нет

	return &Config{
		Port:                  getEnv("PORT", "8080"),
		DBURL:                 getEnv("DB_URL", "postgres://postgres:postgres@localhost:5432/attendance?sslmode=disable"),
		JWTSecret:             getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiry:             time.Duration(getEnvInt("JWT_EXPIRY_HOURS", 24)) * time.Hour,
		MaxDevicesUnconfirmed: getEnvInt("MAX_DEVICES_UNCONFIRMED", 2),
		MaxLoginsPerDay:       getEnvInt("MAX_LOGINS_PER_DAY", 2),
		AllowedSubnets:        parseSubnets(getEnv("ALLOWED_SUBNETS", "10.0.0.0/8,192.168.0.0/16")),
	}, nil
}

func getEnv(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}

func getEnvInt(key string, def int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return def
}

func parseSubnets(s string) []string {
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
