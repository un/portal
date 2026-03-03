package state

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMutateWritesStateAndBackup(t *testing.T) {
	store := newTestStore(t)

	_, err := store.Mutate(func(snapshot Snapshot) (Snapshot, error) {
		repo := RepoState{
			RepoID:       "repo_a",
			GitCommonDir: "/tmp/repo/.git",
			PackageName:  "portal",
			Worktrees:    map[string]WorktreeState{},
			Services: map[string]ServiceLease{
				"svc": {
					ServiceKey:      "wt|svc",
					WorktreeID:      "wt",
					PackageName:     "svc",
					Suffix:          0,
					Port:            3100,
					PID:             123,
					PIDStartHint:    time.Now().UTC(),
					LeaseStatus:     "active",
					LastHeartbeatAt: time.Now().UTC(),
					LeaseExpiresAt:  time.Now().UTC().Add(time.Minute),
				},
			},
		}
		snapshot.Repos["repo_a"] = repo
		snapshot.UpdatedAt = time.Now().UTC()
		return snapshot, nil
	})
	if err != nil {
		t.Fatalf("mutate: %v", err)
	}

	rawState, err := os.ReadFile(store.Paths.StateFile)
	if err != nil {
		t.Fatalf("read state file: %v", err)
	}
	rawBackup, err := os.ReadFile(store.Paths.BackupFile)
	if err != nil {
		t.Fatalf("read backup file: %v", err)
	}

	stateSnapshot, err := ParseSnapshot(rawState)
	if err != nil {
		t.Fatalf("parse state snapshot: %v", err)
	}
	backupSnapshot, err := ParseSnapshot(rawBackup)
	if err != nil {
		t.Fatalf("parse backup snapshot: %v", err)
	}

	if _, ok := stateSnapshot.Repos["repo_a"]; !ok {
		t.Fatal("expected repo_a in state snapshot")
	}
	if _, ok := backupSnapshot.Repos["repo_a"]; !ok {
		t.Fatal("expected repo_a in backup snapshot")
	}
}

func TestReadSnapshotReturnsStateCorruptAfterRetry(t *testing.T) {
	store := newTestStore(t)
	if err := EnsureDir(store.Paths); err != nil {
		t.Fatalf("ensure dir: %v", err)
	}
	if err := os.WriteFile(store.Paths.StateFile, []byte("{this-is-not-json"), 0o600); err != nil {
		t.Fatalf("write corrupt state file: %v", err)
	}

	_, err := store.ReadSnapshot()
	if err == nil {
		t.Fatal("expected corrupt state error")
	}
	if ErrorCode(err) != CodeStateCorrupt {
		t.Fatalf("expected %s, got %q (%v)", CodeStateCorrupt, ErrorCode(err), err)
	}
}

func TestReadSnapshotRetriesOnceAndRecovers(t *testing.T) {
	store := newTestStore(t)
	if err := EnsureDir(store.Paths); err != nil {
		t.Fatalf("ensure dir: %v", err)
	}
	if err := os.WriteFile(store.Paths.StateFile, []byte("{broken"), 0o600); err != nil {
		t.Fatalf("seed corrupt file: %v", err)
	}

	goodPayload, err := marshalSnapshot(NewSnapshot(time.Now().UTC()))
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	retries := 0
	store.Sleep = func(time.Duration) {
		retries++
		if err := os.WriteFile(store.Paths.StateFile, goodPayload, 0o600); err != nil {
			t.Fatalf("rewrite state file during retry: %v", err)
		}
	}

	if _, err := store.ReadSnapshot(); err != nil {
		t.Fatalf("read snapshot after retry rewrite: %v", err)
	}
	if retries != 1 {
		t.Fatalf("expected exactly one retry, got %d", retries)
	}
}

func TestLockContentionWithConcurrentWriters(t *testing.T) {
	store := newTestStore(t)
	const writerCount = 8
	const writesPerWriter = 20

	var wg sync.WaitGroup
	start := make(chan struct{})
	for w := 0; w < writerCount; w++ {
		writerID := w
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < writesPerWriter; i++ {
				serviceKey := fmt.Sprintf("w%d-%d", writerID, i)
				_, err := store.Mutate(func(snapshot Snapshot) (Snapshot, error) {
					repo := snapshot.Repos["repo"]
					if repo.RepoID == "" {
						repo = RepoState{
							RepoID:       "repo",
							GitCommonDir: "/tmp/repo/.git",
							PackageName:  "portal",
							Worktrees:    map[string]WorktreeState{},
							Services:     map[string]ServiceLease{},
						}
					}
					if repo.Services == nil {
						repo.Services = map[string]ServiceLease{}
					}
					repo.Services[serviceKey] = ServiceLease{
						ServiceKey:      serviceKey,
						WorktreeID:      "wt",
						PackageName:     "pkg",
						Suffix:          i % 100,
						Port:            3100 + i,
						PID:             os.Getpid(),
						PIDStartHint:    time.Now().UTC(),
						LeaseStatus:     "active",
						LastHeartbeatAt: time.Now().UTC(),
						LeaseExpiresAt:  time.Now().UTC().Add(time.Minute),
					}
					snapshot.Repos["repo"] = repo
					snapshot.UpdatedAt = time.Now().UTC()
					return snapshot, nil
				})
				if err != nil {
					t.Errorf("writer mutate failed: %v", err)
					return
				}
			}
		}()
	}

	close(start)
	wg.Wait()

	snapshot, err := store.ReadSnapshot()
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	repo := snapshot.Repos["repo"]
	if got, want := len(repo.Services), writerCount*writesPerWriter; got != want {
		t.Fatalf("unexpected service count: got %d want %d", got, want)
	}
}

