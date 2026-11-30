# API Map

Generated from `api/openapi.yaml` (validated). Custom APIs under `/api/v1`.

| Method | Path | Auth | Authorization | Handler |
|--------|------|------|---------------|---------|
| GET | /healthz | none | none (liveness) | platform/health |
| GET | /readyz | none | none (readiness) | platform/health |
| GET | /api/v1/ping | none | none (service check) | platform/server |
| POST | /api/v1/authorize | bearer | authorize.evaluate | authorization/handler |

## Conventions
- Errors: `{ "error": <client-safe message>, "code": <stable code> }`.
- Correlation: `X-Request-ID` request/response header.
- Authorization decisions are default-deny; invalid input never yields allow.
- Every protected route declares `x-authorization-required`.

(Expanded as routes are added.)