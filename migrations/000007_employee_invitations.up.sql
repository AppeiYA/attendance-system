ALTER TABLE branches
    ADD CONSTRAINT branches_id_tenant_unique UNIQUE (id, tenant_id);
ALTER TABLE departments
    ADD CONSTRAINT departments_id_tenant_unique UNIQUE (id, tenant_id);

CREATE TABLE employees (
    id                      text PRIMARY KEY CHECK (id LIKE 'emp-%'),
    tenant_id               uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    membership_id           text NOT NULL UNIQUE CHECK (membership_id LIKE 'mem-%'),
    branch_id               text,
    department_id           text,
    manager_id              text,
    employee_code           text NOT NULL CHECK (length(btrim(employee_code)) > 0),
    job_title               text NOT NULL CHECK (length(btrim(job_title)) > 0),
    employment_type         text NOT NULL CHECK (employment_type IN ('FULL_TIME', 'PART_TIME', 'CONTRACT', 'INTERN')),
    employment_start_date   timestamptz NOT NULL,
    work_mode               text NOT NULL CHECK (work_mode IN ('OFFICE', 'REMOTE', 'HYBRID', 'FIELD')),
    status                  text NOT NULL CHECK (status IN ('INVITED', 'ACTIVE', 'ON_LEAVE', 'SUSPENDED', 'DEACTIVATED')),
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, tenant_id),
    FOREIGN KEY (branch_id, tenant_id) REFERENCES branches (id, tenant_id),
    FOREIGN KEY (department_id, tenant_id) REFERENCES departments (id, tenant_id),
    FOREIGN KEY (manager_id, tenant_id) REFERENCES employees (id, tenant_id)
);

CREATE UNIQUE INDEX employees_tenant_employee_code_lower_idx
    ON employees (tenant_id, lower(employee_code));
CREATE INDEX employees_tenant_created_at_idx
    ON employees (tenant_id, created_at DESC, id);

CREATE TABLE employee_invitations (
    id            text PRIMARY KEY CHECK (id LIKE 'eiv-%'),
    tenant_id     uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    membership_id text NOT NULL UNIQUE CHECK (membership_id LIKE 'mem-%')
        REFERENCES employees (membership_id) DEFERRABLE INITIALLY DEFERRED,
    invited_by    text NOT NULL REFERENCES memberships (id),
    email         text NOT NULL CHECK (email = lower(btrim(email)) AND length(email) > 0),
    token_hash    text NOT NULL UNIQUE CHECK (token_hash ~ '^[0-9a-f]{64}$'),
    status        text NOT NULL CHECK (status IN ('PENDING', 'DELIVERED', 'FAILED', 'ACCEPTED', 'REVOKED', 'EXPIRED')),
    expires_at    timestamptz NOT NULL,
    accepted_at   timestamptz,
    revoked_at    timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now(),
    CHECK (
        (status = 'ACCEPTED' AND accepted_at IS NOT NULL AND revoked_at IS NULL)
        OR (status = 'REVOKED' AND revoked_at IS NOT NULL AND accepted_at IS NULL)
        OR (status NOT IN ('ACCEPTED', 'REVOKED') AND accepted_at IS NULL AND revoked_at IS NULL)
    )
);

CREATE UNIQUE INDEX uq_invitation_email_live
    ON employee_invitations (tenant_id, lower(email))
    WHERE status IN ('PENDING', 'DELIVERED', 'ACCEPTED');
CREATE INDEX employee_invitations_tenant_created_at_idx
    ON employee_invitations (tenant_id, created_at DESC, id);

ALTER TABLE employees ENABLE ROW LEVEL SECURITY;
ALTER TABLE employees FORCE ROW LEVEL SECURITY;
CREATE POLICY employees_tenant_isolation ON employees
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid)
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);

ALTER TABLE employee_invitations ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_invitations FORCE ROW LEVEL SECURITY;
CREATE POLICY employee_invitations_tenant_isolation ON employee_invitations
    USING (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid)
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant', true), '')::uuid);
CREATE POLICY employee_invitations_token_lookup ON employee_invitations
    FOR SELECT
    USING (token_hash = NULLIF(current_setting('app.invitation_token_hash', true), ''));
