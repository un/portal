# Local Learnings: state-locking

Track scope: global state schema, lock lifecycle, atomic writes, and corruption recovery.
Code-write scope: only `apps/portalmap/**`, optional `packages/portalmap-npm/**`, and this plan folder.

Prepend new entries at the top.

## 2026-03-02 - Lock metadata parse races need age gating

- Context: implementing `O_EXCL` lock acquisition with stale-lock stealing under heavy same-process contention.
- Learning: lock readers can observe partially written metadata immediately after file creation; treating every parse error as stale can incorrectly steal live locks.
- Action taken: stale stealing now requires unreadable lock files to also exceed stale-age threshold (`os.Stat().ModTime()` gate) in `apps/portalmap/internal/state/lock.go`, with contention regression tests in `apps/portalmap/internal/state/store_test.go`.
- Needs cross-track share: yes
- Follow-up: allocator/runtime tracks should reuse this lock helper instead of ad-hoc lock parsing to avoid reintroducing unsafe stale-steal behavior.

## YYYY-MM-DD - <short title>

- Context:
- Learning:
- Action taken:
- Needs cross-track share: yes/no
- Follow-up:
