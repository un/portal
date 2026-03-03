package cli

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/un/portal/apps/portalmap/internal/state"
)

func TestStatusJSONIncludesContractDiagnosticsAndAliasConflicts(t *testing.T) {
	fixture := newRunFixture(t)
	prepareDiagnosticsRepoFixture(t, fixture)
	seedDiagnosticsSnapshot(t, fixture.stateFile)

	conflict, err := net.Listen("tcp", "127.0.0.1:3007")
	if err != nil {
		t.Fatalf("pre-bind alias conflict: %v", err)
	}
	defer func() {
		_ = conflict.Close()
	}()

	code, stdout, stderr := runCLIInDir(t, fixture.appDir, []string{"status", "--json", "--state-file", fixture.stateFile})
	if code != 0 {
		t.Fatalf("status failed: code=%d stderr=%s", code, stderr)
	}

	var report map[string]any
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("parse status json: %v", err)
	}

	summary := report["summary"].(map[string]any)
	if summary["cooldown_count"].(float64) < 1 {
		t.Fatalf("expected cooldown details in summary, got %v", summary)
	}

	contract := report["service_contract"].(map[string]any)
	if !containsStringValue(contract["missing_suffixes"], "@portal/worker") {
		t.Fatalf("expected missing suffix diagnostic for @portal/worker, got %v", contract["missing_suffixes"])
	}
	if len(contract["env_collisions"].([]any)) == 0 {
		t.Fatalf("expected env collisions in diagnostics, got %v", contract["env_collisions"])
	}

	envOptions := contract["env_options"].(map[string]any)
	if envOptions["inject_urls"].(bool) || envOptions["inject_services_json"].(bool) {
		t.Fatalf("expected env toggles disabled in diagnostics, got %v", envOptions)
	}

	workspace := contract["workspace_patterns"].(map[string]any)
	issues := workspace["issues"].([]any)
	if len(issues) == 0 {
		t.Fatalf("expected workspace pattern issues, got %v", workspace)
	}

	aliases := report["aliases"].([]any)
	if len(aliases) == 0 {
		t.Fatalf("expected alias diagnostics, got %v", aliases)
	}
	firstAlias := aliases[0].(map[string]any)
	if firstAlias["status"] != "occupied" {
		t.Fatalf("expected alias conflict classification, got %v", firstAlias)
	}
}

func TestDoctorJSONReportsContractAndToggleChecks(t *testing.T) {
	fixture := newRunFixture(t)
	prepareDiagnosticsRepoFixture(t, fixture)
	seedDiagnosticsSnapshot(t, fixture.stateFile)

	code, stdout, stderr := runCLIInDir(t, fixture.appDir, []string{"doctor", "--json", "--state-file", fixture.stateFile})
	if code == 0 {
		t.Fatalf("expected doctor to fail on contract issues stderr=%s", stderr)
	}

	var report map[string]any
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("parse doctor json: %v", err)
	}

	if report["overall_status"] != "fail" {
		t.Fatalf("expected overall_status=fail, got %v", report["overall_status"])
	}

	checks := report["checks"].([]any)
	if !hasCheckStatus(checks, "suffix_completeness", "fail") {
		t.Fatalf("expected suffix_completeness fail check, got %v", checks)
	}
	if !hasCheckStatus(checks, "env_collisions", "fail") {
		t.Fatalf("expected env_collisions fail check, got %v", checks)
	}
	if !hasCheckStatus(checks, "env_payload_toggles", "warn") {
		t.Fatalf("expected env_payload_toggles warn check, got %v", checks)
	}
}

func TestGCJSONReportsCleanupActions(t *testing.T) {
	fixture := newRunFixture(t)
	seedGCStateForCleanup(t, fixture.stateFile)

	code, stdout, stderr := runCLIInDir(t, fixture.appDir, []string{"gc", "--json", "--state-file", fixture.stateFile})
	if code != 0 {
		t.Fatalf("gc failed: code=%d stderr=%s", code, stderr)
	}

	var report map[string]any
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("parse gc json: %v", err)
	}

	if !report["cleanup_ran"].(bool) {
		t.Fatalf("expected cleanup_ran=true, got %v", report)
	}
	cleanup := report["cleanup"].(map[string]any)
	if cleanup["ExpiredLeases"].(float64) < 1 {
		t.Fatalf("expected expired lease cleanup, got %v", cleanup)
	}
	if cleanup["ExpiredCooldowns"].(float64) < 1 {
		t.Fatalf("expected expired cooldown cleanup, got %v", cleanup)
	}
}

func TestGCSafeFailureWhenBackupInvalid(t *testing.T) {
	fixture := newRunFixture(t)
	paths, err := state.ResolvePaths(fixture.stateFile)
	if err != nil {
		t.Fatalf("resolve paths: %v", err)
	}
	if err := state.EnsureDir(paths); err != nil {
		t.Fatalf("ensure dir: %v", err)
	}
	if err := os.WriteFile(paths.StateFile, []byte("{broken"), 0o600); err != nil {
		t.Fatalf("write corrupt state: %v", err)
	}
	if err := os.WriteFile(paths.BackupFile, []byte("{broken-backup"), 0o600); err != nil {
		t.Fatalf("write corrupt backup: %v", err)
	}

	code, _, stderr := runCLIInDir(t, fixture.appDir, []string{"gc", "--repair", "--state-file", fixture.stateFile})
	if code == 0 {
		t.Fatalf("expected gc repair to fail when both state and backup are corrupt")
	}
	if !strings.Contains(stderr, CodeStateCorrupt) {
		t.Fatalf("expected %s in stderr, got %s", CodeStateCorrupt, stderr)
	}
}

