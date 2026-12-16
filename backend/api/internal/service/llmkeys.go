package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/secrets"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
)

const (
	ProviderAnthropic = "anthropic"
	ChangedChannel    = "integrations:changed"
)

var (
	ErrInvalidKeyFormat = errors.New("invalid key format")
	ErrKeyNotFound      = errors.New("key not found")
	ErrReorderMismatch  = errors.New("reorder ids must list every key exactly once")
	ErrInvalidStatus    = errors.New("invalid key status")
)

type LLMKeys struct {
	Repo  *repository.Repo
	Box   *secrets.Box
	Redis *redis.Client
}

type NewKey struct{ Label, Key string }

type KeyView struct {
	Key                        db.LLMKey
	RequestsToday, TokensToday int64
}

type PlainKey struct {
	ID, APIKey, Status string
	Priority           int32
	CooldownUntil      *time.Time
}

type KeyReport struct {
	ID, Status, Error string
	CooldownUntil     *time.Time
	Used              bool
}

func ValidateKeyFormat(k string) error {
	if !strings.HasPrefix(k, "sk-ant-") || len(k) < 20 || len(k) > 300 || strings.ContainsAny(k, " \t\r\n") {
		return ErrInvalidKeyFormat
	}
	return nil
}

func aad(id pgtype.UUID) []byte { return []byte("llm_key:" + uuidStr(id)) }

func uuidStr(id pgtype.UUID) string { return uuid.UUID(id.Bytes).String() }

func (s *LLMKeys) ready() error {
	if s == nil || s.Box == nil {
		return secrets.ErrNotConfigured
	}
	return nil
}

func (s *LLMKeys) notify(ctx context.Context) {
	if s.Redis != nil {
		_ = s.Redis.Publish(ctx, ChangedChannel, `{"provider":"`+ProviderAnthropic+`"}`).Err()
	}
}

