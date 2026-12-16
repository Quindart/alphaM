package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/secrets"
	"github.com/alpham/api/internal/testutil"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
)

const k1 = "sk-ant-api03-AAAAAAAAAAAAAAAAAAAAa1F3"
const k2 = "sk-ant-api03-BBBBBBBBBBBBBBBBBBBB9kQ2"

func newKeys(t *testing.T) (*LLMKeys, *redis.Client) {
	t.Helper()
	box, err := secrets.NewBox(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	rdb := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	return &LLMKeys{Repo: repository.New(testutil.NewPostgres(t)), Box: box, Redis: rdb}, rdb
}

func TestValidateKeyFormat(t *testing.T) {
	for _, bad := range []string{"", "sk-xyz", "sk-ant- has space", "sk-ant-" + string(bytes.Repeat([]byte("a"), 400))} {
		if ValidateKeyFormat(bad) == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	if err := ValidateKeyFormat(k1); err != nil {
		t.Fatal(err)
	}
}

func TestCreateListDecryptAndNotify(t *testing.T) {
	ctx := context.Background()
	s, rdb := newKeys(t)
	sub := rdb.Subscribe(ctx, ChangedChannel)
	defer func() { _ = sub.Close() }()
	if _, err := sub.Receive(ctx); err != nil {
		t.Fatal(err)
	}
	created, err := s.Create(ctx, "", []NewKey{{Label: "Chính", Key: k1}, {Key: k2}})
	if err != nil || len(created) != 2 {
		t.Fatalf("create: %v", err)
	}
	if created[0].Last4 != "a1F3" || created[1].Label != "Khóa 2" || created[1].Priority != 2 {
		t.Fatalf("fields: %+v", created)
	}
	if bytes.Contains(created[0].Ciphertext, []byte(k1)) {
		t.Fatal("plaintext stored")
	}
	select {
	case msg := <-sub.Channel():
		if msg.Payload != `{"provider":"anthropic"}` {
			t.Fatalf("payload %q", msg.Payload)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no notification")
	}
	pt, err := s.Plaintext(ctx, created[0].ID)
	if err != nil || pt != k1 {
		t.Fatalf("plaintext: %v", err)
	}
	views, err := s.List(ctx)
	if err != nil || len(views) != 2 || views[0].Key.Label != "Chính" {
		t.Fatalf("list: %+v %v", views, err)
	}
	if _, err := s.Create(ctx, "", []NewKey{{Key: "bad"}}); !errors.Is(err, ErrInvalidKeyFormat) {
		t.Fatalf("bad format: %v", err)
	}
}

func TestReorderUpdateDeleteReportAndEnabledPlain(t *testing.T) {
	ctx := context.Background()
	s, _ := newKeys(t)
	ks, _ := s.Create(ctx, "", []NewKey{{Key: k1}, {Key: k2}})
	if err := s.Reorder(ctx, []pgtype.UUID{ks[0].ID}); !errors.Is(err, ErrReorderMismatch) {
		t.Fatalf("partial reorder: %v", err)
	}
	if err := s.Reorder(ctx, []pgtype.UUID{ks[1].ID, ks[0].ID}); err != nil {
		t.Fatal(err)
	}
	plain, _ := s.EnabledPlain(ctx)
	if len(plain) != 2 || plain[0].APIKey != k2 {
		t.Fatalf("order after reorder: %+v", plain)
	}
	until := time.Now().Add(time.Minute)
	if err := s.Report(ctx, KeyReport{ID: uuidStr(ks[1].ID), Status: "cooldown", CooldownUntil: &until, Used: true}); err != nil {
		t.Fatal(err)
	}
	if err := s.Report(ctx, KeyReport{ID: uuidStr(ks[0].ID), Status: "invalid", Error: "authentication_error"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Report(ctx, KeyReport{ID: uuidStr(ks[0].ID), Status: "bogus"}); !errors.Is(err, ErrInvalidStatus) {
		t.Fatalf("bogus status: %v", err)
	}
	plain, _ = s.EnabledPlain(ctx)
	if len(plain) != 1 || plain[0].Status != "cooldown" || plain[0].CooldownUntil == nil {
		t.Fatalf("enabled plain: %+v", plain)
	}
	off := false
	if _, err := s.Update(ctx, ks[1].ID, nil, &off); err != nil {
		t.Fatal(err)
	}
	plain, _ = s.EnabledPlain(ctx)
	if len(plain) != 0 {
		t.Fatalf("disabled key served: %+v", plain)
	}
	if err := s.Delete(ctx, ks[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, ks[0].ID); !errors.Is(err, ErrKeyNotFound) {
		t.Fatalf("second delete: %v", err)
	}
}

func TestNilBoxIsNotConfigured(t *testing.T) {
	s := &LLMKeys{}
	if _, err := s.List(context.Background()); !errors.Is(err, secrets.ErrNotConfigured) {
		t.Fatalf("got %v", err)
	}
}
