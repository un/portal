package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/un/portal/apps/portalmap/internal/state"
)

func TestRunWrapperHappyPathLifecycle(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	deps := defaultRunDeps()
	deps.heartbeatInterval = 40 * time.Millisecond
	deps.bindFailWindow = 2 * time.Second

	events := make([]timedEvent, 0, 32)
	var eventsMu sync.Mutex
	deps.lifecycleHook = func(event string) {
		eventsMu.Lock()
		events = append(events, timedEvent{name: event, at: time.Now()})
		eventsMu.Unlock()
	}

	args := []string{"--state-file", fixture.stateFile, "-s", "07", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "assert-lease-and-sleep", fixture.stateFile, "220"}
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, deps)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d stderr=%s", code, stderr)
	}
	eventsMu.Lock()
	eventSnapshot := append([]timedEvent(nil), events...)
	eventsMu.Unlock()

	if countEvent(eventSnapshot, "start_lease") != 1 {
		t.Fatalf("expected one start_lease event, got %d", countEvent(eventSnapshot, "start_lease"))
	}
	if countEvent(eventSnapshot, "stop_lease") != 1 {
		t.Fatalf("expected one stop_lease event, got %d", countEvent(eventSnapshot, "stop_lease"))
	}

	childStart := firstEventTime(eventSnapshot, "child_started")
	firstHeartbeat := firstEventTime(eventSnapshot, "heartbeat_tick")
	if !firstHeartbeat.After(childStart) {
		t.Fatalf("expected heartbeat to start after child launch, child=%s heartbeat=%s", childStart, firstHeartbeat)
	}

	heartbeatTimes := eventTimes(eventSnapshot, "heartbeat_tick")
	if len(heartbeatTimes) < 2 {
		t.Fatalf("expected at least two heartbeat ticks, got %d", len(heartbeatTimes))
	}
	for i := 1; i < len(heartbeatTimes); i++ {
		delta := heartbeatTimes[i].Sub(heartbeatTimes[i-1])
		if delta < 15*time.Millisecond {
			t.Fatalf("heartbeat ticks are too close together (%s)", delta)
		}
	}

	stoppedAt := firstEventTime(eventSnapshot, "heartbeat_stopped")
	for _, e := range eventSnapshot {
		if e.name == "heartbeat_tick" && e.at.After(stoppedAt) {
			t.Fatalf("heartbeat tick recorded after heartbeat_stopped event: %#v", e)
		}
	}

	snapshot := readSnapshotFile(t, fixture.stateFile)
	if activeLeases(snapshot) != 0 {
		t.Fatalf("expected no active leases after exit, got %d", activeLeases(snapshot))
	}
}

func TestRunWrapperBindFailureRetry(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	attemptFile := filepath.Join(t.TempDir(), "attempts.txt")

	deps := defaultRunDeps()
	deps.heartbeatInterval = 40 * time.Millisecond
	deps.bindFailWindow = 2 * time.Second
	events := make([]string, 0, 16)
	deps.lifecycleHook = func(event string) {
		events = append(events, event)
	}

	args := []string{"--state-file", fixture.stateFile, "-s", "08", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "bind-fail-once", attemptFile}
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, deps)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d stderr=%s", code, stderr)
	}

	rawAttempts, err := os.ReadFile(attemptFile)
	if err != nil {
		t.Fatalf("read attempts: %v", err)
	}
	attempts, err := strconv.Atoi(strings.TrimSpace(string(rawAttempts)))
	if err != nil {
		t.Fatalf("parse attempts: %v", err)
	}
	if attempts != 2 {
		t.Fatalf("expected two child attempts, got %d", attempts)
	}

	if countString(events, "start_lease") != 2 {
		t.Fatalf("expected two start_lease events, got %d", countString(events, "start_lease"))
	}
	if countString(events, "stop_lease") != 2 {
		t.Fatalf("expected two stop_lease events, got %d", countString(events, "stop_lease"))
	}

	snapshot := readSnapshotFile(t, fixture.stateFile)
	if activeLeases(snapshot) != 0 {
		t.Fatalf("expected no active leases after retry flow, got %d", activeLeases(snapshot))
	}
}

