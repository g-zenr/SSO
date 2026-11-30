# Skill: database-migration

## Triggers
Any schema change.

## Required context
DATABASE_MAP.md + existing migrations + SECURITY_INVARIANTS.md.

## Allowed scope
`supabase/migrations/` (new files only) + `supabase/tests/`.

## Steps
1. Verify project identity via MCP (ref zfxkqxobxpvxpsxsynka).
2. Write a version-controlled, additive migration.
3. Test locally: `scripts/tasks.sh test-db` (disposable Postgres; NEVER hosted).
4. Review for destructive operations.
5. Apply to hosted via MCP `apply_migration` only if dedicated+authorized.
6. Update DATABASE_MAP.md.

## Validation
Local RLS/privilege tests pass; hosted migration recorded.

## Failure handling
If hosted authorization/rotation is unverified, apply locally only; mark hosted BLOCKED.

## Evidence
Migration name + local test output + hosted migration record.