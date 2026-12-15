CREATE TYPE core.user_role AS ENUM ('admin', 'user');
CREATE TYPE core.user_status AS ENUM ('active', 'disabled');

CREATE TABLE core.users (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  google_sub    text NOT NULL UNIQUE,
  email         text NOT NULL UNIQUE,
  name          text NOT NULL DEFAULT '',
  avatar_url    text NOT NULL DEFAULT '',
  role          core.user_role NOT NULL DEFAULT 'user',
  status        core.user_status NOT NULL DEFAULT 'active',
  created_at    timestamptz NOT NULL DEFAULT now(),
  last_login_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE core.audit_logs (
  id         bigserial PRIMARY KEY,
  actor_id   uuid REFERENCES core.users(id),
  action     text NOT NULL,
  target_id  uuid,
  metadata   jsonb NOT NULL DEFAULT '{}',
  ip         text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_created_at_idx ON core.audit_logs (created_at DESC);