func TestRunWrapperBindFailureRetryByPortOccupancy(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)

	blocked, err := net.Listen("tcp", "127.0.0.1:3116")
	if err != nil {
		t.Fatalf("pre-bind blocked port: %v", err)
	}
	defer func() {
		_ = blocked.Close()
	}()

	deps := defaultRunDeps()
	deps.bindFailAttempts = 3
	deps.bindFailWindow = 2 * time.Second

	args := []string{"--state-file", fixture.stateFile, "-s", "16", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "bind-on-port-or-fail"}
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, deps)
	if code != 0 {
		t.Fatalf("expected retry flow to recover, got code %d stderr=%s", code, stderr)
	}
	if !strings.Contains(stderr, "bind conflict detected") {
		t.Fatalf("expected retry diagnostics in stderr, got %s", stderr)
	}

	snapshot := readSnapshotFile(t, fixture.stateFile)
	if activeLeases(snapshot) != 0 {
		t.Fatalf("expected no active leases after retry flow, got %d", activeLeases(snapshot))
	}
	if got := extractSingleWorktreePrefix(t, snapshot); got != 32 {
		t.Fatalf("expected retry to avoid blocked prefix and settle on 32, got %d", got)
	}
}

func TestRunWrapperNoRetryStopsOnBindFailure(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)

	blocked, err := net.Listen("tcp", "127.0.0.1:3117")
	if err != nil {
		t.Fatalf("pre-bind blocked port: %v", err)
	}
	defer func() {
		_ = blocked.Close()
	}()

	args := []string{"--state-file", fixture.stateFile, "-s", "17", "--no-retry", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "bind-on-port-or-fail"}
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, defaultRunDeps())
	if code == 0 {
		t.Fatalf("expected no-retry run to fail, stderr=%s", stderr)
	}
	if strings.Contains(stderr, "retrying allocation") {
		t.Fatalf("expected no retry diagnostics when --no-retry is set, got %s", stderr)
	}
}

func TestRunWrapperSignalShutdownStopsLease(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	startMarker := filepath.Join(t.TempDir(), "child-started")

	syntheticSignals := make(chan os.Signal, 2)
	deps := defaultRunDeps()
	deps.heartbeatInterval = 40 * time.Millisecond
	deps.notifySignals = func(ch chan<- os.Signal) {
		go func() {
			for sig := range syntheticSignals {
				ch <- sig
			}
		}()
	}
	deps.stopSignalNotify = func(chan<- os.Signal) {}

	args := []string{"--state-file", fixture.stateFile, "-s", "09", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "wait-signal", startMarker}
	invocation, err := ParseArgs(args)
	if err != nil {
		t.Fatalf("parse args: %v", err)
	}

	resultCh := make(chan int, 1)
	errCh := make(chan error, 1)
	go func() {
		previous, err := os.Getwd()
		if err != nil {
			errCh <- err
			return
		}
		if err := os.Chdir(fixture.appDir); err != nil {
			errCh <- err
			return
		}
		defer func() {
			_ = os.Chdir(previous)
		}()

		var stdout bytes.Buffer
		var stderr bytes.Buffer
		_ = stdout
		_ = stderr
		resultCh <- executeRun(invocation, &stdout, &stderr, deps)
	}()

	waitForFile(t, startMarker, 3*time.Second)
	syntheticSignals <- syscall.SIGTERM

	select {
	case err := <-errCh:
		t.Fatalf("signal test run setup failed: %v", err)
	case code := <-resultCh:
		if code != 143 {
			t.Fatalf("expected signal-mirrored exit code 143, got %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for signal shutdown")
	}

	close(syntheticSignals)
	snapshot := readSnapshotFile(t, fixture.stateFile)
	if activeLeases(snapshot) != 0 {
		t.Fatalf("expected no active leases after signal shutdown, got %d", activeLeases(snapshot))
	}
}

func TestRunWrapperAbruptChildExitConvergesLeaseState(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	pidFile := filepath.Join(t.TempDir(), "child.pid")

	args := []string{"--state-file", fixture.stateFile, "-s", "18", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "write-pid-and-sleep", pidFile, "5000"}
	invocation, err := ParseArgs(args)
	if err != nil {
		t.Fatalf("parse args: %v", err)
	}

	resultCh := make(chan int, 1)
	errCh := make(chan error, 1)
	go func() {
		previous, err := os.Getwd()
		if err != nil {
			errCh <- err
			return
		}
		if err := os.Chdir(fixture.appDir); err != nil {
			errCh <- err
			return
		}
		defer func() {
			_ = os.Chdir(previous)
		}()

		var stdout bytes.Buffer
		var stderr bytes.Buffer
		resultCh <- executeRun(invocation, &stdout, &stderr, defaultRunDeps())
	}()

	waitForFile(t, pidFile, 3*time.Second)
	rawPID, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("read child pid: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(rawPID)))
	if err != nil {
		t.Fatalf("parse child pid: %v", err)
	}
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
		t.Fatalf("kill child: %v", err)
	}

	select {
	case err := <-errCh:
		t.Fatalf("run setup failed: %v", err)
	case code := <-resultCh:
		if code != 137 {
			t.Fatalf("expected SIGKILL mirrored exit code 137, got %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for abrupt child exit")
	}

	snapshot := readSnapshotFile(t, fixture.stateFile)
	if activeLeases(snapshot) != 0 {
		t.Fatalf("expected no active leases after abrupt child exit, got %d", activeLeases(snapshot))
	}
}

func TestRunWrapperCooldownReclaim(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)
	deps := defaultRunDeps()
	deps.heartbeatInterval = 40 * time.Millisecond

	runOnce := func() {
		args := []string{"--state-file", fixture.stateFile, "-s", "10", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "sleep", "40"}
		code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, deps)
		if code != 0 {
			t.Fatalf("expected exit code 0, got %d stderr=%s", code, stderr)
		}
	}

	runOnce()
	first := readSnapshotFile(t, fixture.stateFile)
	firstPrefix := extractSingleWorktreePrefix(t, first)

	runOnce()
	second := readSnapshotFile(t, fixture.stateFile)
	secondPrefix := extractSingleWorktreePrefix(t, second)

	if firstPrefix != secondPrefix {
		t.Fatalf("expected cooldown reclaim to preserve prefix, got first=%d second=%d", firstPrefix, secondPrefix)
	}
}

