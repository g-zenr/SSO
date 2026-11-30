# Skill: context-routing

## Triggers
Any new task in this repo.

## Required context
1. `AGENTS.md`
2. `docs/knowledge/INDEX.md`
3. Relevant `docs/knowledge/domains/<domain>.md`
4. `docs/knowledge/SECURITY_INVARIANTS.md`
5. Affected source + tests (grep by domain)

## Allowed scope
Read-only until the affected files are identified.

## Steps
1. Read the five context sources above.
2. Identify the domain(s) and affected files.
3. Resolve doc/code/test contradictions by inspecting actual code.
4. Expand investigation only if necessary.

## Validation
State the domain, files, and invariants before editing.

## Failure handling
If context is contradictory, prefer executable tests, then code, then docs.

## Evidence
A short context summary in the task report.