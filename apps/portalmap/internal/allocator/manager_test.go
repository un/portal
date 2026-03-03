package allocator

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/un/portal/apps/portalmap/internal/state"
)

func TestGlobalPrefixUniquenessAcrossRepos(t *testing.T) {
	h := newHarness(t)

	first, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo-a",
		WorktreeID:         "wt-a",
		WorktreePath:       "/tmp/repo-a",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                1001,
	})
	if err != nil {
		t.Fatalf("start first lease: %v", err)
	}
	second, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo-b",
		WorktreeID:         "wt-b",
		WorktreePath:       "/tmp/repo-b",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                1002,
	})
	if err != nil {
		t.Fatalf("start second lease: %v", err)
	}

	if first.Prefix != 31 {
		t.Fatalf("expected first prefix 31, got %d", first.Prefix)
	}
	if second.Prefix != 32 {
		t.Fatalf("expected second prefix 32, got %d", second.Prefix)
	}
	if first.Port == second.Port {
		t.Fatalf("expected unique active ports, both were %d", first.Port)
	}
}

func TestActiveWorktreeReusesPrefixForAdditionalServices(t *testing.T) {
	h := newHarness(t)

	first, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-1",
		WorktreePath:       "/tmp/repo-wt-1",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                2001,
	})
	if err != nil {
		t.Fatalf("start first lease: %v", err)
	}
	second, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-1",
		WorktreePath:       "/tmp/repo-wt-1",
		ServicePackageName: "api",
		Suffix:             1,
		PID:                2002,
	})
	if err != nil {
		t.Fatalf("start second lease: %v", err)
	}

	if second.Source != AllocationSourceActiveReuse {
		t.Fatalf("expected active reuse source, got %q", second.Source)
	}
	if second.Prefix != first.Prefix {
		t.Fatalf("expected reused prefix %d, got %d", first.Prefix, second.Prefix)
	}
	if second.Port != 3101 {
		t.Fatalf("expected reused-derived port 3101, got %d", second.Port)
	}
}

func TestCooldownReclaimAndExpiry(t *testing.T) {
	h := newHarness(t)

	first, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-1",
		WorktreePath:       "/tmp/repo-wt-1",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                3001,
	})
	if err != nil {
		t.Fatalf("start lease: %v", err)
	}

	stop, err := h.manager.StopLease(StopRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-1",
		ServicePackageName: "web",
	})
	if err != nil {
		t.Fatalf("stop lease: %v", err)
	}
	if !stop.TransitionedCooldown {
		t.Fatal("expected stop to transition worktree to cooldown")
	}

	h.clock.Advance(4 * time.Minute)
	reclaimed, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-1",
		WorktreePath:       "/tmp/repo-wt-1",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                3002,
	})
	if err != nil {
		t.Fatalf("reclaim lease: %v", err)
	}
	if reclaimed.Source != AllocationSourceCooldown {
		t.Fatalf("expected cooldown reclaim source, got %q", reclaimed.Source)
	}
	if reclaimed.Prefix != first.Prefix {
		t.Fatalf("expected reclaimed prefix %d, got %d", first.Prefix, reclaimed.Prefix)
	}

	if _, err := h.manager.StopLease(StopRequest{RepoID: "repo", WorktreeID: "wt-1", ServicePackageName: "web"}); err != nil {
		t.Fatalf("stop reclaimed lease: %v", err)
	}
	h.clock.Advance(6 * time.Minute)

	afterExpiry, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-2",
		WorktreePath:       "/tmp/repo-wt-2",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                3003,
	})
	if err != nil {
		t.Fatalf("start after cooldown expiry: %v", err)
	}
	if afterExpiry.Prefix != first.Prefix {
		t.Fatalf("expected expired prefix %d to be reusable, got %d", first.Prefix, afterExpiry.Prefix)
	}
}

