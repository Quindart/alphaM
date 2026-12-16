CREATE TYPE core.llm_key_status AS ENUM ('untested', 'ok', 'cooldown', 'quota_exhausted', 'invalid');

CREATE TABLE core.llm_keys (
  id             uuid PRIMARY KEY,
  provider       text NOT NULL DEFAULT 'anthropic' CHECK (provider IN ('anthropic')),
  label          text NOT NULL CHECK (length(label) BETWEEN 1 AND 60),
  ciphertext     bytea NOT NULL,
  nonce          bytea NOT NULL,
  last4          text NOT NULL,
  priority       integer NOT NULL,
  enabled        boolean NOT NULL DEFAULT true,
  status         core.llm_key_status NOT NULL DEFAULT 'untested',
  cooldown_until timestamptz,
  last_used_at   timestamptz,
  last_error     text NOT NULL DEFAULT '',
  created_by     uuid REFERENCES core.users(id) ON DELETE SET NULL,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX llm_keys_provider_priority_idx ON core.llm_keys (provider, priority);

CREATE TABLE core.llm_usage (
  id                 bigserial PRIMARY KEY,
  key_id             uuid REFERENCES core.llm_keys(id) ON DELETE SET NULL,
  user_id            uuid REFERENCES core.users(id) ON DELETE SET NULL,
  feature            text NOT NULL,
  model              text NOT NULL,
  input_tokens       integer NOT NULL DEFAULT 0,
  output_tokens      integer NOT NULL DEFAULT 0,
  cache_read_tokens  integer NOT NULL DEFAULT 0,
  cache_write_tokens integer NOT NULL DEFAULT 0,
  created_at         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX llm_usage_key_created_idx ON core.llm_usage (key_id, created_at);

CREATE TABLE core.conversations (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid NOT NULL REFERENCES core.users(id) ON DELETE CASCADE,
  title      text NOT NULL DEFAULT '',
  archived   boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX conversations_user_updated_idx ON core.conversations (user_id, archived, updated_at DESC, id DESC);

CREATE TYPE core.message_role AS ENUM ('user', 'assistant');

-- user: Anthropic content blocks (attachments stored as {"type":"alpham_attachment",...} refs).
-- assistant: JSON array of the raw Anthropic messages the turn appended ({role, content}).
CREATE TABLE core.messages (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  conversation_id uuid NOT NULL REFERENCES core.conversations(id) ON DELETE CASCADE,
  seq             integer NOT NULL,
  role            core.message_role NOT NULL,
  content         jsonb NOT NULL,
  ui              jsonb NOT NULL DEFAULT '[]',
  model           text NOT NULL DEFAULT '',
  usage           jsonb NOT NULL DEFAULT '{}',
  key_id          uuid REFERENCES core.llm_keys(id) ON DELETE SET NULL,
  interrupted     boolean NOT NULL DEFAULT false,
  created_at      timestamptz NOT NULL DEFAULT now(),
  UNIQUE (conversation_id, seq)
);

CREATE TABLE core.message_feedback (
  message_id uuid NOT NULL REFERENCES core.messages(id) ON DELETE CASCADE,
  user_id    uuid NOT NULL REFERENCES core.users(id) ON DELETE CASCADE,
  rating     smallint NOT NULL CHECK (rating IN (-1, 1)),
  comment    text NOT NULL DEFAULT '' CHECK (length(comment) <= 1000),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (message_id, user_id)
);

CREATE TABLE core.chat_attachments (
  id              uuid PRIMARY KEY,
  user_id         uuid NOT NULL REFERENCES core.users(id) ON DELETE CASCADE,
  conversation_id uuid REFERENCES core.conversations(id) ON DELETE SET NULL,
  name            text NOT NULL,
  mime            text NOT NULL,
  size            bigint NOT NULL,
  sha256          text NOT NULL,
  path            text NOT NULL,
  created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX chat_attachments_conversation_idx ON core.chat_attachments (conversation_id);
