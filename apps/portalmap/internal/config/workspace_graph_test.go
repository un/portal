package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscoverPackageGraphFromWorkspacesField(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, "package.json"), []byte(`{"name":"@portal/root","workspaces":["apps/*","packages/*"]}`), 0o644); err != nil {
		t.Fatalf("write root package: %v", err)
	}

	writeWorkspacePackage(t, repoRoot, "apps/web", `{"name":"@portal/web","portalmap":{"suffix":0}}`)
	writeWorkspacePackage(t, repoRoot, "packages/api", `{"name":"@portal/api","portalmap":{"suffix":1}}`)

	graph, err := DiscoverPackageGraph(repoRoot)
	if err != nil {
		t.Fatalf("discover graph: %v", err)
	}

	if len(graph.PackageNames) != 2 {
		t.Fatalf("expected 2 workspace packages, got %d", len(graph.PackageNames))
	}
	if graph.Packages["@portal/web"].Dir == "" {
		t.Fatalf("expected @portal/web in graph")
	}
	if graph.Packages["@portal/api"].Dir == "" {
		t.Fatalf("expected @portal/api in graph")
	}
}

func TestDiscoverPackageGraphFromPnpmWorkspace(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, "package.json"), []byte(`{"name":"@portal/root"}`), 0o644); err != nil {
		t.Fatalf("write root package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoRoot, "pnpm-workspace.yaml"), []byte("packages:\n  - apps/*\n"), 0o644); err != nil {
		t.Fatalf("write pnpm workspace: %v", err)
	}

	writeWorkspacePackage(t, repoRoot, "apps/web", `{"name":"@portal/web","portalmap":{"suffix":7}}`)

	graph, err := DiscoverPackageGraph(repoRoot)
	if err != nil {
		t.Fatalf("discover graph: %v", err)
	}

	if len(graph.PackageNames) != 1 || graph.PackageNames[0] != "@portal/web" {
		t.Fatalf("expected one workspace package @portal/web, got %v", graph.PackageNames)
	}
}

func TestDiscoverPackageGraphRequiresWorkspacePackageNames(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, "package.json"), []byte(`{"name":"@portal/root","workspaces":["apps/*"]}`), 0o644); err != nil {
		t.Fatalf("write root package: %v", err)
	}
	writeWorkspacePackage(t, repoRoot, "apps/web", `{"portalmap":{"suffix":7}}`)

	_, err := DiscoverPackageGraph(repoRoot)
	if !errors.Is(err, ErrWorkspacePackageNameMissing) {
		t.Fatalf("expected ErrWorkspacePackageNameMissing, got %v", err)
	}
}

func TestDiscoverPackageGraphSupportsRootAndAppInvocation(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, "package.json"), []byte(`{"name":"@portal/root","workspaces":["apps/*"]}`), 0o644); err != nil {
		t.Fatalf("write root package: %v", err)
	}
	appDir := filepath.Join(repoRoot, "apps", "web")
	writeWorkspacePackage(t, repoRoot, "apps/web", `{"name":"@portal/web","portalmap":{"suffix":7}}`)

	repoFromRoot, err := DiscoverRepo(repoRoot, "")
	if err != nil {
		t.Fatalf("discover repo from root: %v", err)
	}
	repoFromApp, err := DiscoverRepo(appDir, "")
	if err != nil {
		t.Fatalf("discover repo from app: %v", err)
	}

	if repoFromRoot.RepoRoot != repoFromApp.RepoRoot {
		t.Fatalf("expected same repo root, got %q and %q", repoFromRoot.RepoRoot, repoFromApp.RepoRoot)
	}

	graph, err := DiscoverPackageGraph(repoFromApp.RepoRoot)
	if err != nil {
		t.Fatalf("discover graph: %v", err)
	}
	if len(graph.PackageNames) != 1 || graph.PackageNames[0] != "@portal/web" {
		t.Fatalf("expected @portal/web in graph, got %v", graph.PackageNames)
	}
}

func TestDiagnoseWorkspacePatternsFlagsAdvancedSyntax(t *testing.T) {
	repoRoot := t.TempDir()
	initGitRepo(t, repoRoot)

	if err := os.WriteFile(filepath.Join(repoRoot, "package.json"), []byte(`{"name":"@portal/root","workspaces":["apps/*","!apps/legacy","packages/{web,api}","apps/**"]}`), 0o644); err != nil {
		t.Fatalf("write root package: %v", err)
	}
	writeWorkspacePackage(t, repoRoot, "apps/web", `{"name":"@portal/web","portalmap":{"suffix":7}}`)

	report, err := DiagnoseWorkspacePatterns(repoRoot)
	if err != nil {
		t.Fatalf("diagnose workspace patterns: %v", err)
	}

	if len(report.Patterns) != 4 {
		t.Fatalf("expected 4 workspace pattern records, got %d", len(report.Patterns))
	}

	issues := report.Issues
	if len(issues) < 3 {
		t.Fatalf("expected advanced syntax issues, got %v", issues)
	}

	if !containsIssueMessage(issues, "exclusion patterns are not supported") {
		t.Fatalf("expected negation pattern warning, got %v", issues)
	}
	if !containsIssueMessage(issues, "brace expansion patterns are not supported") {
		t.Fatalf("expected brace expansion warning, got %v", issues)
	}
	if !containsIssueMessage(issues, "recursive ** pattern support is partial") {
		t.Fatalf("expected recursive pattern info, got %v", issues)
	}
}

func containsIssueMessage(issues []WorkspacePatternIssue, needle string) bool {
	for _, issue := range issues {
		if strings.Contains(issue.Message, needle) {
			return true
		}
	}
	return false
}

func writeWorkspacePackage(t *testing.T, repoRoot string, relativeDir string, packageJSON string) {
	t.Helper()
	dir := filepath.Join(repoRoot, filepath.FromSlash(relativeDir))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", relativeDir, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(packageJSON), 0o644); err != nil {
		t.Fatalf("write package %s: %v", relativeDir, err)
	}
}