func TestCooldownReservationBlocksOtherRepoUntilExpiry(t *testing.T) {
	h := newHarness(t)

	first, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo-a",
		WorktreeID:         "wt-a",
		WorktreePath:       "/tmp/repo-a",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                3010,
	})
	if err != nil {
		t.Fatalf("start first lease: %v", err)
	}

	if _, err := h.manager.StopLease(StopRequest{RepoID: "repo-a", WorktreeID: "wt-a", ServicePackageName: "web"}); err != nil {
		t.Fatalf("stop first lease: %v", err)
	}

	blocked, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo-b",
		WorktreeID:         "wt-b",
		WorktreePath:       "/tmp/repo-b",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                3011,
	})
	if err != nil {
		t.Fatalf("start blocked lease: %v", err)
	}
	if blocked.Prefix == first.Prefix {
		t.Fatalf("expected cooldown reservation to block prefix %d", first.Prefix)
	}

	h.clock.Advance(CooldownHoldDuration + time.Second)
	reused, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo-c",
		WorktreeID:         "wt-c",
		WorktreePath:       "/tmp/repo-c",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                3012,
	})
	if err != nil {
		t.Fatalf("start reused lease: %v", err)
	}
	if reused.Prefix != first.Prefix {
		t.Fatalf("expected prefix %d to be reusable after cooldown expiry, got %d", first.Prefix, reused.Prefix)
	}
}

func TestStartLeaseAvoidPrefixesForBindRetry(t *testing.T) {
	h := newHarness(t)

	first, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt",
		WorktreePath:       "/tmp/repo-wt",
		ServicePackageName: "web",
		Suffix:             7,
		PID:                4101,
	})
	if err != nil {
		t.Fatalf("start first lease: %v", err)
	}
	if _, err := h.manager.StopLease(StopRequest{RepoID: "repo", WorktreeID: "wt", ServicePackageName: "web"}); err != nil {
		t.Fatalf("stop first lease: %v", err)
	}

	retry, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt",
		WorktreePath:       "/tmp/repo-wt",
		ServicePackageName: "web",
		Suffix:             7,
		PID:                4102,
		AvoidPrefixes:      []int{first.Prefix},
	})
	if err != nil {
		t.Fatalf("retry start lease: %v", err)
	}
	if retry.Prefix == first.Prefix {
		t.Fatalf("expected retry allocation to avoid prefix %d", first.Prefix)
	}
}

func TestPrefixPoolExhaustionReturnsStableCode(t *testing.T) {
	h := newHarness(t)
	prefixCount := PrefixPoolMax - PrefixPoolMin + 1

	for i := 0; i < prefixCount; i++ {
		_, err := h.manager.StartLease(StartRequest{
			RepoID:             "repo",
			WorktreeID:         fmt.Sprintf("wt-%d", i),
			WorktreePath:       fmt.Sprintf("/tmp/repo-wt-%d", i),
			ServicePackageName: "svc",
			Suffix:             0,
			PID:                4000 + i,
		})
		if err != nil {
			t.Fatalf("start lease %d: %v", i, err)
		}
	}

	_, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-extra",
		WorktreePath:       "/tmp/repo-wt-extra",
		ServicePackageName: "svc",
		Suffix:             0,
		PID:                4999,
	})
	if err == nil {
		t.Fatal("expected prefix pool exhaustion error")
	}
	if ErrorCode(err) != CodePrefixPoolExhausted {
		t.Fatalf("expected code %s, got %q (%v)", CodePrefixPoolExhausted, ErrorCode(err), err)
	}
}

func TestStaleLeaseCleanupTransitionsToCooldown(t *testing.T) {
	h := newHarness(t)

	staleStart, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-stale",
		WorktreePath:       "/tmp/repo-wt-stale",
		ServicePackageName: "stale",
		Suffix:             0,
		PID:                5001,
	})
	if err != nil {
		t.Fatalf("start stale lease: %v", err)
	}

	h.clock.Advance(LeaseExpiryThreshold + time.Second)
	activeStart, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-active",
		WorktreePath:       "/tmp/repo-wt-active",
		ServicePackageName: "active",
		Suffix:             1,
		PID:                5002,
	})
	if err != nil {
		t.Fatalf("start active lease: %v", err)
	}

	snapshot, err := h.store.ReadSnapshot()
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	repo := snapshot.Repos["repo"]
	staleLease := repo.Services[staleStart.ServiceKey]
	if staleLease.LeaseStatus != LeaseStatusInactive {
		t.Fatalf("expected stale lease to be inactive, got %q", staleLease.LeaseStatus)
	}
	staleWorktree := repo.Worktrees["wt-stale"]
	if staleWorktree.Status != WorktreeStatusCooldown {
		t.Fatalf("expected stale worktree cooldown status, got %q", staleWorktree.Status)
	}
	if staleWorktree.HoldUntil == nil || !staleWorktree.HoldUntil.After(h.clock.Now()) {
		t.Fatal("expected stale worktree cooldown hold_until in the future")
	}

	activeLease := repo.Services[activeStart.ServiceKey]
	if activeLease.LeaseStatus != LeaseStatusActive {
		t.Fatalf("expected active lease untouched, got %q", activeLease.LeaseStatus)
	}
}

