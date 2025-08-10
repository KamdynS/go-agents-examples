package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         int
	DatabaseURL  string
	VectorTable  string
	RedisAddr    string
	RedisPrefix  string
	OpenAIKey    string
	AnthropicKey string
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func mustAtoi(s string, def int) int {
	if s == "" {
		return def
	}
	i, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return i
}

func Load() Config {
	_ = godotenv.Load()
	return Config{
		Port:         mustAtoi(getenv("HTTP_PORT", "8081"), 8081),
		DatabaseURL:  getenv("DATABASE_URL", ""),
		VectorTable:  getenv("PGVECTOR_TABLE", "documents"),
		RedisAddr:    getenv("REDIS_ADDR", "localhost:6379"),
		RedisPrefix:  getenv("REDIS_PREFIX", "agents"),
		OpenAIKey:    getenv("OPENAI_API_KEY", ""),
		AnthropicKey: getenv("ANTHROPIC_API_KEY", ""),
	}
}
