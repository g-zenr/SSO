# SSO Platform

Central Single Sign-On and Identity Access Management platform.

- Backend: Go modular monolith (Chi, pgx, sqlc, embedded OPA, slog, OTel)
- Frontend: React + TypeScript + Vite + Tailwind + shadcn/ui
- Identity: Supabase Auth (credential authority + OAuth 2.1/OIDC provider)
- Database: Supabase PostgreSQL with private schemas + RLS + restricted runtime role

## Status
See `docs/IMPLEMENTATION_STATUS.md`. This is an actively developed clean-room
implementation; not all phases are complete or verified.

## Agent context
Start at `AGENTS.md` → `docs/knowledge/INDEX.md`.

## Local development
The host enforces a Windows Application Control (WDAC) policy that blocks running
unsigned freshly-built Go test binaries. The supported workaround is to run the Go
toolchain inside a pinned container:

```
scripts/go.sh test ./...
scripts/go.sh build ./...
```

(On Windows, `scripts/go.sh` requires a POSIX shell such as Git Bash; alternatively
run the equivalent `docker run ... golang:1.27-alpine` command directly.)

## Configuration
Copy `.env.example` to `.env.local` and fill in values. `.env.local` is git-ignored.
Never commit secrets or connection strings.