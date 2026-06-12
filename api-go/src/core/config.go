package core

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        int
	NodeEnv     string
	NodeAPIURL  string
	JWT         JWTConfig
}

type JWTConfig struct {
	ApiKey string
}

var Cfg *Config

func LoadConfig() *Config {
	godotenv.Load()

	Cfg = &Config{
		Port:       getEnvInt("PORT", 3000),
		NodeEnv:    getEnv("NODE_ENV", "development"),
		NodeAPIURL: getEnv("NODE_API_URL", "http://localhost:3100"),
		JWT: JWTConfig{
			ApiKey: getEnv("API_KEY", "clavesupersecreta123"),
		},
	}

	return Cfg
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return fallback
}
