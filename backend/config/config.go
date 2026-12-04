package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	SkillsFile  string
	CORSOrigin  string
	Port        string
	HistoryDays int
	// MaxPhotoBytes is the largest accepted photo, from MAX_PHOTO_MB (default 2).
	MaxPhotoBytes int
	CookieSecure  bool
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		SkillsFile:    getenv("SKILLS_FILE", "config/skills.yaml"),
		CORSOrigin:    getenv("CORS_ORIGIN", "http://localhost:3000"),
		Port:          getenv("PORT", "8080"),
		HistoryDays:   7,
		MaxPhotoBytes: 2 << 20,
		CookieSecure:  os.Getenv("COOKIE_SECURE") == "true",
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
	if n, err := strconv.Atoi(os.Getenv("MAX_PHOTO_MB")); err == nil && n > 0 {
		cfg.MaxPhotoBytes = n << 20
	}
	return cfg, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
