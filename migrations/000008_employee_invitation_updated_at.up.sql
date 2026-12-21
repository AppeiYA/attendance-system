ALTER TABLE employee_invitations
    ADD COLUMN updated_at timestamptz;

UPDATE employee_invitations
SET updated_at = created_at;

ALTER TABLE employee_invitations
    ALTER COLUMN updated_at SET DEFAULT now(),
    ALTER COLUMN updated_at SET NOT NULL;