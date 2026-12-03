package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL  string
	JWTSecret    string
	SkillsFile   string
	CORSOrigin   string
	Port         string
	HistoryDays  int
	CookieSecure bool
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		SkillsFile:   getenv("SKILLS_FILE", "config/skills.yaml"),
		CORSOrigin:   getenv("CORS_ORIGIN", "http://localhost:3000"),
		Port:         getenv("PORT", "8080"),
		HistoryDays:  7,
		CookieSecure: os.Getenv("COOKIE_SECURE") == "true",
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return cfg, errors.New("JWT_SECRET is required")
	}
	if n, err := strconv.Atoi(os.Getenv("HISTORY_DAYS")); err == nil && n > 0 {
		cfg.HistoryDays = n
	}
	return cfg, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
