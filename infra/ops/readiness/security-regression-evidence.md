# Security Regression Evidence (M8/Step86)

## Command

`bash scripts/security-regression-suite.sh`

## Covered checks

1. Relay cross-tenant deny + policy-bypass deny + immediate revoke deny.
2. Runtime token/policy revoke drain behavior and outage fail-closed handling.
3. CLI diagnostics redaction and machine-output compatibility guards.
4. Control-backend cross-tenant deny and token/membership revoke tests.
5. Outage/degradation checks via `scripts/control-plane-chaos-tests.sh`.

## Latest execution (local)

- Date: `2026-03-01`
- Result: `PASS`
- Runtime outage checks: `PASS`
- Relay readiness degradation checks: `PASS`
- Web chaos slice: `SKIP (web chaos tests): install dependencies first with pnpm install`

## Gate decision

- Security regression gate is green for deterministic Go suites.
- Web outage lane remains safe-skipped without Node dependencies and can be executed explicitly after `pnpm install`.
