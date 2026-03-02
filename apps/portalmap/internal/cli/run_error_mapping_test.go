package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/un/portal/apps/portalmap/internal/allocator"
	"github.com/un/portal/apps/portalmap/internal/state"
)

func TestRunMapsSuffixUnresolved(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	if err := os.WriteFile(filepath.Join(fixture.appDir, "package.json"), []byte(`{"name":"@portal/web"}`), 0o644); err != nil {
		t.Fatalf("rewrite app package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(fixture.repoRoot, "portalmap.config.json"), []byte(`{"schema_version":1,"services":{}}`), 0o644); err != nil {
		t.Fatalf("rewrite root config: %v", err)
	}

	args := []string{"--state-file", fixture.stateFile, "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "sleep", "5"}
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, defaultRunDeps())
	if code == 0 {
		t.Fatalf("expected non-zero exit, stderr=%s", stderr)
	}
	if !strings.Contains(stderr, CodeSuffixUnresolved) {
		t.Fatalf("expected %s in stderr, got %s", CodeSuffixUnresolved, stderr)
	}
}

func TestRunMapsSuffixCollision(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	if err := os.WriteFile(filepath.Join(fixture.repoRoot, "portalmap.config.json"), []byte(`{"schema_version":1,"services":{"@portal/web":{"suffix":2}}}`), 0o644); err != nil {
		t.Fatalf("write root config: %v", err)
	}
	if err := os.WriteFile(filepath.Join(fixture.appDir, "package.json"), []byte(`{"name":"@portal/web","portalmap":{"suffix":7}}`), 0o644); err != nil {
		t.Fatalf("write app package: %v", err)
	}

	args := []string{"--state-file", fixture.stateFile, "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "sleep", "5"}
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, defaultRunDeps())
	if code == 0 {
		t.Fatalf("expected non-zero exit, stderr=%s", stderr)
	}
	if !strings.Contains(stderr, CodeSuffixCollision) {
		t.Fatalf("expected %s in stderr, got %s", CodeSuffixCollision, stderr)
	}
}

func TestRunMapsStateCorrupt(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	if err := os.WriteFile(fixture.stateFile, []byte("{not-json"), 0o644); err != nil {
		t.Fatalf("write corrupt state: %v", err)
	}

	args := []string{"--state-file", fixture.stateFile, "-s", "11", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "sleep", "5"}
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, defaultRunDeps())
	if code == 0 {
		t.Fatalf("expected non-zero exit, stderr=%s", stderr)
	}
	if !strings.Contains(stderr, CodeStateCorrupt) {
		t.Fatalf("expected %s in stderr, got %s", CodeStateCorrupt, stderr)
	}
}

func TestRunMapsStateLockTimeout(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	paths, err := state.ResolvePaths(fixture.stateFile)
	if err != nil {
		t.Fatalf("resolve paths: %v", err)
	}
	if err := state.EnsureDir(paths); err != nil {
		t.Fatalf("ensure dir: %v", err)
	}
	host, _ := os.Hostname()
	meta := state.LockMetadata{PID: os.Getpid(), Host: host, Command: "test", StartedAt: time.Now().UTC()}
	rawMeta, err := json.Marshal(meta)
	if err != nil {
		t.Fatalf("marshal lock metadata: %v", err)
	}
	if err := os.WriteFile(paths.LockFile, append(rawMeta, '\n'), 0o600); err != nil {
		t.Fatalf("write lock file: %v", err)
	}

	deps := defaultRunDeps()
	deps.newStore = func(paths state.Paths) *state.Store {
		store := state.NewStore(paths)
		store.LockOptions.Timeout = 50 * time.Millisecond
		store.LockOptions.InitialBackoff = 5 * time.Millisecond
		store.LockOptions.MaxBackoff = 10 * time.Millisecond
		store.LockOptions.StaleAfter = 30 * time.Second
		return store
	}

	args := []string{"--state-file", fixture.stateFile, "-s", "12", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "sleep", "5"}
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, deps)
	if code == 0 {
		t.Fatalf("expected non-zero exit, stderr=%s", stderr)
	}
	if !strings.Contains(stderr, CodeStateLockTimeout) {
		t.Fatalf("expected %s in stderr, got %s", CodeStateLockTimeout, stderr)
	}
}