func TestRunWrapperInjectsEnvContract(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)

	if err := os.WriteFile(filepath.Join(fixture.repoRoot, "package.json"), []byte(`{"name":"@portal/root","workspaces":["apps/*"]}`), 0o644); err != nil {
		t.Fatalf("rewrite root package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(fixture.repoRoot, "portalmap.config.json"), []byte(`{"schema_version":1,"services":{"@portal/web":{"suffix":7},"@portal/api":{"suffix":1}},"env":{"inject_urls":true,"inject_services_json":true}}`), 0o644); err != nil {
		t.Fatalf("rewrite root config: %v", err)
	}
	apiDir := filepath.Join(fixture.repoRoot, "apps", "api")
	if err := os.MkdirAll(apiDir, 0o755); err != nil {
		t.Fatalf("mkdir api app: %v", err)
	}
	if err := os.WriteFile(filepath.Join(apiDir, "package.json"), []byte(`{"name":"@portal/api","portalmap":{"suffix":1}}`), 0o644); err != nil {
		t.Fatalf("write api package: %v", err)
	}

	envFile := filepath.Join(t.TempDir(), "env.json")
	keys := []string{
		"PORT",
		"PORTALMAP_PREFIX",
		"PORTALMAP_SUFFIX",
		"PORTALMAP_REPO_ID",
		"PORTALMAP_WORKTREE_ID",
		"PORT_PORTAL_WEB",
		"PORT_PORTAL_API",
		"URL_PORTAL_WEB",
		"URL_PORTAL_API",
		"PORTALMAP_SERVICES_JSON",
	}

	args := []string{"--state-file", fixture.stateFile, "-s", "07", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "dump-env", envFile}
	args = append(args, keys...)
	code, _, stderr := runWithDepsInDir(t, fixture.appDir, args, defaultRunDeps())
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d stderr=%s", code, stderr)
	}

	rawEnv, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatalf("read env file: %v", err)
	}
	values := map[string]string{}
	if err := json.Unmarshal(rawEnv, &values); err != nil {
		t.Fatalf("parse env payload: %v", err)
	}

	if values["PORT"] != "3107" {
		t.Fatalf("expected PORT=3107, got %q", values["PORT"])
	}
	if values["PORTALMAP_PREFIX"] != "31" || values["PORTALMAP_SUFFIX"] != "07" {
		t.Fatalf("expected prefix/suffix metadata, got prefix=%q suffix=%q", values["PORTALMAP_PREFIX"], values["PORTALMAP_SUFFIX"])
	}
	if values["PORTALMAP_REPO_ID"] == "" || values["PORTALMAP_WORKTREE_ID"] == "" {
		t.Fatalf("expected repo/worktree ids, got repo=%q worktree=%q", values["PORTALMAP_REPO_ID"], values["PORTALMAP_WORKTREE_ID"])
	}
	if values["PORT_PORTAL_WEB"] != values["PORT"] {
		t.Fatalf("expected PORT_PORTAL_WEB to match PORT, got web=%q port=%q", values["PORT_PORTAL_WEB"], values["PORT"])
	}
	if values["PORT_PORTAL_API"] != "3101" {
		t.Fatalf("expected PORT_PORTAL_API=3101, got %q", values["PORT_PORTAL_API"])
	}
	if values["URL_PORTAL_API"] != "http://127.0.0.1:3101" {
		t.Fatalf("expected URL_PORTAL_API for sibling, got %q", values["URL_PORTAL_API"])
	}

	var services map[string]map[string]any
	if err := json.Unmarshal([]byte(values["PORTALMAP_SERVICES_JSON"]), &services); err != nil {
		t.Fatalf("parse services blob: %v", err)
	}
	if services["@portal/web"]["port"] != float64(3107) || services["@portal/api"]["port"] != float64(3101) {
		t.Fatalf("expected services blob ports to match, got %v", services)
	}
	if services["@portal/api"]["url"] != values["URL_PORTAL_API"] {
		t.Fatalf("expected services blob URL for api to match URL var, got blob=%v var=%q", services["@portal/api"]["url"], values["URL_PORTAL_API"])
	}
}

