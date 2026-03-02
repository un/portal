package config

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestResolveSuffixPrecedenceCLIOverAppAndRoot(t *testing.T) {
	repoRoot, appDir := setupConfigFixture(t, `{"schema_version":1,"services":{"@portal/web":{"suffix":3}}}`, `{"name":"@portal/web","portalmap":{"suffix":7}}`)

	cli := "42"
	resolved, err := ResolveSuffix(appDir, &cli)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	if resolved.Suffix != 42 || resolved.Source != SourceCLI {
		t.Fatalf("expected cli suffix 42, got %+v", resolved)
	}
	if resolved.RepoRoot != "" {
		t.Fatalf("expected no repo root lookup for cli resolution, got %q", resolved.RepoRoot)
	}
	_ = repoRoot
}

func TestResolveSuffixPrecedenceAppOverRoot(t *testing.T) {
	_, appDir := setupConfigFixture(t, `{"schema_version":1,"services":{"@portal/web":{"suffix":7}}}`, `{"name":"@portal/web","portalmap":{"suffix":7}}`)

	resolved, err := ResolveSuffix(appDir, nil)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	if resolved.Suffix != 7 || resolved.Source != SourceApp {
		t.Fatalf("expected app suffix 7, got %+v", resolved)
	}
}

func TestResolveSuffixUsesRootWhenAppMissingSuffix(t *testing.T) {
	_, appDir := setupConfigFixture(t, `{"schema_version":1,"services":{"@portal/web":{"suffix":3}}}`, `{"name":"@portal/web"}`)

	resolved, err := ResolveSuffix(appDir, nil)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	if resolved.Suffix != 3 || resolved.Source != SourceRoot {
		t.Fatalf("expected root suffix 3, got %+v", resolved)
	}
}

func TestResolveSuffixUnresolvedWithoutSources(t *testing.T) {
	_, appDir := setupConfigFixture(t, `{"schema_version":1,"services":{}}`, `{"name":"@portal/web"}`)

	_, err := ResolveSuffix(appDir, nil)
	if !errors.Is(err, ErrSuffixUnresolved) {
		t.Fatalf("expected ErrSuffixUnresolved, got %v", err)
	}
}

func TestResolveSuffixDetectsAppRootCollision(t *testing.T) {
	_, appDir := setupConfigFixture(t, `{"schema_version":1,"services":{"@portal/web":{"suffix":3}}}`, `{"name":"@portal/web","portalmap":{"suffix":7}}`)

	_, err := ResolveSuffix(appDir, nil)
	if !errors.Is(err, ErrSuffixCollision) {
		t.Fatalf("expected ErrSuffixCollision, got %v", err)
	}
}

func TestDiscoverRepoReturnsGitCommonDir(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	ctx, err := DiscoverRepo(repoRoot, "")
	if err != nil {
		t.Fatalf("discover repo: %v", err)
	}
	canonicalExpected, err := filepath.EvalSymlinks(repoRoot)
	if err != nil {
		t.Fatalf("eval symlinks expected: %v", err)
	}
	canonicalActual, err := filepath.EvalSymlinks(ctx.RepoRoot)
	if err != nil {
		t.Fatalf("eval symlinks actual: %v", err)
	}
	if canonicalActual != canonicalExpected {
		t.Fatalf("expected repo root %q, got %q", canonicalExpected, canonicalActual)
	}
	if ctx.GitCommonDir == "" {
		t.Fatal("expected git common dir")
	}
}

func TestDiscoverRepoOutsideGitFails(t *testing.T) {
	_, err := DiscoverRepo(t.TempDir(), "")
	if !errors.Is(err, ErrRepoNotFound) {
		t.Fatalf("expected ErrRepoNotFound, got %v", err)
	}
}

func TestDiscoverPackagesRequiresServiceName(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	appDir := filepath.Join(repoRoot, "apps", "web")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatalf("mkdir app: %v", err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "package.json"), []byte(`{"portalmap":{"suffix":7}}`), 0o644); err != nil {
		t.Fatalf("write package: %v", err)
	}

	_, err := DiscoverPackages(appDir, repoRoot)
	if !errors.Is(err, ErrServicePackageNameMissing) {
		t.Fatalf("expected ErrServicePackageNameMissing, got %v", err)
	}
}

func setupConfigFixture(t *testing.T, rootConfig string, appPackage string) (string, string) {
	t.Helper()

	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, RootConfigFileName), []byte(rootConfig), 0o644); err != nil {
		t.Fatalf("write root config: %v", err)
	}

	appDir := filepath.Join(repoRoot, "apps", "web")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatalf("mkdir app dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "package.json"), []byte(appPackage), 0o644); err != nil {
		t.Fatalf("write app package: %v", err)
	}

	return repoRoot, appDir
}

func initGitRepo(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("git", "-C", dir, "init")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init failed: %v (%s)", err, string(output))
	}
}
