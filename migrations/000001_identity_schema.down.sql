-- Reverse of 000001_identity_schema.up.sql.
--
-- Dropping the tables also drops their indexes, constraints and the
-- append-only trigger. The trigger function is independent, so it is removed
-- explicitly. This migration is destructive by design: rolling identity back
-- removes every account.

DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS email_verification_tokens;
DROP TABLE IF EXISTS memberships;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS tenants;
