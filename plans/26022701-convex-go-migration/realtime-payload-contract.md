# Realtime Payload Contract

Realtime updates from Convex Go subscriptions are normalized into this payload envelope:

```json
{
  "topic": "active-port.upsert",
  "version": "42",
  "payload_base64": "<base64-bytes>"
}
```

Contract details:

- `topic`:
  - Stable string topic (`active-port.upsert`, `active-port.delete`, `policy.change`, `token.revoke`, `lease.renew`).
- `version`:
  - Monotonic numeric string.
  - Replay contract uses strict `version > cursor` filtering.
- `payload_base64`:
  - Optional raw payload bytes encoded as standard base64.
  - Empty string means empty payload (`[]byte(nil)` at adapter boundary).

Adapter output shape:

- Converted to `controlbackend.Event{Topic, Version, Payload []byte}`.
- Events with invalid version or invalid base64 payload are dropped as malformed.
