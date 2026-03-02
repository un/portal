package state

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

type RepairOptions struct {
	Restore bool
	DryRun  bool
}

type RepairReport struct {
	SchemaVersion int      `json:"schema_version"`
	StateFile     string   `json:"state_file"`
	BackupFile    string   `json:"backup_file"`
	StateValid    bool     `json:"state_valid"`
	BackupValid   bool     `json:"backup_valid"`
	Restored      bool     `json:"restored"`
	DryRun        bool     `json:"dry_run"`
	Warnings      []string `json:"warnings,omitempty"`
	Message       string   `json:"message"`
}

func (s *Store) Repair(opts RepairOptions) (RepairReport, error) {
	if s == nil {
		return RepairReport{}, fmt.Errorf("state store is nil")
	}
	report := RepairReport{
		SchemaVersion: SchemaVersionV1,
		StateFile:     s.Paths.StateFile,
		BackupFile:    s.Paths.BackupFile,
		DryRun:        opts.DryRun,
	}

	stateSnapshot, stateErr := s.readSnapshotNoRetry()
	if stateErr == nil {
		report.StateValid = true
		report.BackupValid = true
		report.Message = "state file is valid; no repair needed"
		if opts.Restore {
			report.Warnings = append(report.Warnings, "restore was skipped because current state is already valid")
		}
		_ = stateSnapshot
		return report, nil
	}

	if ErrorCode(stateErr) != CodeStateCorrupt {
		return report, stateErr
	}
	report.StateValid = false

	backupRaw, backupReadErr := os.ReadFile(s.Paths.BackupFile)
	if backupReadErr != nil {
		report.BackupValid = false
		if errors.Is(backupReadErr, fs.ErrNotExist) {
			report.Message = "state file is corrupt and no backup exists"
			if opts.Restore {
				return report, NewCodedError(CodeStateCorrupt, "cannot repair state: backup file is missing", backupReadErr)
			}
			return report, nil
		}
		return report, fmt.Errorf("read backup file %q: %w", s.Paths.BackupFile, backupReadErr)
	}

	backupSnapshot, backupParseErr := ParseSnapshot(backupRaw)
	if backupParseErr != nil {
		report.BackupValid = false
		report.Message = "state file is corrupt and backup is also invalid"
		if opts.Restore {
			return report, NewCodedError(CodeStateCorrupt, "cannot repair state: backup file is invalid", backupParseErr)
		}
		return report, nil
	}
	report.BackupValid = true
	_ = backupSnapshot

	if !opts.Restore {
		report.Message = "state file is corrupt; rerun with `portalmap gc --repair --dry-run` to preview restore"
		return report, nil
	}

	if opts.DryRun {
		report.Message = "dry run: backup is valid and would be restored"
		return report, nil
	}

	if err := EnsureDir(s.Paths); err != nil {
		return report, err
	}
	lock, err := AcquireLock(s.Paths.LockFile, s.LockOptions)
	if err != nil {
		return report, err
	}
	defer func() {
		_ = lock.Release()
	}()

	now := s.now().UTC()
	backupSnapshot.UpdatedAt = now
	payload, err := marshalSnapshot(backupSnapshot)
	if err != nil {
		return report, err
	}
	if err := writeFileAtomic(payload, s.Paths.TempFile, s.Paths.StateFile); err != nil {
		return report, err
	}

	report.Restored = true
	report.Message = fmt.Sprintf("restored state from backup at %s", now.Format(time.RFC3339Nano))
	return report, nil
}
