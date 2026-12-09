-- Identity Phase 1: users, tenants, memberships and one-time tokens.
--
-- These tables are deliberately global: users and memberships do not belong to
-- a single tenant, so they have no tenant_id RLS policy. Tenant isolation
-- starts at the tables that carry a tenant_id, and every identity lookup keeps
-- the tenant-scoped branch explicit.

CREATE TABLE tenants (
    id         uuid PRIMARY KEY,
    name       text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 120),
    slug       text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$'),
    status     text NOT NULL DEFAULT 'active'
               CHECK (status IN ('active', 'suspended', 'inactive')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id                text PRIMARY KEY CHECK (id LIKE 'usr-%'),
    email             text NOT NULL CHECK (length(btrim(email)) > 0),
    first_name        text NOT NULL CHECK (length(btrim(first_name)) > 0),
    last_name         text NOT NULL CHECK (length(btrim(last_name)) > 0),
    phone_number      text,
    password_hash     text NOT NULL CHECK (length(password_hash) > 0),
    is_email_verified boolean NOT NULL DEFAULT false,
    is_active         boolean NOT NULL DEFAULT true,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);

-- Email is compared case-insensitively. The unique functional index is both
-- the duplicate-account guard and the lookup index.
CREATE UNIQUE INDEX users_email_lower_idx ON users (lower(email));

CREATE TABLE memberships (
    id         text PRIMARY KEY CHECK (id LIKE 'mem-%'),
    user_id    text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    tenant_id  uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    role       text NOT NULL CHECK (role IN ('owner', 'admin', 'manager', 'member')),
    is_active  boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, tenant_id)
);

CREATE INDEX memberships_user_id_idx ON memberships (user_id);
CREATE INDEX memberships_tenant_id_idx ON memberships (tenant_id);

-- Only the SHA-256 hash of a verification token is stored. The raw token is
-- returned to the caller once by the email adapter and is never logged.
CREATE TABLE email_verification_tokens (
    id         text PRIMARY KEY CHECK (id LIKE 'evt-%'),
    user_id    text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE CHECK (token_hash ~ '^[0-9a-f]{64}$'),
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX email_verification_tokens_user_idx
    ON email_verification_tokens (user_id, created_at DESC);

CREATE TABLE password_reset_tokens (
    id         text PRIMARY KEY CHECK (id LIKE 'prt-%'),
    user_id    text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE CHECK (token_hash ~ '^[0-9a-f]{64}$'),
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX password_reset_tokens_user_idx
    ON password_reset_tokens (user_id, created_at DESC);

-- The runtime role is provisioned outside migrations. Its name is supplied by
-- the migration connection through app.role; migrations never create roles or
-- credentials. Default privileges apply to future objects created by this
-- migration owner.
DO $$
DECLARE
    runtime_role text := current_setting('app.role', true);
BEGIN
    IF runtime_role IS NULL OR runtime_role = '' THEN
        RAISE EXCEPTION 'app.role must be set on the migration connection';
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = runtime_role) THEN
        RAISE EXCEPTION 'application role % does not exist', runtime_role;
    END IF;

    EXECUTE format('GRANT USAGE ON SCHEMA public TO %I', runtime_role);
    EXECUTE format(
        'GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO %I',
        runtime_role
    );
    EXECUTE format(
        'GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO %I',
        runtime_role
    );
    EXECUTE format(
        'ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I',
        runtime_role
    );
    EXECUTE format(
        'ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO %I',
        runtime_role
    );
END
$$;
