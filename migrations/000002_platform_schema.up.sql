-- Platform Phase 2: platform operators and their append-only audit log.
--
-- Platform users are deliberately a different identity space from tenant
-- users: they are provisioned by an operator (cmd/seed-platform-admin), never
-- self-registered, and they authenticate against a separate router with a
-- separate token audience.

CREATE TABLE platform_users (
    id            text PRIMARY KEY CHECK (id LIKE 'pfu-%'),
    email         text NOT NULL CHECK (length(btrim(email)) > 0),
    name          text NOT NULL DEFAULT '',
    password_hash text NOT NULL CHECK (length(password_hash) > 0),
    is_active     boolean NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX platform_users_email_lower_idx ON platform_users (lower(email));

-- Every platform action is recorded here. The table is global and append-only:
-- the application role may INSERT and SELECT but never UPDATE or DELETE. The
-- trigger enforces the same rule for any role that is granted more than the
-- application needs.
CREATE TABLE platform_audit_logs (
    id          text PRIMARY KEY CHECK (id LIKE 'pal-%'),
    actor_id    text,
    actor_email text,
    event_type  text NOT NULL,
    ip_address  text,
    user_agent  text,
    metadata    jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX platform_audit_logs_created_at_idx
    ON platform_audit_logs (created_at DESC);
CREATE INDEX platform_audit_logs_actor_idx
    ON platform_audit_logs (actor_id, created_at DESC);
CREATE INDEX platform_audit_logs_event_type_idx
    ON platform_audit_logs (event_type, created_at DESC);

CREATE OR REPLACE FUNCTION platform_audit_logs_append_only()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'platform_audit_logs is append-only';
END;
$$;

CREATE TRIGGER platform_audit_logs_no_update
    BEFORE UPDATE OR DELETE ON platform_audit_logs
    FOR EACH ROW
    EXECUTE FUNCTION platform_audit_logs_append_only();

DO $$
DECLARE
    runtime_role text := current_setting('app.role', true);
BEGIN
    IF runtime_role IS NOT NULL AND runtime_role <> ''
       AND EXISTS (SELECT 1 FROM pg_roles WHERE rolname = runtime_role) THEN
        EXECUTE format(
            'GRANT SELECT, INSERT, UPDATE ON platform_users TO %I',
            runtime_role
        );
        EXECUTE format(
            'GRANT SELECT, INSERT ON platform_audit_logs TO %I',
            runtime_role
        );
        EXECUTE format(
            'REVOKE UPDATE, DELETE ON platform_audit_logs FROM %I',
            runtime_role
        );
    END IF;
END
$$;
