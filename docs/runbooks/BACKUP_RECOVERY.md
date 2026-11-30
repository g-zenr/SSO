# Backup & Recovery Runbook

## Scope
Local development and the existing Supabase Free project. Hosted direct DB
access is BLOCKED pending credential rotation; this runbook documents the
procedure and the Free-tier limitations honestly.

## Supabase Free limitations (verified/known)
- Free tier does NOT include automated daily backups / PITR (paid add-on).
- Project may pause after inactivity; data is retained but the project must be
  restored from the dashboard.
- Auth (Supabase Auth) recovery is provider-managed; we cannot guarantee
  credential recovery independence.

## Local backup (synthetic data only)
```
docker exec sso-pg-test pg_dump -U postgres -d postgres -f /tmp/sso.dump
docker cp sso-pg-test:/tmp/sso.dump ./backup/sso.dump   # git-ignored
```

## Local restore (isolated)
```
docker run -d --name sso-restore -e POSTGRES_PASSWORD=test -e POSTGRES_DB=postgres postgres:17
docker cp ./backup/sso.dump sso-restore:/tmp/sso.dump
docker exec sso-restore pg_restore -U postgres -d postgres /tmp/sso.dump
# then re-apply migrations + RLS tests: scripts/tasks.sh test-db
```

## Verification
- After restore, run `scripts/test-db.sh` to confirm RLS/privilege invariants hold.
- Never commit dumps or auth exports (git-ignored: *.dump, *.backup).

## Hosted
- Do NOT run destructive tests or resets against the hosted project.
- Managed backup/PITR requires a paid plan; not activated (cost = $0).
- Operator action: rotate DB password, then configure `MIGRATION_DATABASE_URL`
  for controlled migrations.