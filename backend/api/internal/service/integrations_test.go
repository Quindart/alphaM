package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/secrets"
	"github.com/alpham/api/internal/testutil"
	"github.com/redis/go-redis/v9"
)

func newIntegrations(t *testing.T) (*Integrations, *miniredis.Miniredis) {
	t.Helper()
	box, err := secrets.NewBox(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{5}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	mr := miniredis.RunT(t)
	s := &Integrations{Repo: repository.New(testutil.NewPostgres(t)), Box: box, Redis: redis.NewClient(&redis.Options{Addr: mr.Addr()})}
	schemas := []ProviderSchema{
		{ID: "ssi_fastconnect", Label: "SSI", Category: "market", Capabilities: []string{"quotes"}, Fields: []FieldSpec{
			{Key: "consumer_id", Label: "ConsumerID", Type: "secret", Required: true},
			{Key: "private_key", Label: "PrivateKey", Type: "secret_multiline", Required: true},
			{Key: "api_url", Label: "API URL", Type: "url", Default: "https://fc-data.ssi.com.vn/v2.0/Market"},
		}},
		{ID: "vnstock", Label: "vnstock", Category: "market", Fields: []FieldSpec{
			{Key: "source", Label: "Nguồn", Type: "enum", Default: "KBS", Options: []string{"KBS", "VCI"}},
			{Key: "rate_limit_per_s", Label: "Giới hạn", Type: "int", Default: float64(2)},
		}},
	}
	if err := s.RegisterSchemas(context.Background(), schemas); err != nil {
		t.Fatal(err)
	}
	return s, mr
}

func str(s string) *string { return &s }

func TestIntegrationsStatesSaveAndSecrets(t *testing.T) {
	s, mr := newIntegrations(t)
	ctx := context.Background()
	sub := redis.NewClient(&redis.Options{Addr: mr.Addr()}).Subscribe(ctx, "integrations:changed")
	defer func() { _ = sub.Close() }()
	if _, err := sub.Receive(ctx); err != nil {
		t.Fatal(err)
	}

	views, err := s.List(ctx)
	if err != nil || len(views) != 2 {
		t.Fatalf("list: %v %d", err, len(views))
	}
	byID := map[string]ProviderView{}
	for _, v := range views {
		byID[v.Row.ID] = v
	}
	if byID["ssi_fastconnect"].State != "needs_key" || byID["vnstock"].State != "ready" {
		t.Fatalf("states: %s %s", byID["ssi_fastconnect"].State, byID["vnstock"].State)
	}

	v, err := s.Save(ctx, "ssi_fastconnect", "", SaveInput{
		Config:  map[string]any{"api_url": "https://example.com/x"},
		Secrets: map[string]*string{"consumer_id": str("CID-1234"), "private_key": str("-----BEGIN KEY-----\nabcd")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if v.State != "ready" || v.SecretLast4["consumer_id"] != "1234" || v.Config["api_url"] != "https://example.com/x" {
		t.Fatalf("after save: %+v", v)
	}
	if _, has := v.Config["consumer_id"]; has {
		t.Fatal("secret leaked into config")
	}
	msg, err := sub.ReceiveMessage(ctx)
	if err != nil || msg.Payload != `{"provider":"ssi_fastconnect"}` {
		t.Fatalf("notify: %v %q", err, msg.Payload)
	}

	// "" keeps, nil deletes
	v, err = s.Save(ctx, "ssi_fastconnect", "", SaveInput{Secrets: map[string]*string{"consumer_id": str(""), "private_key": nil}})
	if err != nil || v.SecretLast4["consumer_id"] != "1234" || v.SecretLast4["private_key"] != "" || v.State != "needs_key" {
		t.Fatalf("keep/delete: %v %+v", err, v)
	}

	plain, err := s.PlainAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range plain {
		if p.ID == "ssi_fastconnect" && (p.Config["consumer_id"] != "CID-1234" || p.Config["api_url"] != "https://example.com/x") {
			t.Fatalf("plain: %+v", p)
		}
	}

	draft, err := s.Draft(ctx, "ssi_fastconnect", SaveInput{Secrets: map[string]*string{"private_key": str("NEW")}})
	if err != nil || draft["consumer_id"] != "CID-1234" || draft["private_key"] != "NEW" {
		t.Fatalf("draft: %v %+v", err, draft)
	}
}

func TestIntegrationsValidation(t *testing.T) {
	s, _ := newIntegrations(t)
	ctx := context.Background()
	cases := []SaveInput{
		{Config: map[string]any{"nope": "x"}},
		{Config: map[string]any{"source": "XYZ"}},
		{Config: map[string]any{"rate_limit_per_s": 1.5}},
		{Config: map[string]any{"source": 3}},
		{Secrets: map[string]*string{"source": str("x")}},
	}
	for i, in := range cases {
		var ce *ConfigError
		if _, err := s.Save(ctx, "vnstock", "", in); !errors.As(err, &ce) {
			t.Fatalf("case %d: want ConfigError, got %v", i, err)
		}
	}
	if _, err := s.Save(ctx, "ssi_fastconnect", "", SaveInput{Config: map[string]any{"api_url": "ftp://x"}}); err == nil {
		t.Fatal("url scheme must be http(s)")
	}
	if _, err := s.Save(ctx, "missing", "", SaveInput{}); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("missing: %v", err)
	}
	v, err := s.SetEnabled(ctx, "vnstock", "", false)
	if err != nil || v.State != "disabled" {
		t.Fatalf("disable: %v %s", err, v.State)
	}
	if err := s.RecordHealth(ctx, "vnstock", false, 0, "sai"); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.SetEnabled(ctx, "vnstock", "", true); v.State != "error" {
		t.Fatalf("health error state: %s", v.State)
	}
}