func prepareDiagnosticsRepoFixture(t *testing.T, fixture runFixture) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(fixture.repoRoot, "package.json"), []byte(`{"name":"@portal/root","workspaces":["apps/*","!apps/legacy","apps/{web,api}"]}`), 0o644); err != nil {
		t.Fatalf("write root package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(fixture.repoRoot, "portalmap.config.json"), []byte(`{"schema_version":1,"services":{"@portal/web":{"suffix":7},"@portal/api":{"suffix":1},"portal-web":{"suffix":8}},"env":{"inject_urls":false,"inject_services_json":false}}`), 0o644); err != nil {
		t.Fatalf("write root config: %v", err)
	}
	apiDir := filepath.Join(fixture.repoRoot, "apps", "api")
	if err := os.MkdirAll(apiDir, 0o755); err != nil {
		t.Fatalf("mkdir api dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(apiDir, "package.json"), []byte(`{"name":"@portal/api","portalmap":{"suffix":1}}`), 0o644); err != nil {
		t.Fatalf("write api package: %v", err)
	}
	workerDir := filepath.Join(fixture.repoRoot, "apps", "worker")
	if err := os.MkdirAll(workerDir, 0o755); err != nil {
		t.Fatalf("mkdir worker dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workerDir, "package.json"), []byte(`{"name":"@portal/worker"}`), 0o644); err != nil {
		t.Fatalf("write worker package: %v", err)
	}
}

func seedDiagnosticsSnapshot(t *testing.T, stateFile string) {
	t.Helper()
	paths, err := state.ResolvePaths(stateFile)
	if err != nil {
		t.Fatalf("resolve state paths: %v", err)
	}
	store := state.NewStore(paths)
	now := time.Now().UTC()
	_, err = store.Mutate(func(snapshot state.Snapshot) (state.Snapshot, error) {
		repo := state.RepoState{RepoID: "repo", PackageName: "@portal/root", Worktrees: map[string]state.WorktreeState{}, Services: map[string]state.ServiceLease{}}
		hold := now.Add(2 * time.Minute)
		repo.Worktrees["wt-active"] = state.WorktreeState{WorktreeID: "wt-active", Path: "/tmp/repo/apps/web", Branch: "main", Prefix: 31, Status: "active", UpdatedAt: now}
		repo.Worktrees["wt-cooldown"] = state.WorktreeState{WorktreeID: "wt-cooldown", Path: "/tmp/repo/apps/api", Branch: "main", Prefix: 32, Status: "cooldown", HoldUntil: &hold, UpdatedAt: now}
		repo.Services["wt-active|@portal/web"] = state.ServiceLease{ServiceKey: "wt-active|@portal/web", WorktreeID: "wt-active", PackageName: "@portal/web", Suffix: 7, Port: 3107, LeaseStatus: "active", LastHeartbeatAt: now, LeaseExpiresAt: now.Add(45 * time.Second)}
		snapshot.Repos["repo"] = repo
		snapshot.UpdatedAt = now
		return snapshot, nil
	})
	if err != nil {
		t.Fatalf("seed diagnostics snapshot: %v", err)
	}
}

func seedGCStateForCleanup(t *testing.T, stateFile string) {
	t.Helper()
	paths, err := state.ResolvePaths(stateFile)
	if err != nil {
		t.Fatalf("resolve state paths: %v", err)
	}
	store := state.NewStore(paths)
	now := time.Now().UTC()
	staleHeartbeat := now.Add(-2 * time.Minute)
	expiredHold := now.Add(-time.Minute)
	_, err = store.Mutate(func(snapshot state.Snapshot) (state.Snapshot, error) {
		repo := state.RepoState{RepoID: "repo", Worktrees: map[string]state.WorktreeState{}, Services: map[string]state.ServiceLease{}}
		repo.Worktrees["wt-stale"] = state.WorktreeState{WorktreeID: "wt-stale", Prefix: 31, Status: "active", UpdatedAt: staleHeartbeat}
		repo.Worktrees["wt-cooldown"] = state.WorktreeState{WorktreeID: "wt-cooldown", Prefix: 32, Status: "cooldown", HoldUntil: &expiredHold, UpdatedAt: staleHeartbeat}
		repo.Services["wt-stale|svc"] = state.ServiceLease{ServiceKey: "wt-stale|svc", WorktreeID: "wt-stale", PackageName: "svc", Suffix: 0, Port: 3100, PID: -1, LeaseStatus: "active", LastHeartbeatAt: staleHeartbeat, LeaseExpiresAt: staleHeartbeat}
		snapshot.Repos["repo"] = repo
		snapshot.UpdatedAt = now
		return snapshot, nil
	})
	if err != nil {
		t.Fatalf("seed gc snapshot: %v", err)
	}
}

func runCLIInDir(t *testing.T, dir string, args []string) (int, string, string) {
	t.Helper()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir %q: %v", dir, err)
	}
	defer func() {
		_ = os.Chdir(previous)
	}()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := Run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func containsStringValue(value any, needle string) bool {
	items, ok := value.([]any)
	if !ok {
		return false
	}
	for _, item := range items {
		if text, ok := item.(string); ok && text == needle {
			return true
		}
	}
	return false
}

func hasCheckStatus(checks []any, id string, expectedStatus string) bool {
	for _, raw := range checks {
		check, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if check["id"] == id && check["status"] == expectedStatus {
			return true
		}
	}
	return false
}
