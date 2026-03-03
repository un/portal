package state

import (
	"os"
	"testing"
	"time"
)

func TestRepairDryRunReportsRestorableBackup(t *testing.T) {
	store := newTestStore(t)
	_, err := store.Mutate(func(snapshot Snapshot) (Snapshot, error) {
		snapshot.Repos["repo"] = RepoState{RepoID: "repo", Worktrees: map[string]WorktreeState{}, Services: map[string]ServiceLease{}}
		snapshot.UpdatedAt = time.Now().UTC()
		return snapshot, nil
	})
	if err != nil {
		t.Fatalf("seed state: %v", err)
	}

	if err := os.WriteFile(store.Paths.StateFile, []byte("{broken"), 0o600); err != nil {
		t.Fatalf("corrupt state file: %v", err)
	}

	report, err := store.Repair(RepairOptions{Restore: true, DryRun: true})
	if err != nil {
		t.Fatalf("dry-run repair: %v", err)
	}
	if report.Restored {
		t.Fatal("dry-run should not restore state")
	}
	if !report.BackupValid {
		t.Fatal("expected backup to be valid")
	}
}

func TestRepairRestoresFromBackup(t *testing.T) {
	store := newTestStore(t)
	_, err := store.Mutate(func(snapshot Snapshot) (Snapshot, error) {
		snapshot.Repos["repo"] = RepoState{RepoID: "repo", Worktrees: map[string]WorktreeState{}, Services: map[string]ServiceLease{}}
		snapshot.UpdatedAt = time.Now().UTC()
		return snapshot, nil
	})
	if err != nil {
		t.Fatalf("seed state: %v", err)
	}

	if err := os.WriteFile(store.Paths.StateFile, []byte("{broken"), 0o600); err != nil {
		t.Fatalf("corrupt state file: %v", err)
	}

	report, err := store.Repair(RepairOptions{Restore: true})
	if err != nil {
		t.Fatalf("repair restore: %v", err)
	}
	if !report.Restored {
		t.Fatal("expected restore to run")
	}

	snapshot, err := store.ReadSnapshot()
	if err != nil {
		t.Fatalf("read repaired snapshot: %v", err)
	}
	if _, ok := snapshot.Repos["repo"]; !ok {
		t.Fatal("expected restored repo entry in snapshot")
	}
}

func TestRepairFailsSafelyWhenBackupMissing(t *testing.T) {
	store := newTestStore(t)
	_, err := store.Mutate(func(snapshot Snapshot) (Snapshot, error) {
		snapshot.Repos["repo"] = RepoState{RepoID: "repo", Worktrees: map[string]WorktreeState{}, Services: map[string]ServiceLease{}}
		snapshot.UpdatedAt = time.Now().UTC()
		return snapshot, nil
	})
	if err != nil {
		t.Fatalf("seed state: %v", err)
	}

	if err := os.Remove(store.Paths.BackupFile); err != nil {
		t.Fatalf("remove backup: %v", err)
	}
	if err := os.WriteFile(store.Paths.StateFile, []byte("{broken"), 0o600); err != nil {
		t.Fatalf("corrupt state file: %v", err)
	}

	report, err := store.Repair(RepairOptions{Restore: true})
	if err == nil {
		t.Fatal("expected restore to fail when backup is missing")
	}
	if ErrorCode(err) != CodeStateCorrupt {
		t.Fatalf("expected %s, got %q (%v)", CodeStateCorrupt, ErrorCode(err), err)
	}
	if report.BackupValid {
		t.Fatal("expected report to mark missing backup as invalid")
	}
}

func TestRepairFailsSafelyWhenBackupInvalid(t *testing.T) {
	store := newTestStore(t)
	_, err := store.Mutate(func(snapshot Snapshot) (Snapshot, error) {
		snapshot.Repos["repo"] = RepoState{RepoID: "repo", Worktrees: map[string]WorktreeState{}, Services: map[string]ServiceLease{}}
		snapshot.UpdatedAt = time.Now().UTC()
		return snapshot, nil
	})
	if err != nil {
		t.Fatalf("seed state: %v", err)
	}

	if err := os.WriteFile(store.Paths.BackupFile, []byte("not-json"), 0o600); err != nil {
		t.Fatalf("corrupt backup file: %v", err)
	}
	if err := os.WriteFile(store.Paths.StateFile, []byte("{broken"), 0o600); err != nil {
		t.Fatalf("corrupt state file: %v", err)
	}

	report, err := store.Repair(RepairOptions{Restore: true})
	if err == nil {
		t.Fatal("expected restore to fail when backup is invalid")
	}
	if ErrorCode(err) != CodeStateCorrupt {
		t.Fatalf("expected %s, got %q (%v)", CodeStateCorrupt, ErrorCode(err), err)
	}
	if report.BackupValid {
		t.Fatal("expected report to mark invalid backup as invalid")
	}
}
