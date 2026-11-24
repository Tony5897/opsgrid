-- Work orders (Gate 2 core domain).

-- +goose Up
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';

CREATE TABLE app.work_orders (
    id                 uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id    uuid NOT NULL REFERENCES app.organizations (id),
    number             bigint NOT NULL,
    title              text NOT NULL,
    description        text,
    status             text NOT NULL DEFAULT 'draft',
    priority           text NOT NULL DEFAULT 'normal',
    customer_id        uuid NOT NULL,
    site_id            uuid NOT NULL,
    asset_id           uuid,
    location_id        uuid,
    requested_window   tstzrange,
    version            bigint NOT NULL DEFAULT 1,
    search             tsvector GENERATED ALWAYS AS (
        to_tsvector('english', coalesce(title, '') || ' ' || coalesce(description, ''))
    ) STORED,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT work_orders_organization_id_id_key UNIQUE (organization_id, id),
    CONSTRAINT work_orders_organization_id_number_key UNIQUE (organization_id, number),
    CONSTRAINT work_orders_status_check CHECK (status IN (
        'draft', 'scheduled', 'dispatched', 'in_progress', 'blocked', 'completed', 'cancelled'
    )),
    CONSTRAINT work_orders_priority_check CHECK (priority IN ('low', 'normal', 'high', 'urgent')),
    CONSTRAINT work_orders_customer_fkey
        FOREIGN KEY (organization_id, customer_id)
        REFERENCES app.customers (organization_id, id),
    CONSTRAINT work_orders_site_fkey
        FOREIGN KEY (organization_id, site_id)
        REFERENCES app.sites (organization_id, id),
    CONSTRAINT work_orders_asset_fkey
        FOREIGN KEY (organization_id, asset_id)
        REFERENCES app.assets (organization_id, id),
    CONSTRAINT work_orders_location_fkey
        FOREIGN KEY (organization_id, location_id)
        REFERENCES app.locations (organization_id, id)
);

CREATE INDEX work_orders_organization_id_status_priority_created_at_idx
    ON app.work_orders (organization_id, status, priority, created_at DESC);

CREATE INDEX work_orders_organization_id_location_id_status_idx
    ON app.work_orders (organization_id, location_id, status);

CREATE INDEX work_orders_search_gin_idx
    ON app.work_orders USING GIN (search);

CREATE TRIGGER work_orders_touch_updated_at
    BEFORE UPDATE ON app.work_orders
    FOR EACH ROW
    EXECUTE FUNCTION app.touch_updated_at();

ALTER TABLE app.work_orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.work_orders FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.work_orders
    TO opsgrid_app, opsgrid_worker
    USING (organization_id = (SELECT app.current_org_id()))
    WITH CHECK (organization_id = (SELECT app.current_org_id()));

COMMENT ON TABLE app.work_orders IS
    'Field service work orders; per-org number + composite FKs to customers/sites/assets/locations.';

-- +goose Down
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS app.work_orders;
