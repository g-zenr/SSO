# Security Findings

| ID | Severity | Area | Status | Notes |
|----|----------|------|--------|-------|
| F-001 | High | Repo hygiene | OPEN | Prior GO-SSO exposed credentials; this repo is clean-room. .env.local.txt ignored. |
| F-002 | High | DB credential | BLOCKED | Hosted DB password considered exposed; rotation required before direct connections. |
| F-003 | Info | MCP scope | OPEN | Global MCP uses generic URL; prefer project-scoped read-only. |

No fabricated "verified" security claims. Findings closed only with evidence.