func TestRunHelperProcess(t *testing.T) {
	if os.Getenv("PORTALMAP_TEST_HELPER_PROCESS") != "1" {
		return
	}

	mode, rest := helperModeAndArgs(os.Args)
	if mode == "" {
		os.Exit(2)
	}

	signal.Reset(syscall.SIGINT, syscall.SIGTERM)

	switch mode {
	case "assert-lease-and-sleep":
		if len(rest) < 2 {
			os.Exit(2)
		}
		stateFile := rest[0]
		sleepMS, err := strconv.Atoi(rest[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid sleep ms: %v\n", err)
			os.Exit(2)
		}
		raw, err := os.ReadFile(stateFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read state file: %v\n", err)
			os.Exit(21)
		}
		if !bytes.Contains(raw, []byte(`"lease_status": "active"`)) {
			fmt.Fprintf(os.Stderr, "state did not contain active lease\n")
			os.Exit(22)
		}
		time.Sleep(time.Duration(sleepMS) * time.Millisecond)
		os.Exit(0)
	case "bind-fail-once":
		if len(rest) < 1 {
			os.Exit(2)
		}
		attemptFile := rest[0]
		attempt := incrementAttemptFile(attemptFile)
		if attempt == 1 {
			fmt.Fprintln(os.Stderr, "listen tcp :0: bind: address already in use (EADDRINUSE)")
			os.Exit(1)
		}
		time.Sleep(60 * time.Millisecond)
		os.Exit(0)
	case "bind-always-fail":
		fmt.Fprintln(os.Stderr, "listen tcp :0: bind: address already in use (EADDRINUSE)")
		os.Exit(1)
	case "bind-on-port-or-fail":
		port := strings.TrimSpace(os.Getenv("PORT"))
		if port == "" {
			os.Exit(2)
		}
		ln, err := net.Listen("tcp", "127.0.0.1:"+port)
		if err != nil {
			os.Exit(1)
		}
		_ = ln.Close()
		os.Exit(0)
	case "wait-signal":
		if len(rest) < 1 {
			os.Exit(2)
		}
		marker := rest[0]
		if err := os.WriteFile(marker, []byte("started"), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write marker: %v\n", err)
			os.Exit(2)
		}
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigCh
		os.Exit(128 + int(sig.(syscall.Signal)))
	case "sleep":
		if len(rest) < 1 {
			os.Exit(2)
		}
		sleepMS, err := strconv.Atoi(rest[0])
		if err != nil {
			os.Exit(2)
		}
		time.Sleep(time.Duration(sleepMS) * time.Millisecond)
		os.Exit(0)
	case "write-pid-and-sleep":
		if len(rest) < 2 {
			os.Exit(2)
		}
		pidPath := rest[0]
		sleepMS, err := strconv.Atoi(rest[1])
		if err != nil {
			os.Exit(2)
		}
		if err := os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
			os.Exit(2)
		}
		time.Sleep(time.Duration(sleepMS) * time.Millisecond)
		os.Exit(0)
	case "dump-env":
		if len(rest) < 2 {
			os.Exit(2)
		}
		outPath := rest[0]
		keys := rest[1:]
		payload := make(map[string]string, len(keys))
		for _, key := range keys {
			payload[key] = os.Getenv(key)
		}
		encoded, err := json.Marshal(payload)
		if err != nil {
			fmt.Fprintf(os.Stderr, "marshal env payload: %v\n", err)
			os.Exit(2)
		}
		if err := os.WriteFile(outPath, encoded, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write env payload: %v\n", err)
			os.Exit(2)
		}
		os.Exit(0)
	default:
		os.Exit(2)
	}
}

