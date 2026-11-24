-- Append-only audit events (Gate 2). Partitioning deferred; parent table only.

-- +goose Up
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';

CREATE TABLE app.audit_events (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid NOT NULL REFERENCES app.organizations (id),
    actor_user_id    uuid REFERENCES app.users (id),
    entity_type      text NOT NULL,
    entity_id        uuid NOT NULL,
    action           text NOT NULL,
    request_id       text,
    before           jsonb,
    after            jsonb,
    created_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT audit_events_organization_id_id_key UNIQUE (organization_id, id)
);

CREATE INDEX audit_events_organization_id_entity_created_at_idx
    ON app.audit_events (organization_id, entity_type, entity_id, created_at DESC);

REVOKE UPDATE, DELETE ON app.audit_events FROM opsgrid_app, opsgrid_worker;

CREATE TRIGGER audit_events_reject_mutation
    BEFORE UPDATE OR DELETE ON app.audit_events
    FOR EACH ROW
    EXECUTE FUNCTION app.reject_mutation();

ALTER TABLE app.audit_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.audit_events FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.audit_events
    TO opsgrid_app, opsgrid_worker
    USING (organization_id = (SELECT app.current_org_id()))
    WITH CHECK (organization_id = (SELECT app.current_org_id()));

COMMENT ON TABLE app.audit_events IS
    'Append-only audit log; UPDATE/DELETE revoked and blocked by reject_mutation trigger.';

-- +goose Down
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS app.audit_events;
