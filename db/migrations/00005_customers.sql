-- Customers and contacts (Gate 2 core domain).

-- +goose Up
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';

CREATE TABLE app.customers (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid NOT NULL REFERENCES app.organizations (id),
    name             text NOT NULL,
    status           text NOT NULL DEFAULT 'active',
    version          bigint NOT NULL DEFAULT 1,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT customers_organization_id_id_key UNIQUE (organization_id, id),
    CONSTRAINT customers_status_check CHECK (status IN ('active', 'inactive'))
);

CREATE INDEX customers_organization_id_name_idx
    ON app.customers (organization_id, name);

CREATE TRIGGER customers_touch_updated_at
    BEFORE UPDATE ON app.customers
    FOR EACH ROW
    EXECUTE FUNCTION app.touch_updated_at();

ALTER TABLE app.customers ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.customers FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.customers
    TO opsgrid_app, opsgrid_worker
    USING (organization_id = (SELECT app.current_org_id()))
    WITH CHECK (organization_id = (SELECT app.current_org_id()));

COMMENT ON TABLE app.customers IS
    'Tenant customers; UNIQUE(organization_id, id) anchors composite FKs from contacts/sites/work orders.';

CREATE TABLE app.customer_contacts (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id  uuid NOT NULL REFERENCES app.organizations (id),
    customer_id      uuid NOT NULL,
    name             text NOT NULL,
    email            citext,
    phone            text,
    title            text,
    is_primary       boolean NOT NULL DEFAULT false,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT customer_contacts_organization_id_id_key UNIQUE (organization_id, id),
    CONSTRAINT customer_contacts_customer_fkey
        FOREIGN KEY (organization_id, customer_id)
        REFERENCES app.customers (organization_id, id)
);

CREATE TRIGGER customer_contacts_touch_updated_at
    BEFORE UPDATE ON app.customer_contacts
    FOR EACH ROW
    EXECUTE FUNCTION app.touch_updated_at();

ALTER TABLE app.customer_contacts ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.customer_contacts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.customer_contacts
    TO opsgrid_app, opsgrid_worker
    USING (organization_id = (SELECT app.current_org_id()))
    WITH CHECK (organization_id = (SELECT app.current_org_id()));

COMMENT ON TABLE app.customer_contacts IS
    'Contacts for a customer; composite FK enforces same-tenant customer_id.';

-- +goose Down
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS app.customer_contacts;
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS app.customers;
