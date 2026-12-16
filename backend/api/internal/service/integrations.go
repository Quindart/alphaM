package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"

	"github.com/alpham/api/internal/repository"
	"github.com/alpham/api/internal/repository/db"
	"github.com/alpham/api/internal/secrets"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
)

var ErrProviderNotFound = errors.New("provider not found")

const maxSecretLen = 8192

type FieldSpec struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Help     string   `json:"help,omitempty"`
	Default  any      `json:"default,omitempty"`
	Options  []string `json:"options,omitempty"`
}

type ProviderSchema struct {
	ID           string      `json:"id"`
	Label        string      `json:"label"`
	Category     string      `json:"category"`
	Capabilities []string    `json:"capabilities"`
	Fields       []FieldSpec `json:"fields"`
}

func (s ProviderSchema) field(key string) (FieldSpec, bool) {
	for _, f := range s.Fields {
		if f.Key == key {
			return f, true
		}
	}
	return FieldSpec{}, false
}

func isSecret(t string) bool { return t == "secret" || t == "secret_multiline" }

type ConfigError struct{ Field, Msg string }

func (e *ConfigError) Error() string { return e.Field + ": " + e.Msg }

type ProviderView struct {
	Row         db.IntegrationProvider
	Schema      ProviderSchema
	Config      map[string]any
	SecretLast4 map[string]string
	State       string // disabled | needs_key | ready | error
}

type PlainProvider struct {
	ID      string
	Enabled bool
	Config  map[string]any
}

type SaveInput struct {
	Config  map[string]any
	Secrets map[string]*string // nil value = delete, "" = keep, other = set
	Enabled *bool
}

type Integrations struct {
	Repo  *repository.Repo
	Box   *secrets.Box
	Redis *redis.Client
}

func secretAAD(id, field string) []byte { return []byte("integration:" + id + ":" + field) }

func (s *Integrations) notify(ctx context.Context, id string) {
	if s.Redis != nil {
		_ = s.Redis.Publish(ctx, ChangedChannel, `{"provider":"`+id+`"}`).Err()
	}
}