func TestDeadPIDCleanupRecoveryConverges(t *testing.T) {
	h := newHarness(t)
	h.manager.PIDAlive = func(pid int, _ time.Time) bool {
		return pid != 9001
	}

	stale, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-stale",
		WorktreePath:       "/tmp/repo-wt-stale",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                9001,
	})
	if err != nil {
		t.Fatalf("start stale lease: %v", err)
	}

	if _, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-trigger",
		WorktreePath:       "/tmp/repo-wt-trigger",
		ServicePackageName: "api",
		Suffix:             1,
		PID:                9002,
	}); err != nil {
		t.Fatalf("start trigger lease: %v", err)
	}

	recovered, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-stale",
		WorktreePath:       "/tmp/repo-wt-stale",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                9003,
	})
	if err != nil {
		t.Fatalf("restart stale worktree lease: %v", err)
	}
	if recovered.Prefix != stale.Prefix {
		t.Fatalf("expected stale worktree to converge by reclaiming prefix %d, got %d", stale.Prefix, recovered.Prefix)
	}
}

func TestHeartbeatExtendsLeaseBeforeExpiry(t *testing.T) {
	h := newHarness(t)

	start, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-heartbeat",
		WorktreePath:       "/tmp/repo-wt-heartbeat",
		ServicePackageName: "web",
		Suffix:             0,
		PID:                6001,
	})
	if err != nil {
		t.Fatalf("start lease: %v", err)
	}

	h.clock.Advance(20 * time.Second)
	if _, err := h.manager.Heartbeat(HeartbeatRequest{RepoID: "repo", WorktreeID: "wt-heartbeat", ServicePackageName: "web"}); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	h.clock.Advance(20 * time.Second)
	if _, err := h.manager.StartLease(StartRequest{
		RepoID:             "repo",
		WorktreeID:         "wt-other",
		WorktreePath:       "/tmp/repo-wt-other",
		ServicePackageName: "api",
		Suffix:             1,
		PID:                6002,
	}); err != nil {
		t.Fatalf("start trigger lease: %v", err)
	}

	snapshot, err := h.store.ReadSnapshot()
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	repo := snapshot.Repos["repo"]
	lease := repo.Services[start.ServiceKey]
	if lease.LeaseStatus != LeaseStatusActive {
		t.Fatalf("expected lease to remain active after heartbeat, got %q", lease.LeaseStatus)
	}
}

type harness struct {
	manager *Manager
	store   *state.Store
	clock   *fakeClock
}

type fakeClock struct {
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.now = c.now.Add(d)
}

func newHarness(t *testing.T) harness {
	t.Helper()
	clock := &fakeClock{now: time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)}
	paths, err := state.ResolvePaths(filepath.Join(t.TempDir(), "portalmap.state.json"))
	if err != nil {
		t.Fatalf("resolve paths: %v", err)
	}
	store := state.NewStore(paths)
	store.Now = clock.Now
	store.LockOptions = state.LockOptions{
		Timeout:        10 * time.Second,
		InitialBackoff: time.Millisecond,
		MaxBackoff:     5 * time.Millisecond,
		StaleAfter:     time.Second,
	}
	manager := NewManager(store)
	manager.Now = clock.Now
	manager.PIDAlive = alwaysAlive

	return harness{manager: manager, store: store, clock: clock}
}
