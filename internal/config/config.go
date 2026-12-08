package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	CredentialsPath string
	TokenPath       string
 	DatabasePath    string
	Model           string
	MaxMessages     int
}

func Load() Config {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}

	appDir := filepath.Join(home, ".mailbrief")
	_ = os.MkdirAll(appDir, 0o700)

	return Config{
		CredentialsPath: envOr("MAILBRIEF_CREDENTIALS", "credentials.json"),
		TokenPath:       filepath.Join(appDir, "token.json"),
		DatabasePath:    filepath.Join(appDir, "mailbrief.db"),
		Model:           envOr("MAILBRIEF_MODEL", "gpt-4.1-mini"),
		MaxMessages:     30,
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}