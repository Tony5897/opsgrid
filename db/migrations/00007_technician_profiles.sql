-- Technician profiles (Gate 2); assignments arrive in Gate 3.

-- +goose Up
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '60s';

CREATE TABLE app.technician_profiles (
    id                uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id   uuid NOT NULL REFERENCES app.organizations (id),
    user_id           uuid NOT NULL REFERENCES app.users (id),
    skills            text[] NOT NULL DEFAULT '{}',
    home_location_id  uuid,
    color             text,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT technician_profiles_organization_id_id_key UNIQUE (organization_id, id),
    CONSTRAINT technician_profiles_organization_id_user_id_key UNIQUE (organization_id, user_id),
    CONSTRAINT technician_profiles_home_location_fkey
        FOREIGN KEY (organization_id, home_location_id)
        REFERENCES app.locations (organization_id, id)
);

CREATE TRIGGER technician_profiles_touch_updated_at
    BEFORE UPDATE ON app.technician_profiles
    FOR EACH ROW
    EXECUTE FUNCTION app.touch_updated_at();

ALTER TABLE app.technician_profiles ENABLE ROW LEVEL SECURITY;
ALTER TABLE app.technician_profiles FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON app.technician_profiles
    TO opsgrid_app, opsgrid_worker
    USING (organization_id = (SELECT app.current_org_id()))
    WITH CHECK (organization_id = (SELECT app.current_org_id()));

COMMENT ON TABLE app.technician_profiles IS
    'Per-org technician metadata; home_location_id nullable (composite FK skipped when NULL).';

-- +goose Down
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS app.technician_profiles;
