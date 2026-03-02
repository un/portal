package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildServiceSuffixMapPrecedence(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, "package.json"), []byte(`{"name":"@portal/root","workspaces":["apps/*"]}`), 0o644); err != nil {
		t.Fatalf("write root package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoRoot, RootConfigFileName), []byte(`{"schema_version":1,"services":{"@portal/web":{"suffix":7},"@portal/api":{"suffix":1},"@portal/worker":{"suffix":9}}}`), 0o644); err != nil {
		t.Fatalf("write root config: %v", err)
	}

	writeWorkspacePackage(t, repoRoot, "apps/web", `{"name":"@portal/web","portalmap":{"suffix":7}}`)
	writeWorkspacePackage(t, repoRoot, "apps/api", `{"name":"@portal/api","portalmap":{"suffix":1}}`)

	packageCtx, err := DiscoverPackages(filepath.Join(repoRoot, "apps", "web"), repoRoot)
	if err != nil {
		t.Fatalf("discover package context: %v", err)
	}

	resolved, err := BuildServiceSuffixMap(repoRoot, packageCtx, SuffixResolution{Suffix: 42, Source: SourceCLI, PackageName: "@portal/web"})
	if err != nil {
		t.Fatalf("build map: %v", err)
	}

	if got := resolved.Services["@portal/web"]; got.Suffix != 42 || got.Source != SourceCLI {
		t.Fatalf("expected current service to use cli suffix 42, got %+v", got)
	}
	if got := resolved.Services["@portal/api"]; got.Suffix != 1 || got.Source != SourceApp {
		t.Fatalf("expected @portal/api app suffix 1, got %+v", got)
	}
	if got := resolved.Services["@portal/worker"]; got.Suffix != 9 || got.Source != SourceRoot {
		t.Fatalf("expected @portal/worker root suffix 9, got %+v", got)
	}
}

func TestBuildServiceSuffixMapDuplicateSuffixFails(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, "package.json"), []byte(`{"name":"@portal/root","workspaces":["apps/*"]}`), 0o644); err != nil {
		t.Fatalf("write root package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoRoot, RootConfigFileName), []byte(`{"schema_version":1,"services":{"@portal/web":{"suffix":7},"@portal/api":{"suffix":7}}}`), 0o644); err != nil {
		t.Fatalf("write root config: %v", err)
	}

	writeWorkspacePackage(t, repoRoot, "apps/web", `{"name":"@portal/web","portalmap":{"suffix":7}}`)
	writeWorkspacePackage(t, repoRoot, "apps/api", `{"name":"@portal/api"}`)

	packageCtx, err := DiscoverPackages(filepath.Join(repoRoot, "apps", "web"), repoRoot)
	if err != nil {
		t.Fatalf("discover package context: %v", err)
	}

	_, err = BuildServiceSuffixMap(repoRoot, packageCtx, SuffixResolution{Suffix: 7, Source: SourceApp, PackageName: "@portal/web"})
	if !errors.Is(err, ErrSuffixCollision) {
		t.Fatalf("expected ErrSuffixCollision, got %v", err)
	}
}

func TestBuildServiceSuffixMapMissingSuffixFails(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, "package.json"), []byte(`{"name":"@portal/root","workspaces":["apps/*"]}`), 0o644); err != nil {
		t.Fatalf("write root package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoRoot, RootConfigFileName), []byte(`{"schema_version":1,"services":{"@portal/web":{"suffix":7},"@portal/api":{}}}`), 0o644); err != nil {
		t.Fatalf("write root config: %v", err)
	}

	writeWorkspacePackage(t, repoRoot, "apps/web", `{"name":"@portal/web","portalmap":{"suffix":7}}`)

	packageCtx, err := DiscoverPackages(filepath.Join(repoRoot, "apps", "web"), repoRoot)
	if err != nil {
		t.Fatalf("discover package context: %v", err)
	}

	_, err = BuildServiceSuffixMap(repoRoot, packageCtx, SuffixResolution{Suffix: 7, Source: SourceApp, PackageName: "@portal/web"})
	if !errors.Is(err, ErrSuffixUnresolved) {
		t.Fatalf("expected ErrSuffixUnresolved, got %v", err)
	}
	if !strings.Contains(err.Error(), "@portal/api") {
		t.Fatalf("expected missing package in error message, got %v", err)
	}
}

func TestBuildServiceSuffixMapEnvToggles(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, "package.json"), []byte(`{"name":"@portal/root","workspaces":["apps/*"]}`), 0o644); err != nil {
		t.Fatalf("write root package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoRoot, RootConfigFileName), []byte(`{"schema_version":1,"services":{"@portal/web":{"suffix":7}},"env":{"inject_urls":false,"inject_services_json":false}}`), 0o644); err != nil {
		t.Fatalf("write root config: %v", err)
	}

	writeWorkspacePackage(t, repoRoot, "apps/web", `{"name":"@portal/web","portalmap":{"suffix":7}}`)
	packageCtx, err := DiscoverPackages(filepath.Join(repoRoot, "apps", "web"), repoRoot)
	if err != nil {
		t.Fatalf("discover package context: %v", err)
	}

	resolved, err := BuildServiceSuffixMap(repoRoot, packageCtx, SuffixResolution{Suffix: 7, Source: SourceApp, PackageName: "@portal/web"})
	if err != nil {
		t.Fatalf("build map: %v", err)
	}
	if resolved.InjectURLs {
		t.Fatal("expected inject_urls toggle to disable URL injection")
	}
	if resolved.InjectServicesJSON {
		t.Fatal("expected inject_services_json toggle to disable services JSON injection")
	}
}
