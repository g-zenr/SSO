# ADR 0001 — Supabase Auth as credential authority

Status: Accepted

## Context
We must not store passwords or duplicate credential systems. The existing
Supabase project provides Auth with OAuth/OIDC provider tables.

## Decision
Use Supabase Auth as the sole credential authority. Local `iam.profiles` map
1:1 to `auth.users.id` (immutable subject). Email is never a stable key.

## Consequences
- No password storage in our schemas.
- Account lifecycle uses the Admin API server-side.
- Hosted email (registration/recovery) requires an approved SMTP provider;
  local testing uses Mailpit.
- Direct DB access uses a restricted runtime role; auth schema stays provider-owned.