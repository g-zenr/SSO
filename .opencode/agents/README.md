# Specialist Agents — SSO Platform

OpenCode agents for bounded, domain-scoped tasks. Each receives a task packet
(objective, context, allowed files, invariants, acceptance, tests, report).
Independent reviewers must not approve their own work. Security reviewer is
read-only by default. Avoid parallel edits to shared files.

## Agents
- orchestrator — plans and sequences work; dispatches bounded packets.
- architect — reviews boundaries, dependencies, ADRs.
- go-backend — implements Go domains under internal/ and cmd/.
- frontend — implements web/ (React/TS).
- database — owns supabase/migrations + supabase/tests (via MCP, committed migrations only).
- identity-oidc — identity/, authentication/ (Supabase Auth + OIDC).
- authz-policy — authorization/, policies/ (OPA/Rego).
- security-reviewer — read-only audit against SECURITY_INVARIANTS.md.
- qa — tests, traceability, coverage.
- playwright-planner / generator / healer — E2E under specs/ and tests/e2e.
- docs — knowledge base + ledgers.
- release — CI/CD, SBOM, deployment.

## Rules
- Do not delegate trivial tasks.
- No unrestricted recursive delegation.
- Never weaken security tests.
- Record blockers; do not loop more than 3 materially different attempts.