func (s *Integrations) RegisterSchemas(ctx context.Context, schemas []ProviderSchema) error {
	for _, sc := range schemas {
		b, err := json.Marshal(sc)
		if err != nil {
			return err
		}
		if err := s.Repo.Q.UpsertProviderSchema(ctx, db.UpsertProviderSchemaParams{ID: sc.ID, Label: sc.Label,
			Category: sc.Category, Schema: b}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Integrations) view(row db.IntegrationProvider, secs []db.IntegrationSecret) (ProviderView, error) {
	v := ProviderView{Row: row, Config: map[string]any{}, SecretLast4: map[string]string{}}
	if err := json.Unmarshal(row.Schema, &v.Schema); err != nil {
		return v, err
	}
	if err := json.Unmarshal(row.Config, &v.Config); err != nil {
		return v, err
	}
	for _, sec := range secs {
		v.SecretLast4[sec.Field] = sec.Last4
	}
	v.State = "ready"
	switch {
	case !row.Enabled:
		v.State = "disabled"
	case s.missingRequired(v):
		v.State = "needs_key"
	case row.Health == "error":
		v.State = "error"
	}
	return v, nil
}

func (s *Integrations) missingRequired(v ProviderView) bool {
	for _, f := range v.Schema.Fields {
		if !f.Required {
			continue
		}
		if isSecret(f.Type) {
			if v.SecretLast4[f.Key] == "" {
				return true
			}
		} else if val, ok := v.Config[f.Key]; (!ok || val == "" || val == nil) && f.Default == nil {
			return true
		}
	}
	return false
}

func (s *Integrations) get(ctx context.Context, id string) (db.IntegrationProvider, error) {
	row, err := s.Repo.Q.GetProvider(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, ErrProviderNotFound
	}
	return row, err
}

func (s *Integrations) Get(ctx context.Context, id string) (ProviderView, error) {
	row, err := s.get(ctx, id)
	if err != nil {
		return ProviderView{}, err
	}
	secs, err := s.Repo.Q.ListProviderSecrets(ctx, id)
	if err != nil {
		return ProviderView{}, err
	}
	return s.view(row, secs)
}

func (s *Integrations) List(ctx context.Context) ([]ProviderView, error) {
	rows, err := s.Repo.Q.ListProviders(ctx)
	if err != nil {
		return nil, err
	}
	all, err := s.Repo.Q.ListAllProviderSecrets(ctx)
	if err != nil {
		return nil, err
	}
	byProv := map[string][]db.IntegrationSecret{}
	for _, sec := range all {
		byProv[sec.ProviderID] = append(byProv[sec.ProviderID], sec)
	}
	out := make([]ProviderView, 0, len(rows))
	for _, r := range rows {
		v, err := s.view(r, byProv[r.ID])
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func checkValue(f FieldSpec, v any) (any, error) {
	bad := func(msg string) (any, error) { return nil, &ConfigError{Field: f.Key, Msg: msg} }
	switch f.Type {
	case "string":
		sv, ok := v.(string)
		if !ok || len(sv) > 500 {
			return bad("phải là chuỗi tối đa 500 ký tự")
		}
		return strings.TrimSpace(sv), nil
	case "url":
		sv, ok := v.(string)
		u, err := url.Parse(strings.TrimSpace(sv))
		if !ok || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return bad("phải là URL http(s)")
		}
		return u.String(), nil
	case "int":
		fv, ok := v.(float64)
		if !ok || fv != math.Trunc(fv) || math.Abs(fv) > 1e9 {
			return bad("phải là số nguyên")
		}
		return fv, nil
	case "enum":
		sv, ok := v.(string)
		for _, o := range f.Options {
			if ok && sv == o {
				return sv, nil
			}
		}
		return bad("giá trị không nằm trong danh sách")
	case "list":
		arr, ok := v.([]any)
		if !ok || len(arr) > 50 {
			return bad("phải là danh sách tối đa 50 mục")
		}
		out := make([]any, 0, len(arr))
		for _, it := range arr {
			sv, ok := it.(string)
			if !ok || len(sv) > 500 {
				return bad("mỗi mục phải là chuỗi")
			}
			if sv = strings.TrimSpace(sv); sv != "" {
				out = append(out, sv)
			}
		}
		return out, nil
	}
	return bad("kiểu trường không hỗ trợ")
}

// merge validates in against the schema and returns the new plain config and secret changes.
func merge(sc ProviderSchema, current map[string]any, in SaveInput) (map[string]any, map[string]*string, error) {
	cfg := map[string]any{}
	for k, v := range current {
		cfg[k] = v
	}
	for k, v := range in.Config {
		f, ok := sc.field(k)
		if !ok || isSecret(f.Type) {
			return nil, nil, &ConfigError{Field: k, Msg: "trường không tồn tại"}
		}
		if v == nil {
			delete(cfg, k)
			continue
		}
		cv, err := checkValue(f, v)
		if err != nil {
			return nil, nil, err
		}
		cfg[k] = cv
	}
	changes := map[string]*string{}
	for k, v := range in.Secrets {
		f, ok := sc.field(k)
		if !ok || !isSecret(f.Type) {
			return nil, nil, &ConfigError{Field: k, Msg: "không phải trường bí mật"}
		}
		if v != nil {
			t := strings.TrimSpace(*v)
			if t == "" {
				continue
			}
			if len(t) > maxSecretLen {
				return nil, nil, &ConfigError{Field: k, Msg: "quá dài"}
			}
			v = &t
		}
		changes[k] = v
	}
	return cfg, changes, nil
}

func last4(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) < 8 {
		return ""
	}
	return string(r[len(r)-4:])
}

func actorUUID(actorID string) pgtype.UUID {
	var u pgtype.UUID
	if actorID != "" {
		_ = u.Scan(actorID)
	}
	return u
}

func (s *Integrations) Save(ctx context.Context, id, actorID string, in SaveInput) (ProviderView, error) {
	if s.Box == nil {
		return ProviderView{}, secrets.ErrNotConfigured
	}
	tx, err := s.Repo.Pool.Begin(ctx)
	if err != nil {
		return ProviderView{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.Repo.Q.WithTx(tx)
	row, err := q.GetProviderForUpdate(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProviderView{}, ErrProviderNotFound
	}
	if err != nil {
		return ProviderView{}, err
	}
	cur, err := s.view(row, nil)
	if err != nil {
		return ProviderView{}, err
	}
	cfg, changes, err := merge(cur.Schema, cur.Config, in)
	if err != nil {
		return ProviderView{}, err
	}
	enabled := row.Enabled
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	cfgJSON, err := json.Marshal(cfg)
	if err != nil {
		return ProviderView{}, err
	}
	if _, err := q.UpdateProviderConfig(ctx, db.UpdateProviderConfigParams{ID: id, Config: cfgJSON, Enabled: enabled,
		UpdatedBy: actorUUID(actorID)}); err != nil {
		return ProviderView{}, err
	}
	for field, v := range changes {
		if v == nil {
			if err := q.DeleteProviderSecret(ctx, db.DeleteProviderSecretParams{ProviderID: id, Field: field}); err != nil {
				return ProviderView{}, err
			}
			continue
		}
		ct, nonce, err := s.Box.Seal([]byte(*v), secretAAD(id, field))
		if err != nil {
			return ProviderView{}, err
		}
		if err := q.UpsertProviderSecret(ctx, db.UpsertProviderSecretParams{ProviderID: id, Field: field,
			Ciphertext: ct, Nonce: nonce, Last4: last4(*v)}); err != nil {
			return ProviderView{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return ProviderView{}, err
	}
	s.notify(ctx, id)
	return s.Get(ctx, id)
}

func (s *Integrations) SetEnabled(ctx context.Context, id, actorID string, enabled bool) (ProviderView, error) {
	if _, err := s.get(ctx, id); err != nil {
		return ProviderView{}, err
	}
	if _, err := s.Repo.Q.SetProviderEnabled(ctx, db.SetProviderEnabledParams{ID: id, Enabled: enabled,
		UpdatedBy: actorUUID(actorID)}); err != nil {
		return ProviderView{}, err
	}
	s.notify(ctx, id)
	return s.Get(ctx, id)
}

func (s *Integrations) decrypt(id string, sec db.IntegrationSecret) (string, error) {
	pt, err := s.Box.Open(sec.Ciphertext, sec.Nonce, secretAAD(id, sec.Field))
	if err != nil {
		return "", err
	}
	return string(pt), nil
}

// Draft returns the config a connection test should use: saved values overlaid with the draft.
func (s *Integrations) Draft(ctx context.Context, id string, in SaveInput) (map[string]any, error) {
	if s.Box == nil {
		return nil, secrets.ErrNotConfigured
	}
	cur, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	cfg, changes, err := merge(cur.Schema, cur.Config, in)
	if err != nil {
		return nil, err
	}
	secs, err := s.Repo.Q.ListProviderSecrets(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, sec := range secs {
		pt, err := s.decrypt(id, sec)
		if err != nil {
			return nil, fmt.Errorf("provider %s: %w", id, err)
		}
		cfg[sec.Field] = pt
	}
	for field, v := range changes {
		if v == nil {
			delete(cfg, field)
		} else {
			cfg[field] = *v
		}
	}
	return cfg, nil
}

// PlainAll returns every provider with decrypted secrets merged into its config (for analysis only).
// A secret that cannot be decrypted is left out and the provider is marked as errored.
func (s *Integrations) PlainAll(ctx context.Context) ([]PlainProvider, error) {
	if s.Box == nil {
		return nil, secrets.ErrNotConfigured
	}
	views, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	all, err := s.Repo.Q.ListAllProviderSecrets(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PlainProvider, 0, len(views))
	for _, v := range views {
		cfg := map[string]any{}
		for k, val := range v.Config {
			cfg[k] = val
		}
		for _, sec := range all {
			if sec.ProviderID != v.Row.ID {
				continue
			}
			pt, err := s.decrypt(v.Row.ID, sec)
			if err != nil {
				_ = s.RecordHealth(ctx, v.Row.ID, false, 0, "không đọc được secret (sai INTEGRATIONS_MASTER_KEY?)")
				continue
			}
			cfg[sec.Field] = pt
		}
		out = append(out, PlainProvider{ID: v.Row.ID, Enabled: v.Row.Enabled, Config: cfg})
	}
	return out, nil
}

func (s *Integrations) RecordHealth(ctx context.Context, id string, ok bool, latencyMs int32, msg string) error {
	health := "ok"
	if !ok {
		health = "error"
	}
	if r := []rune(msg); len(r) > 300 {
		msg = string(r[:300])
	}
	lat := pgtype.Int4{Int32: latencyMs, Valid: ok}
	return s.Repo.Q.RecordProviderHealth(ctx, db.RecordProviderHealthParams{ID: id, Health: health,
		LastLatencyMs: lat, LastError: msg})
}
