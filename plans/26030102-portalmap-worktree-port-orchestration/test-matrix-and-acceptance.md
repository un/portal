# Test Matrix and Acceptance

## Test Layers

Implementation-language expectation:

- Runtime tests execute against Go packages in `apps/portalmap/**`.

## 1) Unit

- suffix parsing and validation
- package name normalization
- port derivation from prefix/suffix
- config precedence resolution
- state schema validation

## 2) Component

- lock acquisition and stale lock stealing
- atomic write path with backup
- allocator with active and cooldown sets
- heartbeat and stale cleanup transitions

## 3) Integration

- two parallel `portalmap run` calls in same repo different worktrees
- two repos competing for prefixes
- stop and restart same worktree within 5 minutes (must reclaim)
- restart after cooldown expiry (may reassign)

## 4) Navigator Integration

- active suffix listeners only
- chooser renders all active targets
- chooser links preserve path/query
- alias unavailable behavior when `30xx` bind conflicts

## 5) Resilience and Race

- force bind race by pre-binding target port between allocation and child launch
- lock contention under burst concurrent starts
- kill process without cleanup and verify stale lease gc
- corrupt state file then recover from backup

## 6) Real Framework Smoke

- Next.js sample (`next dev`)
- Vite sample
- plain Node HTTP server

## Acceptance Criteria Mapping

- Deterministic worktree isolation:
  - two worktrees same suffix produce different target ports and no cross-wire
- Cooldown reclaim:
  - restart within 5 minutes reuses exact prior prefix
- Global uniqueness:
  - repo B cannot claim prefix held by repo A active/cooldown
- Navigator correctness:
  - chooser always appears and links are valid
- Concurrency safety:
  - no torn state file under stress

## Performance Budgets (local dev)

- lock hold duration under normal run start: under 50 ms
- run wrapper overhead before child launch: under 150 ms median
- navigator alias request latency (chooser render): under 20 ms median

## Tooling Expectations

- deterministic test fixtures in temporary directories
- use process orchestration harness for spawn/kill/restart scenarios
- collect logs for every failed concurrency test
- include `go test` command set as authoritative runtime validation

## Release Evidence Checklist

- all milestone steps marked complete in `steps.json`
- docs updated with final CLI and config examples
- successful `go test ./...` in `apps/portalmap`
- successful local pack and install in clean sample repo
- final regression suite pass transcript attached
