package config

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/alpham/api/internal/secrets"
)

type Config struct {
	Env                string
	HTTPAddr           string
	GRPCAddr           string
	PublicBaseURL      string
	AllowedOrigins     []string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	AdminEmails        map[string]bool
	DatabaseURL        string
	RedisURL           string
	AnalysisGRPCAddr   string
	SessionTTL         time.Duration
	SessionMaxAge      time.Duration
	CookieSecure       bool
	MasterKey          string
	InternalGRPCToken  string
	UploadsDir         string
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func Load() (*Config, error) {
	c := &Config{
		Env:                env("APP_ENV", "dev"),
		HTTPAddr:           env("HTTP_ADDR", ":8080"),
		GRPCAddr:           env("GRPC_ADDR", ":50052"),
		PublicBaseURL:      env("PUBLIC_BASE_URL", "http://localhost"),
		AllowedOrigins:     splitList(env("ALLOWED_ORIGINS", "http://localhost")),
		GoogleClientID:     env("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: env("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:  env("GOOGLE_REDIRECT_URL", ""),
		AdminEmails:        map[string]bool{},
		DatabaseURL:        env("DATABASE_URL_API", ""),
		RedisURL:           env("REDIS_URL", ""),
		AnalysisGRPCAddr:   env("ANALYSIS_GRPC_ADDR", "analysis:50051"),
		SessionTTL:         30 * 24 * time.Hour,
		SessionMaxAge:      90 * 24 * time.Hour,
		MasterKey:          env("INTEGRATIONS_MASTER_KEY", ""),
		InternalGRPCToken:  env("INTERNAL_GRPC_TOKEN", ""),
		UploadsDir:         env("UPLOADS_DIR", "data/uploads"),
	}
	for _, e := range splitList(env("ADMIN_EMAILS", "")) {
		c.AdminEmails[strings.ToLower(e)] = true
	}
	c.CookieSecure = c.Env != "dev"
	switch c.Env {
	case "dev", "test":
	case "staging", "prod":
		for _, o := range c.AllowedOrigins {
			if !strings.HasPrefix(o, "https://") {
				return nil, errors.New("ALLOWED_ORIGINS entries must start with https:// when APP_ENV is " + c.Env)
			}
		}
		if c.GoogleClientID == "" || c.GoogleClientSecret == "" || c.GoogleRedirectURL == "" {
			return nil, errors.New("GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET and GOOGLE_REDIRECT_URL are required when APP_ENV is " + c.Env)
		}
		if c.MasterKey == "" {
			return nil, errors.New("INTEGRATIONS_MASTER_KEY is required when APP_ENV is " + c.Env)
		}
		if len(c.InternalGRPCToken) < 32 {
			return nil, errors.New("INTERNAL_GRPC_TOKEN (>= 32 chars) is required when APP_ENV is " + c.Env)
		}
	default:
		return nil, errors.New("APP_ENV must be one of dev, test, staging, prod")
	}
	if c.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL_API is required")
	}
	if c.RedisURL == "" {
		return nil, errors.New("REDIS_URL is required")
	}
	if c.MasterKey != "" {
		if _, err := secrets.NewBox(c.MasterKey); err != nil {
			return nil, err
		}
	}
	return c, nil
}
