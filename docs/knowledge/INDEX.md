# Knowledge Index

Navigation aid. Always inspect actual code/tests; docs are not a substitute.

## Start
- `../IMPLEMENTATION_STATUS.md` — task ledger (source of truth for state)
- `SYSTEM_MAP.md` — high-level system + module boundaries
- `DOMAIN_MAP.md` — domain → source/test ownership
- `API_MAP.md` — generated from OpenAPI (once available)
- `DATABASE_MAP.md` — generated from migrations (once available)
- `SECURITY_INVARIANTS.md` — mandatory invariants
- `TEST_MAP.md` — test layers → commands → locations
- `GLOSSARY.md` — terms
- `domains/` — per-domain scoped docs

## Domains
See `domains/` (created as each domain is implemented).

## Conventions
- Requirement IDs: AUTH/SSO/TEN/RBAC/ABAC/POL/GOV/AUD/RES/SDK/DB/ENV/MCP/SEC-NNN.
- Task IDs: see IMPLEMENTATION_STATUS.md.
- States: NOT_STARTED · IN_PROGRESS · IMPLEMENTED · VERIFIED · BLOCKED.