func TestRunMapsPrefixPoolExhausted(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	seedExhaustedSnapshot(t, fixture.stateFile)

	args := []string{"--state-file", fixture.stateFile, "-s", "13", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "sleep", "5"}
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, defaultRunDeps())
	if code == 0 {
		t.Fatalf("expected non-zero exit, stderr=%s", stderr)
	}
	if !strings.Contains(stderr, CodePrefixPoolExhausted) {
		t.Fatalf("expected %s in stderr, got %s", CodePrefixPoolExhausted, stderr)
	}
}

func TestRunMapsChildBindFailed(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	deps := defaultRunDeps()
	deps.bindFailAttempts = 2

	args := []string{"--state-file", fixture.stateFile, "-s", "14", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "bind-always-fail"}
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, deps)
	if code == 0 {
		t.Fatalf("expected non-zero exit, stderr=%s", stderr)
	}
	if !strings.Contains(stderr, CodeChildBindFailed) {
		t.Fatalf("expected %s in stderr, got %s", CodeChildBindFailed, stderr)
	}
}

func TestRunMapsEnvNameCollision(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	if err := os.WriteFile(filepath.Join(fixture.repoRoot, "portalmap.config.json"), []byte(`{"schema_version":1,"services":{"@portal/web":{"suffix":7},"portal-web":{"suffix":8}}}`), 0o644); err != nil {
		t.Fatalf("write root config: %v", err)
	}

	args := []string{"--state-file", fixture.stateFile, "-s", "07", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "sleep", "5"}
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, defaultRunDeps())
	if code == 0 {
		t.Fatalf("expected non-zero exit, stderr=%s", stderr)
	}
	if !strings.Contains(stderr, CodeEnvNameCollision) {
		t.Fatalf("expected %s in stderr, got %s", CodeEnvNameCollision, stderr)
	}
}

func seedExhaustedSnapshot(t *testing.T, stateFile string) {
	t.Helper()
	paths, err := state.ResolvePaths(stateFile)
	if err != nil {
		t.Fatalf("resolve paths: %v", err)
	}
	store := state.NewStore(paths)
	now := time.Now().UTC()
	_, err = store.Mutate(func(snapshot state.Snapshot) (state.Snapshot, error) {
		repo := state.RepoState{
			RepoID:       "repo_blocker",
			GitCommonDir: "/tmp/repo-blocker/.git",
			PackageName:  "@portal/blocker",
			Worktrees:    map[string]state.WorktreeState{},
			Services:     map[string]state.ServiceLease{},
		}
		for prefix := allocator.PrefixPoolMin; prefix <= allocator.PrefixPoolMax; prefix++ {
			worktreeID := "wt_" + strconv.Itoa(prefix)
			serviceKey := worktreeID + "|svc"
			repo.Worktrees[worktreeID] = state.WorktreeState{
				WorktreeID: worktreeID,
				Path:       "/tmp/blocked/" + strconv.Itoa(prefix),
				Prefix:     prefix,
				Status:     allocator.WorktreeStatusActive,
				UpdatedAt:  now,
			}
			repo.Services[serviceKey] = state.ServiceLease{
				ServiceKey:      serviceKey,
				WorktreeID:      worktreeID,
				PackageName:     "svc",
				Suffix:          1,
				Port:            prefix*100 + 1,
				PID:             os.Getpid(),
				PIDStartHint:    now,
				LeaseStatus:     allocator.LeaseStatusActive,
				LastHeartbeatAt: now,
				LeaseExpiresAt:  now.Add(10 * time.Minute),
			}
		}
		snapshot.Repos[repo.RepoID] = repo
		snapshot.UpdatedAt = now
		return snapshot, nil
	})
	if err != nil {
		t.Fatalf("seed exhausted snapshot: %v", err)
	}
}
