package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port        string
	MaxRooms    int
	RoundTime   int
	GracePeriod int
}

func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		MaxRooms:    getEnvInt("MAX_ROOMS", 100),
		RoundTime:   getEnvInt("ROUND_TIME", 80),
		GracePeriod: getEnvInt("GRACE_PERIOD", 30),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	num, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return num
}