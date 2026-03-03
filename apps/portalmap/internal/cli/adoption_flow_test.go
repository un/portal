package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMonorepoAdoptionRootAndAppInvocationDeterministicPorts(t *testing.T) {
	t.Setenv("PORTALMAP_TEST_HELPER_PROCESS", "1")
	fixture := newRunFixture(t)

	if err := os.WriteFile(filepath.Join(fixture.repoRoot, "package.json"), []byte(`{"name":"@portal/root","workspaces":["apps/*"]}`), 0o644); err != nil {
		t.Fatalf("rewrite root package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(fixture.repoRoot, "portalmap.config.json"), []byte(`{"schema_version":1,"services":{"@portal/web":{"suffix":7},"@portal/api":{"suffix":8}}}`), 0o644); err != nil {
		t.Fatalf("rewrite root config: %v", err)
	}

	apiDir := filepath.Join(fixture.repoRoot, "apps", "api")
	if err := os.MkdirAll(apiDir, 0o755); err != nil {
		t.Fatalf("mkdir api package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(apiDir, "package.json"), []byte(`{"name":"@portal/api","portalmap":{"suffix":8}}`), 0o644); err != nil {
		t.Fatalf("write api package: %v", err)
	}

	keys := []string{"PORT", "PORTALMAP_PREFIX", "PORTALMAP_SUFFIX", "PORT_PORTAL_WEB", "PORT_PORTAL_API"}

	appEnvPath := filepath.Join(t.TempDir(), "app-invoked-web.json")
	appArgs := []string{"--state-file", fixture.stateFile, "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "dump-env", appEnvPath}
	appArgs = append(appArgs, keys...)
	if code, _, stderr := runWithDepsInDir(t, fixture.appDir, appArgs, defaultRunDeps()); code != 0 {
		t.Fatalf("app-invoked web flow failed: code=%d stderr=%s", code, stderr)
	}

	rootWebEnvPath := filepath.Join(t.TempDir(), "root-invoked-web.json")
	rootWebArgs := []string{"--state-file", fixture.stateFile, "-s", "07", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "dump-env", rootWebEnvPath}
	rootWebArgs = append(rootWebArgs, keys...)
	if code, _, stderr := runWithDepsInDir(t, fixture.repoRoot, rootWebArgs, defaultRunDeps()); code != 0 {
		t.Fatalf("root-invoked web flow failed: code=%d stderr=%s", code, stderr)
	}

	appWebEnv := readJSONEnvMap(t, appEnvPath)
	rootWebEnv := readJSONEnvMap(t, rootWebEnvPath)

	if appWebEnv["PORT"] != "3107" {
		t.Fatalf("expected app-invoked web PORT=3107, got %q", appWebEnv["PORT"])
	}
	if rootWebEnv["PORT"] != appWebEnv["PORT"] {
		t.Fatalf("expected root/app web invocation to resolve same port, app=%q root=%q", appWebEnv["PORT"], rootWebEnv["PORT"])
	}
	if rootWebEnv["PORTALMAP_PREFIX"] != appWebEnv["PORTALMAP_PREFIX"] {
		t.Fatalf("expected root/app web invocation to reclaim same prefix, app=%q root=%q", appWebEnv["PORTALMAP_PREFIX"], rootWebEnv["PORTALMAP_PREFIX"])
	}
	if rootWebEnv["PORT_PORTAL_API"] != "3108" || appWebEnv["PORT_PORTAL_API"] != "3108" {
		t.Fatalf("expected deterministic sibling API port=3108, app=%q root=%q", appWebEnv["PORT_PORTAL_API"], rootWebEnv["PORT_PORTAL_API"])
	}

	appAPIEnvPath := filepath.Join(t.TempDir(), "app-invoked-api.json")
	appAPIArgs := []string{"--state-file", fixture.stateFile, "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "dump-env", appAPIEnvPath}
	appAPIArgs = append(appAPIArgs, keys...)
	if code, _, stderr := runWithDepsInDir(t, apiDir, appAPIArgs, defaultRunDeps()); code != 0 {
		t.Fatalf("app-invoked api flow failed: code=%d stderr=%s", code, stderr)
	}

	rootAPIEnvPath := filepath.Join(t.TempDir(), "root-invoked-api.json")
	rootAPIArgs := []string{"--state-file", fixture.stateFile, "-s", "08", "--", helperCommandBinary(), "-test.run=TestRunHelperProcess", "--", "dump-env", rootAPIEnvPath}
	rootAPIArgs = append(rootAPIArgs, keys...)
	if code, _, stderr := runWithDepsInDir(t, fixture.repoRoot, rootAPIArgs, defaultRunDeps()); code != 0 {
		t.Fatalf("root-invoked api flow failed: code=%d stderr=%s", code, stderr)
	}

	appAPIEnv := readJSONEnvMap(t, appAPIEnvPath)
	rootAPIEnv := readJSONEnvMap(t, rootAPIEnvPath)

	if appAPIEnv["PORT"] != "3108" {
		t.Fatalf("expected app-invoked api PORT=3108, got %q", appAPIEnv["PORT"])
	}
	if rootAPIEnv["PORT"] != appAPIEnv["PORT"] {
		t.Fatalf("expected root/app api invocation to resolve same port, app=%q root=%q", appAPIEnv["PORT"], rootAPIEnv["PORT"])
	}
	if rootAPIEnv["PORTALMAP_PREFIX"] != appAPIEnv["PORTALMAP_PREFIX"] {
		t.Fatalf("expected root/app api invocation to reclaim same prefix, app=%q root=%q", appAPIEnv["PORTALMAP_PREFIX"], rootAPIEnv["PORTALMAP_PREFIX"])
	}
}

func readJSONEnvMap(t *testing.T, path string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read env map %q: %v", path, err)
	}

	values := map[string]string{}
	if err := json.Unmarshal(raw, &values); err != nil {
		t.Fatalf("parse env map %q: %v", path, err)
	}
	return values
}
