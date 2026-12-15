package config

import (
	"testing"
	"time"
)

func TestLoadDefaultsAndParsing(t *testing.T) {
	t.Setenv("APP_ENV", "dev")
	t.Setenv("DATABASE_URL_API", "postgres://x")
	t.Setenv("REDIS_URL", "redis://localhost:6379/0")
	t.Setenv("ALLOWED_ORIGINS", "http://localhost, http://localhost:5173")
	t.Setenv("ADMIN_EMAILS", "A@x.com, b@y.com")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8080" || c.GRPCAddr != ":50052" {
		t.Fatalf("addr defaults: %s %s", c.HTTPAddr, c.GRPCAddr)
	}
	if len(c.AllowedOrigins) != 2 || c.AllowedOrigins[1] != "http://localhost:5173" {
		t.Fatalf("origins: %v", c.AllowedOrigins)
	}
	if !c.AdminEmails["a@x.com"] || !c.AdminEmails["b@y.com"] {
		t.Fatalf("admin emails must be lower-cased: %v", c.AdminEmails)
	}
	if c.SessionTTL != 30*24*time.Hour || c.SessionMaxAge != 90*24*time.Hour {
		t.Fatal("session durations")
	}
	if c.CookieSecure {
		t.Fatal("dev cookie must not be Secure")
	}
}

func TestLoadRequiresDatabase(t *testing.T) {
	t.Setenv("DATABASE_URL_API", "")
	t.Setenv("REDIS_URL", "redis://x")
	if _, err := Load(); err == nil {
		t.Fatal("expected error")
	}
}
