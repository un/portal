package identity

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeriveRepoIDUsesCanonicalPath(t *testing.T) {
	temp := t.TempDir()
	repoDir := filepath.Join(temp, "repo")
	if err := os.Mkdir(repoDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	idA, err := DeriveRepoID(repoDir)
	if err != nil {
		t.Fatalf("derive repo id A: %v", err)
	}

	idB, err := DeriveRepoID(filepath.Join(repoDir, "."))
	if err != nil {
		t.Fatalf("derive repo id B: %v", err)
	}

	if idA != idB {
		t.Fatalf("expected canonicalized ids to match, got %q and %q", idA, idB)
	}
}

func TestDeriveWorktreeIDDifferentPaths(t *testing.T) {
	temp := t.TempDir()
	wtA := filepath.Join(temp, "wt-a")
	wtB := filepath.Join(temp, "wt-b")

	if err := os.Mkdir(wtA, 0o755); err != nil {
		t.Fatalf("mkdir wtA: %v", err)
	}
	if err := os.Mkdir(wtB, 0o755); err != nil {
		t.Fatalf("mkdir wtB: %v", err)
	}

	idA, err := DeriveWorktreeID(wtA)
	if err != nil {
		t.Fatalf("derive wtA: %v", err)
	}
	idB, err := DeriveWorktreeID(wtB)
	if err != nil {
		t.Fatalf("derive wtB: %v", err)
	}

	if idA == idB {
		t.Fatalf("expected different worktree ids, both were %q", idA)
	}
}

func TestServiceKey(t *testing.T) {
	key := ServiceKey("wt_123", "@portal/web")
	if key != "wt_123|@portal/web" {
		t.Fatalf("unexpected service key: %q", key)
	}
}
