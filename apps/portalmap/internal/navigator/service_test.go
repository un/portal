package navigator

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/un/portal/apps/portalmap/internal/state"
)

func TestServiceDynamicListenerAddRemove(t *testing.T) {
	store := newNavigatorStore(t)
	aliasBase := pickAliasBasePort(t)
	suffix := 7
	aliasURL := fmt.Sprintf("http://127.0.0.1:%d/", aliasBase+suffix)

	setLeases(t, store, nil)
	_, _ = startNavigatorService(t, store, ServiceOptions{AliasBasePort: aliasBase, ScanInterval: 25 * time.Millisecond})

	setLeases(t, store, []leaseSeed{{
		RepoID:       "repo-a",
		RepoName:     "alpha",
		WorktreeID:   "wt-a",
		WorktreePath: "/tmp/repo-a",
		Branch:       "main",
		PackageName:  "@alpha/web",
		Suffix:       suffix,
		Port:         3107,
		LeaseStatus:  "active",
	}})

	waitForHTTPStatus(t, aliasURL, http.StatusOK, 3*time.Second)

	setLeases(t, store, nil)
	waitForUnavailable(t, aliasURL, 3*time.Second)
}

func TestServiceChooserRendersMultipleTargets(t *testing.T) {
	store := newNavigatorStore(t)
	aliasBase := pickAliasBasePort(t)
	suffix := 5
	aliasURL := fmt.Sprintf("http://127.0.0.1:%d/", aliasBase+suffix)

	setLeases(t, store, []leaseSeed{
		{
			RepoID:       "repo-z",
			RepoName:     "zeta",
			WorktreeID:   "wt-z",
			WorktreePath: "/tmp/zeta",
			Branch:       "feature/z",
			PackageName:  "@zeta/web",
			Suffix:       suffix,
			Port:         3205,
			LeaseStatus:  "active",
		},
		{
			RepoID:       "repo-a",
			RepoName:     "alpha",
			WorktreeID:   "wt-a",
			WorktreePath: "/tmp/alpha",
			Branch:       "main",
			PackageName:  "@alpha/web",
			Suffix:       suffix,
			Port:         3105,
			LeaseStatus:  "active",
		},
	})

	_, _ = startNavigatorService(t, store, ServiceOptions{AliasBasePort: aliasBase, ScanInterval: 20 * time.Millisecond})
	waitForHTTPStatus(t, aliasURL, http.StatusOK, 3*time.Second)

	resp, err := http.Get(aliasURL)
	if err != nil {
		t.Fatalf("get chooser: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("read chooser: %v", err)
	}

	bodyText := string(body)
	if !strings.Contains(bodyText, "http://127.0.0.1:3105/") {
		t.Fatalf("expected chooser to include first target link, body=%s", bodyText)
	}
	if !strings.Contains(bodyText, "http://127.0.0.1:3205/") {
		t.Fatalf("expected chooser to include second target link, body=%s", bodyText)
	}
	if strings.Index(bodyText, "http://127.0.0.1:3105/") > strings.Index(bodyText, "http://127.0.0.1:3205/") {
		t.Fatalf("expected deterministic ordering with 3105 before 3205, body=%s", bodyText)
	}
}

func TestServicePreservesPathAndQueryInLinks(t *testing.T) {
	store := newNavigatorStore(t)
	aliasBase := pickAliasBasePort(t)
	suffix := 9
	requestPath := "/api/v1/items/%2Fencoded?x=1&y=two%20words"
	aliasURL := fmt.Sprintf("http://127.0.0.1:%d%s", aliasBase+suffix, requestPath)

	setLeases(t, store, []leaseSeed{{
		RepoID:       "repo-a",
		RepoName:     "alpha",
		WorktreeID:   "wt-a",
		WorktreePath: "/tmp/alpha",
		Branch:       "main",
		PackageName:  "@alpha/web",
		Suffix:       suffix,
		Port:         3109,
		LeaseStatus:  "active",
	}})

	_, _ = startNavigatorService(t, store, ServiceOptions{AliasBasePort: aliasBase, ScanInterval: 20 * time.Millisecond})
	waitForHTTPStatus(t, fmt.Sprintf("http://127.0.0.1:%d/", aliasBase+suffix), http.StatusOK, 3*time.Second)

	resp, err := http.Get(aliasURL)
	if err != nil {
		t.Fatalf("get chooser: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("read chooser body: %v", err)
	}

	href := firstHref(t, string(body))
	href = html.UnescapeString(href)
	want := "http://127.0.0.1:3109" + requestPath
	if href != want {
		t.Fatalf("expected preserved link %q, got %q", want, href)
	}
}

func TestAliasHandlerNoTargetState(t *testing.T) {
	handler := &aliasHandler{
		reader:        staticSnapshotReader{snapshot: state.NewSnapshot(time.Now().UTC())},
		aliasBasePort: 3000,
	}
	req := httptest.NewRequest(http.MethodGet, "http://localhost/health?verbose=1", nil)
	ctx := context.WithValue(req.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 3004})
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "No active targets") {
		t.Fatalf("expected no-target message, body=%s", rr.Body.String())
	}
}

