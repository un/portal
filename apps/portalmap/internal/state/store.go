package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const readRetryDelay = 15 * time.Millisecond

type Mutator func(snapshot Snapshot) (Snapshot, error)

type MutationResult struct {
	Warnings []string
}

type Store struct {
	Paths       Paths
	LockOptions LockOptions
	Now         func() time.Time
	Sleep       func(time.Duration)
}

func NewStore(paths Paths) *Store {
	return &Store{
		Paths: paths,
		Now:   time.Now,
		Sleep: time.Sleep,
	}
}

func (s *Store) ReadSnapshot() (Snapshot, error) {
	if s == nil {
		return Snapshot{}, fmt.Errorf("state store is nil")
	}
	snapshot, err := s.readSnapshotWithRetry()
	if err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

func (s *Store) Mutate(mutate Mutator) (MutationResult, error) {
	if s == nil {
		return MutationResult{}, fmt.Errorf("state store is nil")
	}
	if mutate == nil {
		return MutationResult{}, fmt.Errorf("mutator is required")
	}
	if err := EnsureDir(s.Paths); err != nil {
		return MutationResult{}, err
	}

	var warnings []string
	lockOpts := s.LockOptions
	lockOpts.Warningf = func(format string, args ...any) {
		warnings = append(warnings, fmt.Sprintf(format, args...))
	}

	lock, err := AcquireLock(s.Paths.LockFile, lockOpts)
	if err != nil {
		return MutationResult{Warnings: warnings}, err
	}
	defer func() {
		_ = lock.Release()
	}()

	current, err := s.readSnapshotNoRetry()
	if err != nil {
		return MutationResult{Warnings: warnings}, err
	}

	next, err := mutate(current)
	if err != nil {
		return MutationResult{Warnings: warnings}, err
	}
	if next.SchemaVersion == 0 {
		next.SchemaVersion = SchemaVersionV1
	}
	if next.Repos == nil {
		next.Repos = map[string]RepoState{}
	}
	if next.UpdatedAt.IsZero() {
		next.UpdatedAt = s.now().UTC()
	}

	payload, err := marshalSnapshot(next)
	if err != nil {
		return MutationResult{Warnings: warnings}, err
	}

	if err := writeFileAtomic(payload, s.Paths.TempFile, s.Paths.StateFile); err != nil {
		return MutationResult{Warnings: warnings}, err
	}

	backupTempFile := s.Paths.TempFile + ".backup"
	if err := writeFileAtomic(payload, backupTempFile, s.Paths.BackupFile); err != nil {
		warnings = append(warnings, fmt.Sprintf("failed to refresh state backup %q: %v", s.Paths.BackupFile, err))
	}

	return MutationResult{Warnings: warnings}, nil
}

func (s *Store) readSnapshotWithRetry() (Snapshot, error) {
	snapshot, err := s.readSnapshotNoRetry()
	if err == nil {
		return snapshot, nil
	}
	if ErrorCode(err) != CodeStateCorrupt && !errors.Is(err, fs.ErrNotExist) {
		return Snapshot{}, err
	}

	s.sleep(readRetryDelay)

	retry, retryErr := s.readSnapshotNoRetry()
	if retryErr == nil {
		return retry, nil
	}

	if errors.Is(retryErr, fs.ErrNotExist) {
		return NewSnapshot(s.now().UTC()), nil
	}
	if ErrorCode(retryErr) == CodeStateCorrupt {
		return Snapshot{}, retryErr
	}
	return Snapshot{}, retryErr
}

func (s *Store) readSnapshotNoRetry() (Snapshot, error) {
	raw, err := os.ReadFile(s.Paths.StateFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return NewSnapshot(s.now().UTC()), nil
		}
		return Snapshot{}, fmt.Errorf("read state file %q: %w", s.Paths.StateFile, err)
	}

	snapshot, err := ParseSnapshot(raw)
	if err != nil {
		return Snapshot{}, NewCodedError(CodeStateCorrupt, fmt.Sprintf("state file %q is invalid; run `portalmap gc --repair --dry-run`", s.Paths.StateFile), err)
	}
	return snapshot, nil
}

func marshalSnapshot(snapshot Snapshot) ([]byte, error) {
	payload, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal snapshot: %w", err)
	}
	payload = append(payload, '\n')
	return payload, nil
}

func writeFileAtomic(payload []byte, tempFile string, targetFile string) error {
	f, err := os.OpenFile(tempFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("open temp file %q: %w", tempFile, err)
	}

	if _, err := f.Write(payload); err != nil {
		_ = f.Close()
		return fmt.Errorf("write temp file %q: %w", tempFile, err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("fsync temp file %q: %w", tempFile, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close temp file %q: %w", tempFile, err)
	}

	if err := os.Rename(tempFile, targetFile); err != nil {
		return fmt.Errorf("rename %q -> %q: %w", tempFile, targetFile, err)
	}

	if err := fsyncDir(filepath.Dir(targetFile)); err != nil {
		return err
	}

	return nil
}

func fsyncDir(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open directory %q for fsync: %w", path, err)
	}
	defer func() {
		_ = dir.Close()
	}()

	if err := dir.Sync(); err != nil {
		return fmt.Errorf("fsync directory %q: %w", path, err)
	}
	return nil
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Store) sleep(d time.Duration) {
	if s.Sleep != nil {
		s.Sleep(d)
		return
	}
	time.Sleep(d)
}
