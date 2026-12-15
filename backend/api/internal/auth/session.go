package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrSessionNotFound = errors.New("session not found")

type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Role      string    `json:"role"`
	IP        string    `json:"ip"`
	UA        string    `json:"ua"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	rdb    redis.UniversalClient
	ttl    time.Duration
	maxAge time.Duration
	Now    func() time.Time
}

func NewStore(rdb redis.UniversalClient, ttl, maxAge time.Duration) *Store {
	return &Store{rdb: rdb, ttl: ttl, maxAge: maxAge, Now: time.Now}
}

func sessKey(id string) string     { return "session:" + id }
func userKey(userID string) string { return "user_sessions:" + userID }

func randomID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *Store) Create(ctx context.Context, userID, role, ip, ua string) (Session, error) {
	id, err := randomID()
	if err != nil {
		return Session{}, err
	}
	sess := Session{ID: id, UserID: userID, Role: role, IP: ip, UA: ua, CreatedAt: s.Now().UTC()}
	b, _ := json.Marshal(sess)
	pipe := s.rdb.TxPipeline()
	pipe.Set(ctx, sessKey(id), b, s.ttl)
	pipe.SAdd(ctx, userKey(userID), id)
	pipe.Expire(ctx, userKey(userID), s.maxAge)
	_, err = pipe.Exec(ctx)
	return sess, err
}

func (s *Store) Get(ctx context.Context, sid string) (Session, error) {
	if sid == "" {
		return Session{}, ErrSessionNotFound
	}
	b, err := s.rdb.Get(ctx, sessKey(sid)).Bytes()
	if errors.Is(err, redis.Nil) {
		return Session{}, ErrSessionNotFound
	}
	if err != nil {
		return Session{}, err
	}
	var sess Session
	if err := json.Unmarshal(b, &sess); err != nil {
		return Session{}, err
	}
	age := s.Now().Sub(sess.CreatedAt)
	if age >= s.maxAge {
		_ = s.Delete(ctx, sid)
		return Session{}, ErrSessionNotFound
	}
	ttl := s.ttl
	if rest := s.maxAge - age; rest < ttl {
		ttl = rest
	}
	if err := s.rdb.Expire(ctx, sessKey(sid), ttl).Err(); err != nil {
		return Session{}, err
	}
	return sess, nil
}

func (s *Store) Delete(ctx context.Context, sid string) error {
	b, err := s.rdb.GetDel(ctx, sessKey(sid)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil {
		return err
	}
	var sess Session
	if json.Unmarshal(b, &sess) == nil {
		s.rdb.SRem(ctx, userKey(sess.UserID), sid)
	}
	return nil
}

func (s *Store) DeleteAllForUser(ctx context.Context, userID string) error {
	ids, err := s.rdb.SMembers(ctx, userKey(userID)).Result()
	if err != nil {
		return err
	}
	keys := []string{userKey(userID)}
	for _, id := range ids {
		keys = append(keys, sessKey(id))
	}
	return s.rdb.Del(ctx, keys...).Err()
}

func (s *Store) SetRoleForUser(ctx context.Context, userID, role string) error {
	ids, err := s.rdb.SMembers(ctx, userKey(userID)).Result()
	if err != nil {
		return err
	}
	for _, id := range ids {
		b, err := s.rdb.Get(ctx, sessKey(id)).Bytes()
		if err != nil {
			continue
		}
		var sess Session
		if json.Unmarshal(b, &sess) != nil {
			continue
		}
		sess.Role = role
		nb, _ := json.Marshal(sess)
		s.rdb.Set(ctx, sessKey(id), nb, redis.KeepTTL)
	}
	return nil
}