func TestServiceBindConflictKeepsOtherAliasesServing(t *testing.T) {
	store := newNavigatorStore(t)
	aliasBase := pickAliasBasePort(t)
	conflictSuffix := 1
	healthySuffix := 2
	healthyURL := fmt.Sprintf("http://127.0.0.1:%d/", aliasBase+healthySuffix)

	setLeases(t, store, []leaseSeed{
		{
			RepoID:       "repo-a",
			RepoName:     "alpha",
			WorktreeID:   "wt-a",
			WorktreePath: "/tmp/alpha",
			Branch:       "main",
			PackageName:  "@alpha/web",
			Suffix:       conflictSuffix,
			Port:         3101,
			LeaseStatus:  "active",
		},
		{
			RepoID:       "repo-b",
			RepoName:     "beta",
			WorktreeID:   "wt-b",
			WorktreePath: "/tmp/beta",
			Branch:       "main",
			PackageName:  "@beta/web",
			Suffix:       healthySuffix,
			Port:         3102,
			LeaseStatus:  "active",
		},
	})

	conflictListener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", aliasBase+conflictSuffix))
	if err != nil {
		t.Fatalf("pre-bind conflict listener: %v", err)
	}
	defer func() {
		_ = conflictListener.Close()
	}()

	_, logs := startNavigatorService(t, store, ServiceOptions{AliasBasePort: aliasBase, ScanInterval: 25 * time.Millisecond})
	waitForHTTPStatus(t, healthyURL, http.StatusOK, 3*time.Second)

	if !strings.Contains(logs.String(), "alias 01 unavailable") {
		t.Fatalf("expected conflict warning in logs, got %s", logs.String())
	}
}

type staticSnapshotReader struct {
	snapshot state.Snapshot
}

func (s staticSnapshotReader) ReadSnapshot() (state.Snapshot, error) {
	return s.snapshot, nil
}

type leaseSeed struct {
	RepoID       string
	RepoName     string
	WorktreeID   string
	WorktreePath string
	Branch       string
	PackageName  string
	Suffix       int
	Port         int
	LeaseStatus  string
}

func newNavigatorStore(t *testing.T) *state.Store {
	t.Helper()
	stateFile := t.TempDir() + "/portalmap.state.json"
	paths, err := state.ResolvePaths(stateFile)
	if err != nil {
		t.Fatalf("resolve paths: %v", err)
	}
	return state.NewStore(paths)
}

func setLeases(t *testing.T, store *state.Store, leases []leaseSeed) {
	t.Helper()
	now := time.Now().UTC()
	_, err := store.Mutate(func(snapshot state.Snapshot) (state.Snapshot, error) {
		snapshot = state.NewSnapshot(now)
		for _, lease := range leases {
			repo := snapshot.Repos[lease.RepoID]
			if repo.RepoID == "" {
				repo = state.RepoState{
					RepoID:      lease.RepoID,
					PackageName: lease.RepoName,
					Worktrees:   map[string]state.WorktreeState{},
					Services:    map[string]state.ServiceLease{},
				}
			}
			repo.Worktrees[lease.WorktreeID] = state.WorktreeState{
				WorktreeID: lease.WorktreeID,
				Path:       lease.WorktreePath,
				Branch:     lease.Branch,
				Prefix:     lease.Port / 100,
				Status:     "active",
				UpdatedAt:  now,
			}
			serviceKey := fmt.Sprintf("%s|%s", lease.WorktreeID, lease.PackageName)
			repo.Services[serviceKey] = state.ServiceLease{
				ServiceKey:      serviceKey,
				WorktreeID:      lease.WorktreeID,
				PackageName:     lease.PackageName,
				Suffix:          lease.Suffix,
				Port:            lease.Port,
				PID:             1,
				PIDStartHint:    now,
				LeaseStatus:     lease.LeaseStatus,
				LastHeartbeatAt: now,
				LeaseExpiresAt:  now.Add(2 * time.Minute),
			}
			snapshot.Repos[lease.RepoID] = repo
		}
		return snapshot, nil
	})
	if err != nil {
		t.Fatalf("set leases: %v", err)
	}
}

func startNavigatorService(t *testing.T, store *state.Store, opts ServiceOptions) (context.CancelFunc, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	opts.Logger = &logs
	service := NewService(store, opts)

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- service.Run(ctx)
	}()

	t.Cleanup(func() {
		cancel()
		select {
		case err := <-errCh:
			if err != nil {
				t.Fatalf("navigator stopped with error: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for navigator shutdown")
		}
	})

	return cancel, &logs
}

func waitForHTTPStatus(t *testing.T, endpoint string, expected int, timeout time.Duration) {
	t.Helper()
	client := &http.Client{Timeout: 150 * time.Millisecond}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := client.Get(endpoint)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == expected {
				return
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for status %d from %s", expected, endpoint)
}

func waitForUnavailable(t *testing.T, endpoint string, timeout time.Duration) {
	t.Helper()
	client := &http.Client{Timeout: 150 * time.Millisecond}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := client.Get(endpoint)
		if err != nil {
			return
		}
		_ = resp.Body.Close()
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("expected %s to become unavailable", endpoint)
}

func pickAliasBasePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("acquire test port: %v", err)
	}
	defer func() {
		_ = listener.Close()
	}()
	port := listener.Addr().(*net.TCPAddr).Port
	if port > 65400 {
		port = 64000
	}
	return port
}

func firstHref(t *testing.T, body string) string {
	t.Helper()
	re := regexp.MustCompile(`href="([^"]+)"`)
	match := re.FindStringSubmatch(body)
	if len(match) < 2 {
		t.Fatalf("expected at least one href in chooser body: %s", body)
	}
	return match[1]
}
