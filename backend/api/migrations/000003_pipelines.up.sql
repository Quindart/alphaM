CREATE TABLE core.integration_providers (
  id              text PRIMARY KEY CHECK (id ~ '^[a-z][a-z0-9_]{1,40}$'),
  label           text NOT NULL,
  category        text NOT NULL,
  schema          jsonb NOT NULL,
  config          jsonb NOT NULL DEFAULT '{}',
  enabled         boolean NOT NULL DEFAULT true,
  health          text NOT NULL DEFAULT 'untested' CHECK (health IN ('untested', 'ok', 'error')),
  last_checked_at timestamptz,
  last_latency_ms integer,
  last_error      text NOT NULL DEFAULT '',
  updated_by      uuid REFERENCES core.users(id) ON DELETE SET NULL,
  updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE core.integration_secrets (
  provider_id text NOT NULL REFERENCES core.integration_providers(id) ON DELETE CASCADE,
  field       text NOT NULL,
  ciphertext  bytea NOT NULL,
  nonce       bytea NOT NULL,
  last4       text NOT NULL,
  updated_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (provider_id, field)
);

CREATE TABLE core.pipelines (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  slug             text NOT NULL UNIQUE CHECK (slug ~ '^[a-z][a-z0-9_]{2,40}$'),
  title            text NOT NULL CHECK (length(title) BETWEEN 1 AND 120),
  description      text NOT NULL DEFAULT '' CHECK (length(description) <= 1000),
  enabled_for_chat boolean NOT NULL DEFAULT false,
  graph            jsonb NOT NULL,
  version          integer NOT NULL DEFAULT 1,
  updated_by       uuid REFERENCES core.users(id) ON DELETE SET NULL,
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE core.pipeline_runs (
  id               uuid PRIMARY KEY,
  pipeline_id      uuid NOT NULL REFERENCES core.pipelines(id) ON DELETE CASCADE,
  pipeline_version integer NOT NULL,
  trigger          text NOT NULL CHECK (trigger IN ('manual', 'chat')),
  conversation_id  uuid REFERENCES core.conversations(id) ON DELETE SET NULL,
  user_id          uuid REFERENCES core.users(id) ON DELETE SET NULL,
  params           jsonb NOT NULL DEFAULT '{}',
  status           text NOT NULL DEFAULT 'running' CHECK (status IN ('running', 'ok', 'partial', 'error', 'cancelled')),
  node_results     jsonb NOT NULL DEFAULT '{}',
  error            text NOT NULL DEFAULT '',
  started_at       timestamptz NOT NULL DEFAULT now(),
  finished_at      timestamptz
);
CREATE INDEX pipeline_runs_pipeline_started_idx ON core.pipeline_runs (pipeline_id, started_at DESC);
