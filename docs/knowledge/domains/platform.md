# Domain: platform

Purpose: config, structured errors, logging (redaction), HTTP middleware, health, server.
Exclusions: no business logic.
Source: internal/platform/{config,apperr,logging,httpx,health,server}/
API: /healthz, /readyz, /api/v1/ping.
Invariants: no secrets in logs (#7), missing secrets fail safe (#ENV-001), TLS not downgraded.
Tests: internal/platform/*/*_test.go. Command: scripts/tasks.sh test.