CREATE TABLE branches (
    id              text PRIMARY KEY CHECK (id LIKE 'obr-%'),
    tenant_id       uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    name            text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 200),
    city            text NOT NULL CHECK (length(btrim(city)) > 0),
    state           text NOT NULL CHECK (length(btrim(state)) > 0),
    country_code    char(2) NOT NULL,
    address_line1   text NOT NULL CHECK (length(btrim(address_line1)) > 0),
    address_line2   text,
    latitude        double precision NOT NULL CHECK (latitude BETWEEN -90 AND 90),
    longitude       double precision NOT NULL CHECK (longitude BETWEEN -180 AND 180),
    geofence_radius integer NOT NULL CHECK (geofence_radius > 0),
    timezone        text NOT NULL CHECK (length(btrim(timezone)) > 0),
    is_active       boolean NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX branches_tenant_name_lower_idx ON branches (tenant_id, lower(name));
CREATE INDEX branches_tenant_created_at_idx ON branches (tenant_id, created_at DESC, id);

ALTER TABLE branches ENABLE ROW LEVEL SECURITY;
ALTER TABLE branches FORCE ROW LEVEL SECURITY;
CREATE POLICY branches_tenant_isolation ON branches
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid)
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);
