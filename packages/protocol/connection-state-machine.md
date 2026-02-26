# Connection State Machine Contract

This contract defines runtime connection lifecycle for one normalized route key.

States:

- `DISCONNECTED`
- `CONNECTING`
- `ACTIVE`
- `WARM_IDLE`
- `DRAINING`
- `ERROR_BACKOFF`

## Allowed Transitions

| From | To | Trigger | Timer/Timeout Owner |
|---|---|---|---|
| DISCONNECTED | CONNECTING | First local demand arrives | Agent runtime (`connect_timeout`) |
| CONNECTING | ACTIVE | Auth + route open succeeds | Agent runtime |
| CONNECTING | ERROR_BACKOFF | Connect/auth/route/open failure | Agent runtime (`backoff`) |
| ERROR_BACKOFF | CONNECTING | Backoff window expires and demand still exists | Agent runtime |
| ACTIVE | WARM_IDLE | Active stream count reaches zero | Agent runtime (`idle_timeout`) |
| WARM_IDLE | ACTIVE | New local stream arrives before idle timeout | Agent runtime |
| WARM_IDLE | DISCONNECTED | Idle timeout expires (default 15m) | Agent runtime |
| ACTIVE | DRAINING | Policy disable/revoke/shutdown | Relay or agent runtime (`drain_deadline`) |
| WARM_IDLE | DRAINING | Policy disable/revoke/shutdown | Relay or agent runtime (`drain_deadline`) |
| DRAINING | DISCONNECTED | Active streams complete or drain deadline reached | Relay or agent runtime |

## Invalid Transition Policy

- Any transition not listed above is invalid.
- Invalid transitions MUST be rejected and logged with:
  - route key
  - current state
  - requested next state
  - trigger
- Invalid transition attempts MUST NOT mutate runtime state.

## Timer Defaults

- `connect_timeout`: bounded for first-use UX target (<2s normal conditions).
- `idle_timeout`: `15m` default.
- `drain_deadline`: bounded by runtime shutdown/revocation policy.
- `backoff`: bounded exponential with configured cap.
