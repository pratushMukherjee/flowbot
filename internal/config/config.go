package config

import (
	"os"
	"path/filepath"
)

// Config holds all configuration for FlowBot.
type Config struct {
	DBPath       string
	OpenAIAPIKey string
	MockMode     bool
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	dbPath := os.Getenv("FLOWBOT_DB")
	if dbPath == "" {
		dbPath = filepath.Join(".", "flowbot.db")
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	mockMode := apiKey == ""

	return &Config{
		DBPath:       dbPath,
		OpenAIAPIKey: apiKey,
		MockMode:     mockMode,
	}
}

// LoadWithDB returns a config using a specific database path.
func LoadWithDB(dbPath string) *Config {
	cfg := Load()
	cfg.DBPath = dbPath
	return cfg
}
