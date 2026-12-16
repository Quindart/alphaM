package config

import (
	"encoding/base64"
	"strings"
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

func setBase(t *testing.T, appEnv string) {
	t.Setenv("APP_ENV", appEnv)
	t.Setenv("DATABASE_URL_API", "postgres://x")
	t.Setenv("REDIS_URL", "redis://x")
	t.Setenv("ALLOWED_ORIGINS", "https://alpham.example")
	t.Setenv("GOOGLE_CLIENT_ID", "id")
	t.Setenv("GOOGLE_CLIENT_SECRET", "secret")
	t.Setenv("GOOGLE_REDIRECT_URL", "https://alpham.example/api/v1/auth/google/callback")
	t.Setenv("INTEGRATIONS_MASTER_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	t.Setenv("INTERNAL_GRPC_TOKEN", strings.Repeat("t", 32))
}

func TestLoadRejectsUnknownEnv(t *testing.T) {
	for _, e := range []string{"production", "Prod", "local"} {
		setBase(t, e)
		if _, err := Load(); err == nil {
			t.Fatalf("APP_ENV=%q must be rejected", e)
		}
	}
	for _, e := range []string{"dev", "test", "staging", "prod"} {
		setBase(t, e)
		if _, err := Load(); err != nil {
			t.Fatalf("APP_ENV=%q: %v", e, err)
		}
	}
}

func TestLoadStrictInStagingAndProd(t *testing.T) {
	for _, e := range []string{"staging", "prod"} {
		setBase(t, e)
		t.Setenv("ALLOWED_ORIGINS", "https://a.example, http://b.example")
		if _, err := Load(); err == nil {
			t.Fatalf("%s: http origin must be rejected", e)
		}
		for _, k := range []string{"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "GOOGLE_REDIRECT_URL"} {
			setBase(t, e)
			t.Setenv(k, "")
			if _, err := Load(); err == nil {
				t.Fatalf("%s: empty %s must be rejected", e, k)
			}
		}
		setBase(t, e)
		c, err := Load()
		if err != nil || !c.CookieSecure {
			t.Fatalf("%s: %v secure=%v", e, err, c != nil && c.CookieSecure)
		}
	}
}

func setProdChatEnv(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	t.Setenv("DATABASE_URL_API", "postgres://x")
	t.Setenv("REDIS_URL", "redis://x")
	t.Setenv("ALLOWED_ORIGINS", "https://alpham.example")
	t.Setenv("GOOGLE_CLIENT_ID", "id")
	t.Setenv("GOOGLE_CLIENT_SECRET", "secret")
	t.Setenv("GOOGLE_REDIRECT_URL", "https://alpham.example/cb")
}

func TestLoadProdRequiresChatSecrets(t *testing.T) {
	setProdChatEnv(t)
	good := base64.StdEncoding.EncodeToString(make([]byte, 32))
	t.Setenv("INTEGRATIONS_MASTER_KEY", "")
	t.Setenv("INTERNAL_GRPC_TOKEN", strings.Repeat("t", 32))
	if _, err := Load(); err == nil {
		t.Fatal("missing master key must fail in prod")
	}
	t.Setenv("INTEGRATIONS_MASTER_KEY", good)
	t.Setenv("INTERNAL_GRPC_TOKEN", "short")
	if _, err := Load(); err == nil {
		t.Fatal("short internal token must fail in prod")
	}
	t.Setenv("INTERNAL_GRPC_TOKEN", strings.Repeat("t", 32))
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.MasterKey != good || c.UploadsDir != "data/uploads" {
		t.Fatalf("fields: %q %q", c.MasterKey, c.UploadsDir)
	}
}

func TestLoadRejectsMalformedMasterKey(t *testing.T) {
	t.Setenv("APP_ENV", "dev")
	t.Setenv("DATABASE_URL_API", "postgres://x")
	t.Setenv("REDIS_URL", "redis://x")
	t.Setenv("INTEGRATIONS_MASTER_KEY", "not-base64!!")
	if _, err := Load(); err == nil {
		t.Fatal("malformed master key must fail")
	}
}
