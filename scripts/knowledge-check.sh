#!/usr/bin/env sh
# Knowledge validation: required files exist and documented source paths resolve.
# Exits non-zero on drift. Does not require network.
set -e
REPO="$(cd "$(dirname "$0")/.." && pwd)"
fail=0
required="AGENTS.md docs/knowledge/INDEX.md docs/knowledge/SYSTEM_MAP.md \
docs/knowledge/DOMAIN_MAP.md docs/knowledge/SECURITY_INVARIANTS.md \
docs/knowledge/TEST_MAP.md docs/IMPLEMENTATION_STATUS.md"
for f in $required; do
  [ -f "$REPO/$f" ] || { echo "MISSING: $f"; fail=1; }
done
# Verify documented source paths in DOMAIN_MAP exist.
while IFS='|' read -r domain src rest; do
  case "$src" in
    internal/*|sdk/*) [ -d "$REPO/$src" ] || { echo "MISSING SOURCE DIR: $src (domain $domain)"; fail=1; } ;;
  esac
done < <(grep -E '^\| [a-z]' "$REPO/docs/knowledge/DOMAIN_MAP.md" 2>/dev/null || true)
[ $fail -eq 0 ] && echo "KNOWLEDGE CHECK PASSED" || echo "KNOWLEDGE CHECK FAILED"
exit $fail