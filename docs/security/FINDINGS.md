# Security Findings

| ID | Severity | Area | Status | Notes |
|----|----------|------|--------|-------|
| F-001 | High | Repo hygiene | CLOSED | Clean-room repo; gitleaks clean on tree + 9-commit history; .env.local.txt ignored. |
| F-002 | High | DB credential | BLOCKED | Hosted DB password exposed; rotation required before direct connections. MCP migration path used instead. |
| F-003 | Info | MCP scope | OPEN | Global MCP uses generic URL; project verified via list_projects. |

No fabricated "verified" security claims. Findings closed only with evidence.