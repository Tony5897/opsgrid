-- Idempotency keys for mutating commands (Gate 2 / ADR concurrency).

-- +goose Up
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';

CREATE TABLE app.idempotency_keys (
    organization_id      uuid NOT NULL REFERENCES app.organizations (id),
    actor_user_id        uuid NOT NULL REFERENCES app.users (id),
    operation            text NOT NULL,
    idempotency_key      text NOT NULL,
    request_fingerprint  bytea NOT NULL,
    state                text NOT NULL,
    response_status      integer,
    response_body        jsonb,
    created_at           timestamptz NOT NULL DEFAULT now(),
    expires_at           timestamptz NOT NULL,
    PRIMARY KEY (organization_id, actor_user_id, operation, idempotency_key),
    CONSTRAINT idempotency_keys_state_check CHECK (state IN ('in_flight', 'completed'))
);

ALTER TABLE app.idempotency_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.idempotency_keys FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.idempotency_keys
    TO opsgrid_app, opsgrid_worker
    USING (organization_id = (SELECT app.current_org_id()))
    WITH CHECK (organization_id = (SELECT app.current_org_id()));

COMMENT ON TABLE app.idempotency_keys IS
    'Per-actor operation idempotency; claim+complete in the same business transaction.';

-- +goose Down
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS app.idempotency_keys;
