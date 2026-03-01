# L4 Tunnel Metrics Contract (M8/S80)

This contract defines the metrics consumed by dashboards and alerts.

## Relay emitted metrics

| Metric | Type | Description | Source |
| --- | --- | --- | --- |
| `relay_open_total` | counter | Total successful stream opens. | `InMemoryObserver.RecordOpen` |
| `relay_close_total` | counter | Total stream closes. | `InMemoryObserver.RecordClose` |
| `relay_error_total` | counter | Total stream forwarding/open errors. | `InMemoryObserver.RecordError` |
| `relay_open_latency_seconds` | histogram | Relay-side open latency histogram. | `InMemoryObserver.RecordLatency("open_latency", ...)` |

## Runtime/control expected metrics

| Metric | Type | Description | Owner |
| --- | --- | --- | --- |
| `tunnel_first_connect_latency_seconds` | histogram | End-to-end first local connect to ACTIVE path latency. | agent-runtime |
| `tunnel_warm_reuse_latency_seconds` | histogram | Warm-idle reuse connect latency. | agent-runtime |
| `tunnel_reconnect_attempt_total` | counter | Reconnect attempts labeled by reason/outcome. | agent-runtime |
| `tunnel_session_state_transitions_total` | counter | State transitions (`CONNECTING`, `ACTIVE`, `WARM_IDLE`, `DRAINING`, `ERROR_BACKOFF`). | agent-runtime |
| `tunnel_policy_deny_total` | counter | Denies by reason (`policy_denied`, `route_tenant_mismatch`, etc). | relay + control-plane |
| `tunnel_auth_fail_total` | counter | Auth/session validation failures by component/reason (`runtime`, `relay`, `web`). | security-ops + platform |
| `tunnel_subscription_lag_seconds` | gauge | Subscription lag between last acknowledged cursor and head revision. | agent-runtime + relay |
| `tunnel_drain_events_total` | counter | Drain-trigger events by source (`token.revoke`, `policy.change`, `drain.signal`, `manual`). | agent-runtime + relay |
| `agent_diagnostics_bundle_total` | counter | Diagnostics bundle generation attempts by result (`success`, `failure`). | agent-runtime |

## Labeling rules

- Never expose raw tenant identifiers in telemetry labels.
- Reuse hashed tenant context (`tenant_hash`) where tenant segmentation is required.
- Keep labels bounded: avoid high-cardinality stream IDs in metrics.
- Preserve reason labels for deny/reconnect metrics for on-call triage.
