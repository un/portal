package state

import (
	"path/filepath"
	"testing"
)

func TestResolvePathsUsesOverride(t *testing.T) {
	override := filepath.Join(t.TempDir(), "custom-state.json")
	paths, err := ResolvePaths(override)
	if err != nil {
		t.Fatalf("resolve paths: %v", err)
	}

	if paths.StateFile != override {
		t.Fatalf("expected override state file %q, got %q", override, paths.StateFile)
	}
	if paths.LockFile != filepath.Join(filepath.Dir(override), defaultLockFileName) {
		t.Fatalf("unexpected lock file path %q", paths.LockFile)
	}
}

func TestResolvePathsUsesDefaultXDGStateHome(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_STATE_HOME", xdg)

	paths, err := ResolvePaths("")
	if err != nil {
		t.Fatalf("resolve default paths: %v", err)
	}

	expected := filepath.Join(xdg, "portalmap", defaultStateFileName)
	if paths.StateFile != expected {
		t.Fatalf("expected state file %q, got %q", expected, paths.StateFile)
	}
}

func TestEnsureDirCreatesStateDirectory(t *testing.T) {
	stateFile := filepath.Join(t.TempDir(), "nested", "state.json")
	paths, err := ResolvePaths(stateFile)
	if err != nil {
		t.Fatalf("resolve paths: %v", err)
	}

	if err := EnsureDir(paths); err != nil {
		t.Fatalf("ensure dir: %v", err)
	}
	if err := EnsureDir(paths); err != nil {
		t.Fatalf("ensure dir second call: %v", err)
	}
}