type runFixture struct {
	repoRoot  string
	appDir    string
	stateFile string
}

func newRunFixture(t *testing.T) runFixture {
	t.Helper()
	repoRoot := t.TempDir()
	gitInit(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, "package.json"), []byte(`{"name":"@portal/root"}`), 0o644); err != nil {
		t.Fatalf("write root package: %v", err)
	}

	if err := os.WriteFile(filepath.Join(repoRoot, "portalmap.config.json"), []byte(`{"schema_version":1,"services":{"@portal/web":{"suffix":7}}}`), 0o644); err != nil {
		t.Fatalf("write root config: %v", err)
	}

	appDir := filepath.Join(repoRoot, "apps", "web")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatalf("mkdir app: %v", err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "package.json"), []byte(`{"name":"@portal/web","portalmap":{"suffix":7}}`), 0o644); err != nil {
		t.Fatalf("write app package: %v", err)
	}

	stateFile := filepath.Join(t.TempDir(), "portalmap.state.json")
	return runFixture{repoRoot: repoRoot, appDir: appDir, stateFile: stateFile}
}

func gitInit(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("git", "-C", dir, "init")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init failed: %v (%s)", err, string(output))
	}
}

func helperCommandBinary() string {
	return os.Args[0]
}

func runWithDepsInDir(t *testing.T, dir string, args []string, deps runDeps) (int, string, string) {
	t.Helper()
	invocation, err := ParseArgs(args)
	if err != nil {
		t.Fatalf("parse args: %v", err)
	}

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
	code := executeRun(invocation, &stdout, &stderr, deps)
	return code, stdout.String(), stderr.String()
}

func helperModeAndArgs(argv []string) (string, []string) {
	for i := 0; i < len(argv); i++ {
		if argv[i] == "--" && i+1 < len(argv) {
			return argv[i+1], argv[i+2:]
		}
	}
	return "", nil
}

func incrementAttemptFile(path string) int {
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "read attempts file: %v\n", err)
		os.Exit(2)
	}
	count := 0
	if len(raw) > 0 {
		count, _ = strconv.Atoi(strings.TrimSpace(string(raw)))
	}
	count++
	if err := os.WriteFile(path, []byte(strconv.Itoa(count)), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write attempts file: %v\n", err)
		os.Exit(2)
	}
	return count
}

func readSnapshotFile(t *testing.T, stateFile string) state.Snapshot {
	t.Helper()
	paths, err := state.ResolvePaths(stateFile)
	if err != nil {
		t.Fatalf("resolve paths: %v", err)
	}
	store := state.NewStore(paths)
	snapshot, err := store.ReadSnapshot()
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	return snapshot
}

func activeLeases(snapshot state.Snapshot) int {
	count := 0
	for _, repo := range snapshot.Repos {
		for _, lease := range repo.Services {
			if lease.LeaseStatus == "active" {
				count++
			}
		}
	}
	return count
}

func extractSingleWorktreePrefix(t *testing.T, snapshot state.Snapshot) int {
	t.Helper()
	for _, repo := range snapshot.Repos {
		for _, worktree := range repo.Worktrees {
			if worktree.Prefix > 0 {
				return worktree.Prefix
			}
		}
	}
	t.Fatal("expected one worktree with prefix")
	return 0
}

func waitForFile(t *testing.T, path string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for file %s", path)
}

type timedEvent struct {
	name string
	at   time.Time
}

func countEvent(events []timedEvent, name string) int {
	count := 0
	for _, event := range events {
		if event.name == name {
			count++
		}
	}
	return count
}

func countString(events []string, name string) int {
	count := 0
	for _, event := range events {
		if event == name {
			count++
		}
	}
	return count
}

func firstEventTime(events []timedEvent, name string) time.Time {
	for _, event := range events {
		if event.name == name {
			return event.at
		}
	}
	return time.Time{}
}

func eventTimes(events []timedEvent, name string) []time.Time {
	out := make([]time.Time, 0, len(events))
	for _, event := range events {
		if event.name == name {
			out = append(out, event.at)
		}
	}
	return out
}
