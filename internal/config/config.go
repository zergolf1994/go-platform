package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all application configuration
type Config struct {
	// Server
	Env  string // "development" | "production"
	Port int

	// Database (MongoDB)
	DatabaseURL string // mongodb://...

	// Auth
	SessionSecret  string
	BcryptCost     int
	CookieDomain   string
	CookieSecure   bool
	CookieHTTPOnly bool

	// OAuth
	GoogleClientID     string
	GoogleClientSecret string
	GithubClientID     string
	GithubClientSecret string

	// Email
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string

	// Cloudflare Turnstile
	TurnstileSecretKey string

	// URLs
	PublicURL  string
	AccountURL string
	PanelURL   string
	AdminURL   string
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{
		Env:            getEnv("APP_ENV", "development"),
		Port:           getEnvInt("PORT", 8080),
		DatabaseURL:    getEnv("DATABASE_URL", ""),
		SessionSecret:  getEnv("SESSION_SECRET", "change-me-in-production"),
		BcryptCost:     getEnvInt("BCRYPT_COST", 12),
		CookieDomain:   getEnv("COOKIE_DOMAIN", ""),
		CookieSecure:   getEnvBool("COOKIE_SECURE", false),
		CookieHTTPOnly: getEnvBool("COOKIE_HTTP_ONLY", true),

		GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		GithubClientID:     getEnv("GITHUB_CLIENT_ID", ""),
		GithubClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),

		SMTPHost:     getEnv("SMTP_HOST", ""),
		SMTPPort:     getEnvInt("SMTP_PORT", 587),
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", "noreply@vdohide.com"),

		TurnstileSecretKey: getEnv("TURNSTILE_SECRET_KEY", ""),

		PublicURL:  getEnv("PUBLIC_URL", "http://localhost:3000"),
		AccountURL: getEnv("ACCOUNT_URL", "http://localhost:3001"),
		PanelURL:   getEnv("PANEL_URL", "http://localhost:3002"),
		AdminURL:   getEnv("ADMIN_URL", "http://localhost:3003"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required (mongodb://...)")
	}

	return cfg, nil
}

func (c *Config) IsProduction() bool {
	return c.Env == "production"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
