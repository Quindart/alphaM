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

const sessionKeyPrefix = "session:"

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

func sessKey(id string) string     { return sessionKeyPrefix + id }
func userKey(userID string) string { return "user_sessions:" + userID }

// deleteAllScript removes every session listed for the user, then the index
// set itself. Running as one script makes it atomic with respect to Create.
// KEYS[1] = user index set, ARGV[1] = session key prefix.
var deleteAllScript = redis.NewScript(`
local ids = redis.call('SMEMBERS', KEYS[1])
for _, id in ipairs(ids) do
  redis.call('DEL', ARGV[1] .. id)
end
redis.call('DEL', KEYS[1])
return #ids
`)

// pruneScript drops index entries whose session key no longer exists, so ids of
// idle-expired sessions do not accumulate while the index TTL keeps resetting.
// KEYS[1] = user index set, ARGV[1] = session key prefix.
var pruneScript = redis.NewScript(`
local ids = redis.call('SMEMBERS', KEYS[1])
for _, id in ipairs(ids) do
  if redis.call('EXISTS', ARGV[1] .. id) == 0 then
    redis.call('SREM', KEYS[1], id)
  end
end
return #ids
`)

// setRoleScript rewrites the role on every live session of a user, keeping
// each TTL. Dead ids are pruned from the index instead of being re-created.
// KEYS[1] = user index set, ARGV[1] = session key prefix, ARGV[2] = role.
var setRoleScript = redis.NewScript(`
local ids = redis.call('SMEMBERS', KEYS[1])
for _, id in ipairs(ids) do
  local key = ARGV[1] .. id
  local raw = redis.call('GET', key)
  if not raw then
    redis.call('SREM', KEYS[1], id)
  else
    local sess = cjson.decode(raw)
    sess['role'] = ARGV[2]
    redis.call('SET', key, cjson.encode(sess), 'KEEPTTL')
  end
end
return #ids
`)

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
	b, err := json.Marshal(sess)
	if err != nil {
		return Session{}, err
	}
	if err := pruneScript.Run(ctx, s.rdb, []string{userKey(userID)}, sessionKeyPrefix).Err(); err != nil {
		return Session{}, err
	}
	pipe := s.rdb.TxPipeline()
	pipe.Set(ctx, sessKey(id), b, s.ttl)
	pipe.SAdd(ctx, userKey(userID), id)
	pipe.Expire(ctx, userKey(userID), s.maxAge)
	if _, err := pipe.Exec(ctx); err != nil {
		return Session{}, err
	}
	return sess, nil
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
		if err := s.Delete(ctx, sid); err != nil {
			return Session{}, err
		}
		return Session{}, ErrSessionNotFound
	}
	ttl := s.ttl
	if rest := s.maxAge - age; rest < ttl {
		ttl = rest
	}
	ok, err := s.rdb.Expire(ctx, sessKey(sid), ttl).Result()
	if err != nil {
		return Session{}, err
	}
	if !ok {
		// Key expired or was deleted between GET and EXPIRE.
		return Session{}, ErrSessionNotFound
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
	if err := json.Unmarshal(b, &sess); err != nil {
		return err
	}
	return s.rdb.SRem(ctx, userKey(sess.UserID), sid).Err()
}

func (s *Store) DeleteAllForUser(ctx context.Context, userID string) error {
	return deleteAllScript.Run(ctx, s.rdb, []string{userKey(userID)}, sessionKeyPrefix).Err()
}

func (s *Store) SetRoleForUser(ctx context.Context, userID, role string) error {
	return setRoleScript.Run(ctx, s.rdb, []string{userKey(userID)}, sessionKeyPrefix, role).Err()
}
