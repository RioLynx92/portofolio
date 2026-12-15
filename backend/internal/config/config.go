// Package config reads the app's settings from environment variables.
//
// In development, the values come from the repo's root .env file (the same
// file Docker Compose uses). In production there is no .env file: the hosting
// platform sets real environment variables, and this code works the same way.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/joho/godotenv"
)

// Config holds every setting the app needs.
// Think of it like a typed version of process.env in Node.
type Config struct {
	Port        string // HTTP port, e.g. "8080"
	DatabaseURL string // Postgres connection string
}

// envFile is the path to the root .env, relative to the backend/ folder.
// That's why we always start the API from backend/ (go run ./cmd/api).
const envFile = "../.env"

// Load reads the .env file (if there is one) and builds a Config.
// It returns an error if a required setting is missing.
func Load() (Config, error) {
	// godotenv.Load copies each line of the file into the process's
	// environment variables, so os.Getenv can see them afterwards.
	// Two important behaviours:
	//   - It never overwrites a variable that is already set, so real
	//     environment variables (e.g. from a hosting platform) always win.
	//   - If the file doesn't exist we just skip it (normal in production).
	//     Any other error (e.g. a typo in the file) is reported.
	if err := godotenv.Load(envFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("reading %s: %w", envFile, err)
	}

	cfg := Config{
		Port:        os.Getenv("PORT"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	// Optional setting: fall back to a default.
	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	// Required setting: stop right away with a clear message,
	// instead of failing later with a confusing connection error.
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set (run from the backend/ folder so ../.env is found, or set it in the environment)")
	}

	return cfg, nil
}
