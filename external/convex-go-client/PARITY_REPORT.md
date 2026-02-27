# Go vs Rust Parity Report

Date: 2026-02-26

Suite: `GOWORK=off go test ./...` in `external/convex-go-client`

Scenarios covered:

1. Success path parity
   - Mapping query returns expected route payload for valid token and membership.
2. Failure path parity
   - Invalid token yields typed `AUTH_INVALID_TOKEN` error.
3. Retry path parity
   - Transient `UNAVAILABLE` error is surfaced on first call and succeeds on caller retry.
4. Reconnect parity
   - Subscription reconnect with cursor replays only events with `version > cursor`.

Result:

- No behavior mismatches found against expected Rust parity semantics defined for this milestone.
