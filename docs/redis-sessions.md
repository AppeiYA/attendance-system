# Redis sessions (design only)

This document describes the intended refresh-session layout. No session
repository is implemented yet, and JWT/identity code is unchanged.

## Scope of a refresh session

Refresh sessions are **global per user**, not tenant-scoped. A person has one
set of refresh tokens across every tenant they belong to. The tenant is
**selected when the access token is issued**, after a membership check in the
tenant database: a refresh grants a new access token for one tenant only when
the user is still a member of that tenant.

Keeping the refresh session global means removing a membership must not
destroy the user's other sessions.

## Key layout

| Key | Purpose |
|---|---|
| `session:<session-id>` | Refresh-token family metadata (user ID, expiry, family ID). |
| `family:<family-id>` | Reuse-detection state for a token family; rotate on every refresh. |
| `used:<token-id>` | Short-lived marker for an already-consumed refresh token. Prevents replay. |
| `epoch:<user-id>` | Per-user epoch used to invalidate all refresh sessions when needed. |

All keys are prefixed by `REDIS_KEY_PREFIX` when it is configured. The session
keys above are deliberately outside the `t:<tenant-id>:` namespace: they are
not tenant-owned data.

## Membership removal

Removing a user from a tenant must not invalidate their sessions in other
tenants. Use one of:

1. A short-lived marker `revoked:<tenant-id>:<user-id>` whose TTL equals the
   access-token lifetime. The access-token issuer checks the marker before
   choosing that tenant; after the TTL the normal membership check applies.
2. A per-request membership check at access-token issue time, with no Redis
   marker at all.

The marker approach bounds the window in which a removed member can still get
an access token for that tenant without requiring a database membership query
on every refresh.