func TestLockContentionHarnessWaitMetrics(t *testing.T) {
	store := newTestStore(t)
	store.LockOptions.StaleAfter = 2 * time.Minute
	const writerCount = 12
	const writesPerWriter = 16

	waitDurations := make(chan time.Duration, writerCount*writesPerWriter)
	start := make(chan struct{})
	var wg sync.WaitGroup

	for writer := 0; writer < writerCount; writer++ {
		writerID := writer
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < writesPerWriter; i++ {
				begin := time.Now()
				serviceKey := fmt.Sprintf("metric-w%d-%d", writerID, i)
				_, err := store.Mutate(func(snapshot Snapshot) (Snapshot, error) {
					repo := snapshot.Repos["repo-metrics"]
					if repo.RepoID == "" {
						repo = RepoState{RepoID: "repo-metrics", Worktrees: map[string]WorktreeState{}, Services: map[string]ServiceLease{}}
					}
					if repo.Services == nil {
						repo.Services = map[string]ServiceLease{}
					}
					repo.Services[serviceKey] = ServiceLease{ServiceKey: serviceKey, WorktreeID: "wt", PackageName: "svc", Suffix: i % 100, Port: 3200 + i, LeaseStatus: "active", LastHeartbeatAt: time.Now().UTC(), LeaseExpiresAt: time.Now().UTC().Add(time.Minute)}
					snapshot.Repos["repo-metrics"] = repo
					snapshot.UpdatedAt = time.Now().UTC()
					return snapshot, nil
				})
				if err != nil {
					t.Errorf("mutate failed: %v", err)
					return
				}
				waitDurations <- time.Since(begin)
			}
		}()
	}

	close(start)
	wg.Wait()
	close(waitDurations)

	durations := make([]time.Duration, 0, writerCount*writesPerWriter)
	for wait := range waitDurations {
		durations = append(durations, wait)
	}
	if len(durations) != writerCount*writesPerWriter {
		t.Fatalf("expected %d wait samples, got %d", writerCount*writesPerWriter, len(durations))
	}

	sort.Slice(durations, func(i int, j int) bool { return durations[i] < durations[j] })
	maxWait := durations[len(durations)-1]
	p95Index := int(float64(len(durations))*0.95) - 1
	if p95Index < 0 {
		p95Index = 0
	}
	p95Wait := durations[p95Index]

	const p95Threshold = 2500 * time.Millisecond
	const maxThreshold = 6 * time.Second
	if p95Wait > p95Threshold {
		t.Fatalf("contention p95 wait exceeded threshold: got %s want <= %s", p95Wait, p95Threshold)
	}
	if maxWait > maxThreshold {
		t.Fatalf("contention max wait exceeded threshold: got %s want <= %s", maxWait, maxThreshold)
	}
	t.Logf("contention harness metrics: p95=%s max=%s samples=%d", p95Wait, maxWait, len(durations))
}

func TestStressSingleWriterMultiReaderNoCorruption(t *testing.T) {
	store := newTestStore(t)

	const writes = 120
	const readers = 6
	var writerDone atomic.Bool
	var readErr atomic.Value

	var readerWG sync.WaitGroup
	for i := 0; i < readers; i++ {
		readerWG.Add(1)
		go func() {
			defer readerWG.Done()
			for !writerDone.Load() {
				_, err := store.ReadSnapshot()
				if err != nil {
					readErr.Store(err)
					return
				}
			}
		}()
	}

	for i := 0; i < writes; i++ {
		current := i
		_, err := store.Mutate(func(snapshot Snapshot) (Snapshot, error) {
			repo := snapshot.Repos["repo"]
			if repo.RepoID == "" {
				repo = RepoState{
					RepoID:       "repo",
					GitCommonDir: "/tmp/repo/.git",
					PackageName:  "portal",
					Worktrees:    map[string]WorktreeState{},
					Services:     map[string]ServiceLease{},
				}
			}
			repo.PackageName = fmt.Sprintf("portal-%d", current)
			snapshot.Repos["repo"] = repo
			snapshot.UpdatedAt = time.Now().UTC()
			return snapshot, nil
		})
		if err != nil {
			t.Fatalf("mutate %d: %v", i, err)
		}
	}

	writerDone.Store(true)
	readerWG.Wait()

	if errAny := readErr.Load(); errAny != nil {
		t.Fatalf("reader observed error: %v", errAny)
	}

	snapshot, err := store.ReadSnapshot()
	if err != nil {
		t.Fatalf("final read: %v", err)
	}
	repo := snapshot.Repos["repo"]
	if repo.PackageName != fmt.Sprintf("portal-%d", writes-1) {
		t.Fatalf("unexpected final package name %q", repo.PackageName)
	}
}

func newTestStore(t *testing.T) *Store {
	t.Helper()
	stateFile := filepath.Join(t.TempDir(), "portalmap.state.json")
	paths, err := ResolvePaths(stateFile)
	if err != nil {
		t.Fatalf("resolve paths: %v", err)
	}
	store := NewStore(paths)
	store.LockOptions = LockOptions{
		Timeout:        20 * time.Second,
		InitialBackoff: time.Millisecond,
		MaxBackoff:     20 * time.Millisecond,
		StaleAfter:     5 * time.Second,
	}
	return store
}
