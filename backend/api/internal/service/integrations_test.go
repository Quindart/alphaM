package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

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

func TestIntegrationsSecretAADBinding(t *testing.T) {
	s, _ := newIntegrations(t)
	ct, nonce, err := s.Box.Seal([]byte("topsecret"), secretAAD("dnse", "api_key"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Box.Open(ct, nonce, secretAAD("dnse", "api_key")); err != nil {
		t.Fatalf("same aad: %v", err)
	}
	for _, aad := range [][]byte{secretAAD("dnse", "other_field"), secretAAD("ssi", "api_key")} {
		if _, err := s.Box.Open(ct, nonce, aad); !errors.Is(err, secrets.ErrDecrypt) {
			t.Fatalf("aad %q: want ErrDecrypt, got %v", aad, err)
		}
	}
}

func TestIntegrationsWrongMasterKey(t *testing.T) {
	s, _ := newIntegrations(t)
	ctx := context.Background()
	if _, err := s.Save(ctx, "ssi_fastconnect", "", SaveInput{Secrets: map[string]*string{
		"consumer_id": str("CID-1234"), "private_key": str("PLAINPRIVKEY-abcd")}}); err != nil {
		t.Fatal(err)
	}
	other, err := secrets.NewBox(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	s.Box = other
	all, err := s.PlainAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range all {
		if p.ID != "ssi_fastconnect" {
			continue
		}
		for _, f := range []string{"consumer_id", "private_key"} {
			if v, has := p.Config[f]; has {
				t.Fatalf("plaintext returned for %s: %v", f, v)
			}
		}
	}
	row, err := s.Repo.Q.GetProvider(ctx, "ssi_fastconnect")
	if err != nil || row.Health != "error" {
		t.Fatalf("health: %v %q", err, row.Health)
	}
}

func TestIntegrationsConcurrentSaveKeepsBoth(t *testing.T) {
	s, _ := newIntegrations(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, in := range []SaveInput{
		{Config: map[string]any{"source": "VCI"}},
		{Config: map[string]any{"rate_limit_per_s": float64(7)}},
	} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Save(ctx, "vnstock", "", in); err != nil {
				errs <- fmt.Errorf("save: %w", err)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	v, err := s.Get(ctx, "vnstock")
	if err != nil {
		t.Fatal(err)
	}
	if v.Config["source"] != "VCI" || v.Config["rate_limit_per_s"] != float64(7) {
		t.Fatalf("lost update: %v", v.Config)
	}
}

func TestIntegrationsTrimLast4AndRuneTruncation(t *testing.T) {
	s, _ := newIntegrations(t)
	ctx := context.Background()
	v, err := s.Save(ctx, "ssi_fastconnect", "", SaveInput{Secrets: map[string]*string{
		"consumer_id": str("  abc12345  "), "private_key": str(" \n\t ")}})
	if err != nil {
		t.Fatal(err)
	}
	if v.State != "needs_key" || v.SecretLast4["consumer_id"] != "2345" || v.SecretLast4["private_key"] != "" {
		t.Fatalf("trim: %+v", v)
	}
	plain, err := s.PlainAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range plain {
		if p.ID == "ssi_fastconnect" && p.Config["consumer_id"] != "abc12345" {
			t.Fatalf("stored not trimmed: %q", p.Config["consumer_id"])
		}
	}
	v, err = s.Save(ctx, "ssi_fastconnect", "", SaveInput{Secrets: map[string]*string{"consumer_id": str("abcd")}})
	if err != nil || v.SecretLast4["consumer_id"] != "" {
		t.Fatalf("short last4: %v %+v", err, v)
	}
	msg := strings.Repeat("Lỗi kết nối ", 100)
	if err := s.RecordHealth(ctx, "vnstock", false, 0, msg); err != nil {
		t.Fatal(err)
	}
	views, _ := s.List(ctx)
	for _, w := range views {
		if w.Row.ID == "vnstock" && (!utf8.ValidString(w.Row.LastError) || utf8.RuneCountInString(w.Row.LastError) > 300 || w.Row.LastError == "") {
			t.Fatalf("health msg: %q", w.Row.LastError)
		}
	}
}
