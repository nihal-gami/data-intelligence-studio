package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all runtime configuration for the test suite.
type Config struct {
	BaseURL        string
	NTLMDomain     string
	NTLMUsername   string
	NTLMPassword   string
	HTTPTimeout    time.Duration
}

// Load reads environment variables (from .env if present) and returns a Config.
func Load() *Config {
	// Load .env file if it exists (ignored in CI where env vars are set directly)
	if err := godotenv.Load(); err != nil {
		log.Println("[config] No .env file found — using system environment variables")
	}

	timeoutSec, _ := strconv.Atoi(getEnv("HTTP_TIMEOUT_SECONDS", "30"))

	return &Config{
		BaseURL:      getEnv("SLM_BASE_URL", "http://localhost:8080"),
		NTLMDomain:   getEnv("NTLM_DOMAIN", ""),
		NTLMUsername: getEnv("NTLM_USERNAME", ""),
		NTLMPassword: getEnv("NTLM_PASSWORD", ""),
		HTTPTimeout:  time.Duration(timeoutSec) * time.Second,
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
