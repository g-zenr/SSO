-- Local-only bootstrap: emulates the Supabase-managed auth.users table so the
-- private-schema migrations can be applied against a plain Postgres container.
-- This is NEVER applied to the hosted project (auth schema is provider-owned).
create schema if not exists auth;
create table if not exists auth.users (
  id    uuid primary key default gen_random_uuid(),
  email text unique,
  created_at timestamptz default now()
);