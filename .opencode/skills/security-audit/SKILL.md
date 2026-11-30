# Skill: security-audit

## Triggers
Pre-release or security-sensitive change.

## Required context
SECURITY_INVARIANTS.md + FINDINGS.md + affected code.

## Allowed scope
Read-only. No edits without a separate remediation task.

## Steps
1. Gitleaks (working tree + history).
2. govulncheck, go vet, Semgrep, dependency audit, Trivy.
3. Verify each SECURITY_INVARIANTS item against code/tests.
4. Record findings with severity + evidence in FINDINGS.md.

## Validation
No unremediated release-blocking finding.

## Failure handling
Do not suppress findings without evidence.

## Evidence
Scan outputs + FINDINGS.md updates.