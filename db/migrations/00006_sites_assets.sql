-- Sites and assets (Gate 2 core domain).

-- +goose Up
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';

CREATE TABLE app.sites (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid NOT NULL REFERENCES app.organizations (id),
    customer_id      uuid NOT NULL,
    name             text NOT NULL,
    timezone         text NOT NULL,
    address_line1    text,
    address_line2    text,
    city             text,
    region           text,
    postal_code      text,
    country          text,
    version          bigint NOT NULL DEFAULT 1,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT sites_organization_id_id_key UNIQUE (organization_id, id),
    CONSTRAINT sites_customer_fkey
        FOREIGN KEY (organization_id, customer_id)
        REFERENCES app.customers (organization_id, id)
);

CREATE INDEX sites_organization_id_customer_id_idx
    ON app.sites (organization_id, customer_id);

CREATE TRIGGER sites_touch_updated_at
    BEFORE UPDATE ON app.sites
    FOR EACH ROW
    EXECUTE FUNCTION app.touch_updated_at();

ALTER TABLE app.sites ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.sites FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.sites
    TO opsgrid_app, opsgrid_worker
    USING (organization_id = (SELECT app.current_org_id()))
    WITH CHECK (organization_id = (SELECT app.current_org_id()));

COMMENT ON TABLE app.sites IS
    'Customer sites; composite FK to customers keeps organization_id aligned.';

CREATE TABLE app.assets (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid NOT NULL REFERENCES app.organizations (id),
    site_id          uuid NOT NULL,
    name             text NOT NULL,
    status           text NOT NULL DEFAULT 'active',
    version          bigint NOT NULL DEFAULT 1,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT assets_organization_id_id_key UNIQUE (organization_id, id),
    CONSTRAINT assets_status_check CHECK (status IN ('active', 'inactive', 'retired')),
    CONSTRAINT assets_site_fkey
        FOREIGN KEY (organization_id, site_id)
        REFERENCES app.sites (organization_id, id)
);

CREATE TRIGGER assets_touch_updated_at
    BEFORE UPDATE ON app.assets
    FOR EACH ROW
    EXECUTE FUNCTION app.touch_updated_at();

ALTER TABLE app.assets ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.assets FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.assets
    TO opsgrid_app, opsgrid_worker
    USING (organization_id = (SELECT app.current_org_id()))
    WITH CHECK (organization_id = (SELECT app.current_org_id()));

COMMENT ON TABLE app.assets IS
    'Equipment/assets at a site; composite FK to sites keeps organization_id aligned.';

-- +goose Down
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS app.assets;
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS app.sites;
