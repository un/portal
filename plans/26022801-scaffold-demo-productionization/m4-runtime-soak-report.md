# M4 Runtime Soak Report

Date: 2026-02-28
Milestone: `M4` (steps `35-46`)

## Scenarios

1. Reconnect storm resilience: repeated subscription drops with deterministic reconnect and bounded goroutine growth.
2. Revocation burst handling: repeated `token.revoke` events while runtime is active.
3. Repeated drain cycles: start-drain-wait cycles run repeatedly to verify deterministic terminal state.

## Pass / fail criteria

- PASS when all scenario tests succeed with no panic and no unbounded goroutine growth signal.
- FAIL when reconnect loops leak goroutines, revocation burst causes panic/hang, or drain cycles fail to reach `DISCONNECTED`.

## Command and outcome

- `go test ./apps/agent-cli/internal/runtime -run 'TestRuntimeSoakReconnectStormDeterministic|TestRuntimeSoakRevocationBurstDeterministic|TestRuntimeSoakRepeatedDrainCycles' -v` -> PASS

## Notes

- Soak suite is deterministic and safe for default environments.
- Live-gated behavior remains env-controlled in existing integration lanes (`LIVE_BACKEND_E2E` gate).
