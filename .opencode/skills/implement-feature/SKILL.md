# Skill: implement-feature

## Triggers
A new, independently executable feature.

## Required context
context-routing output + affected domain doc + security invariants.

## Allowed scope
Only the domain's source + tests + its knowledge doc.

## Steps
1. Define measurable acceptance criteria.
2. Write positive + negative tests first.
3. Implement the feature.
4. Run tests (`scripts/tasks.sh test`).
5. Independent review; remediate.
6. Update knowledge + ledgers.
7. Commit atomically.

## Validation
Tests pass; acceptance criteria met; no invariant violated.

## Failure handling
After 3 materially different failed attempts, record a BLOCKED task.

## Evidence
Test output + commit SHA in the ledger.