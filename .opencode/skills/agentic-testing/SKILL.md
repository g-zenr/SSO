# Skill: agentic-testing (Playwright)

## Triggers
E2E coverage for a feature or release verification.

## Required context
specs/ (test plans), docs/knowledge/TEST_MAP.md, running app + isolated DB.

## Allowed scope
tests/e2e/, specs/, playwright.config.ts.

## Loop (planner → generator → executor → healer → reviewer)
1. Planner explores the running app; writes requirement-linked specs in specs/.
2. Generator converts specs to executable Playwright tests (role-based locators).
3. Executor runs `npx playwright test` (Chromium dev; Firefox/WebKit release).
4. Healer triages failures: env vs stale selector vs real defect. Real defects
   route to implementation agents. NEVER weaken security assertions.
5. Independent reviewer verifies tests are meaningful and negatives present.
6. Executor reruns; docs agent records evidence.

## Restrictions (anti-cheating)
Never remove assertions, flip deny→allow, disable security middleware, mock a
required integration, or fabricate evidence. Fix the app when a test is correct.

## Evidence
Playwright HTML/JSON report + pass/fail counts per browser in TEST_STATUS.md.

## Note
Playwright 1.49.1 has no `init-agents`; this skill is the supported equivalent.