// Create validates every key first, then inserts them in one transaction (all or nothing).
func (s *LLMKeys) Create(ctx context.Context, actorID string, items []NewKey) ([]db.LLMKey, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	for _, it := range items {
		if ValidateKeyFormat(strings.TrimSpace(it.Key)) != nil {
			return nil, ErrInvalidKeyFormat
		}
	}
	var actor pgtype.UUID
	if actorID != "" {
		_ = actor.Scan(actorID)
	}
	tx, err := s.Repo.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.Repo.Q.WithTx(tx)
	next, err := q.NextLLMKeyPriority(ctx, ProviderAnthropic)
	if err != nil {
		return nil, err
	}
	out := make([]db.LLMKey, 0, len(items))
	for i, it := range items {
		key := strings.TrimSpace(it.Key)
		id := pgtype.UUID{Bytes: uuid.New(), Valid: true}
		ct, nonce, err := s.Box.Seal([]byte(key), aad(id))
		if err != nil {
			return nil, err
		}
		prio := next + int32(i)
		label := strings.TrimSpace(it.Label)
		if label == "" {
			label = "Khóa " + strconv.Itoa(int(prio))
		}
		row, err := q.InsertLLMKey(ctx, db.InsertLLMKeyParams{ID: id, Provider: ProviderAnthropic, Label: label,
			Ciphertext: ct, Nonce: nonce, Last4: key[len(key)-4:], Priority: prio, Status: db.LLMKeyStatusUntested,
			CreatedBy: actor})
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.notify(ctx)
	return out, nil
}

func (s *LLMKeys) List(ctx context.Context) ([]KeyView, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	rows, err := s.Repo.Q.ListLLMKeys(ctx, ProviderAnthropic)
	if err != nil {
		return nil, err
	}
	usage, err := s.Repo.Q.LLMKeyUsageToday(ctx)
	if err != nil {
		return nil, err
	}
	byKey := map[[16]byte]db.LLMKeyUsageTodayRow{}
	for _, u := range usage {
		byKey[u.KeyID.Bytes] = u
	}
	out := make([]KeyView, 0, len(rows))
	for _, r := range rows {
		u := byKey[r.ID.Bytes]
		out = append(out, KeyView{Key: r, RequestsToday: u.Requests, TokensToday: u.Tokens})
	}
	return out, nil
}

func (s *LLMKeys) get(ctx context.Context, id pgtype.UUID) (db.LLMKey, error) {
	k, err := s.Repo.Q.GetLLMKey(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.LLMKey{}, ErrKeyNotFound
	}
	return k, err
}

func (s *LLMKeys) Update(ctx context.Context, id pgtype.UUID, label *string, enabled *bool) (db.LLMKey, error) {
	if err := s.ready(); err != nil {
		return db.LLMKey{}, err
	}
	k, err := s.get(ctx, id)
	if err != nil {
		return db.LLMKey{}, err
	}
	l, e := k.Label, k.Enabled
	if label != nil {
		l = strings.TrimSpace(*label)
	}
	if enabled != nil {
		e = *enabled
	}
	row, err := s.Repo.Q.UpdateLLMKeyMeta(ctx, db.UpdateLLMKeyMetaParams{ID: id, Label: l, Enabled: e})
	if err != nil {
		return db.LLMKey{}, err
	}
	s.notify(ctx)
	return row, nil
}

func (s *LLMKeys) Reorder(ctx context.Context, ids []pgtype.UUID) error {
	if err := s.ready(); err != nil {
		return err
	}
	rows, err := s.Repo.Q.ListLLMKeys(ctx, ProviderAnthropic)
	if err != nil {
		return err
	}
	have := map[[16]byte]bool{}
	for _, r := range rows {
		have[r.ID.Bytes] = true
	}
	seen := map[[16]byte]bool{}
	for _, id := range ids {
		if !have[id.Bytes] || seen[id.Bytes] {
			return ErrReorderMismatch
		}
		seen[id.Bytes] = true
	}
	if len(seen) != len(have) {
		return ErrReorderMismatch
	}
	tx, err := s.Repo.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.Repo.Q.WithTx(tx)
	for i, id := range ids {
		if err := q.SetLLMKeyPriority(ctx, db.SetLLMKeyPriorityParams{ID: id, Priority: int32(i + 1)}); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.notify(ctx)
	return nil
}

func (s *LLMKeys) Delete(ctx context.Context, id pgtype.UUID) error {
	if err := s.ready(); err != nil {
		return err
	}
	n, err := s.Repo.Q.DeleteLLMKey(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrKeyNotFound
	}
	s.notify(ctx)
	return nil
}

func (s *LLMKeys) Plaintext(ctx context.Context, id pgtype.UUID) (string, error) {
	if err := s.ready(); err != nil {
		return "", err
	}
	k, err := s.get(ctx, id)
	if err != nil {
		return "", err
	}
	pt, err := s.Box.Open(k.Ciphertext, k.Nonce, aad(k.ID))
	if err != nil {
		return "", err
	}
	return string(pt), nil
}

// EnabledPlain returns decrypted, enabled, non-invalid keys in priority order (for analysis only).
func (s *LLMKeys) EnabledPlain(ctx context.Context) ([]PlainKey, error) {
	if err := s.ready(); err != nil {
		return nil, err
	}
	rows, err := s.Repo.Q.ListLLMKeys(ctx, ProviderAnthropic)
	if err != nil {
		return nil, err
	}
	out := []PlainKey{}
	for _, k := range rows {
		if !k.Enabled || k.Status == db.LLMKeyStatusInvalid {
			continue
		}
		pt, err := s.Box.Open(k.Ciphertext, k.Nonce, aad(k.ID))
		if err != nil {
			return nil, fmt.Errorf("key %s: %w", uuidStr(k.ID), err)
		}
		pk := PlainKey{ID: uuidStr(k.ID), APIKey: string(pt), Status: string(k.Status), Priority: k.Priority}
		if k.CooldownUntil.Valid {
			t := k.CooldownUntil.Time
			pk.CooldownUntil = &t
		}
		out = append(out, pk)
	}
	return out, nil
}

func (s *LLMKeys) Report(ctx context.Context, r KeyReport) error {
	if err := s.ready(); err != nil {
		return err
	}
	st := db.LLMKeyStatus(r.Status)
	if !st.Valid() || st == db.LLMKeyStatusUntested {
		return ErrInvalidStatus
	}
	var id pgtype.UUID
	if id.Scan(r.ID) != nil {
		return ErrKeyNotFound
	}
	prev, err := s.get(ctx, id)
	if err != nil {
		return err
	}
	var until pgtype.Timestamptz
	if r.CooldownUntil != nil {
		until = pgtype.Timestamptz{Time: *r.CooldownUntil, Valid: true}
	}
	msg := r.Error
	if len(msg) > 200 {
		msg = msg[:200]
	}
	if err := s.Repo.Q.SetLLMKeyStatus(ctx, db.SetLLMKeyStatusParams{ID: id, Status: st, CooldownUntil: until, LastError: msg}); err != nil {
		return err
	}
	if r.Used {
		if err := s.Repo.Q.TouchLLMKey(ctx, id); err != nil {
			return err
		}
	}
	if st == db.LLMKeyStatusInvalid && prev.Enabled {
		s.notify(ctx) // key auto-disabled: other analysis replicas must drop it
	}
	return nil
}
