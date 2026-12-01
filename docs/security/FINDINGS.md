# Security Findings

| ID | Severity | Area | Status | Notes |
|----|----------|------|--------|-------|
| F-001 | High | Repo hygiene | CLOSED | Clean-room repo; gitleaks clean on tree + history; .env.local.txt ignored. |
| F-002 | High | DB credential | BLOCKED | Hosted DB password rotation required before direct DATABASE_URL. |
| F-003 | Info | MCP scope | CLOSED | Global Supabase MCP URL scoped to project_ref=zfxkqxobxpvxpsxsynka&read_only=true. |
| F-004 | High | Unsafe DB fallback | CLOSED | P0: production requires DATABASE_URL; no memory fallback on DB errors; verified pool + readiness. |
| F-005 | Info | Group members RLS | CLOSED | Migration 0008 tightens group_members RLS to require group tenant match. |

No fabricated "verified" security claims. Findings closed only with evidence.