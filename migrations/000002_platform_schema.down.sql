-- Reverse of 000002_platform_schema.up.sql. Destructive: removes every
-- platform operator and audit row.

DROP TRIGGER IF EXISTS platform_audit_logs_no_update ON platform_audit_logs;
DROP FUNCTION IF EXISTS platform_audit_logs_append_only();

DROP TABLE IF EXISTS platform_audit_logs;
DROP TABLE IF EXISTS platform_users;
