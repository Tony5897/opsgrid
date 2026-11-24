-- Work order notes (Gate 2).

-- +goose Up
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';

CREATE TABLE app.work_order_notes (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid NOT NULL REFERENCES app.organizations (id),
    work_order_id    uuid NOT NULL,
    author_user_id   uuid NOT NULL REFERENCES app.users (id),
    body             text NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT work_order_notes_organization_id_id_key UNIQUE (organization_id, id),
    CONSTRAINT work_order_notes_work_order_fkey
        FOREIGN KEY (organization_id, work_order_id)
        REFERENCES app.work_orders (organization_id, id)
);

CREATE TRIGGER work_order_notes_touch_updated_at
    BEFORE UPDATE ON app.work_order_notes
    FOR EACH ROW
    EXECUTE FUNCTION app.touch_updated_at();

ALTER TABLE app.work_order_notes ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.work_order_notes FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.work_order_notes
    TO opsgrid_app, opsgrid_worker
    USING (organization_id = (SELECT app.current_org_id()))
    WITH CHECK (organization_id = (SELECT app.current_org_id()));

COMMENT ON TABLE app.work_order_notes IS
    'Notes on a work order; composite FK keeps organization_id aligned.';

-- +goose Down
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS app.work_order_notes;
