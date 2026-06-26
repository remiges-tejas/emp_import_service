package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	MySQLDSN    string
	RedisAddr   string
	Port        string
	WorkerCount int
	QueueCap    int
}

func Load() *Config {
	_ = godotenv.Load()
	return &Config{
		MySQLDSN:    getEnv("MYSQL_DSN", "appuser:apppass@tcp(localhost:3306)/employee_db?parseTime=true&charset=utf8mb4"),
		RedisAddr:   getEnv("REDIS_ADDR", "localhost:6379"),
		Port:        getEnv("PORT", "8080"),
		WorkerCount: getEnvInt("WORKER_COUNT", 3),
		QueueCap:    getEnvInt("QUEUE_CAP", 20),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return fallback
	}
	return n
}
