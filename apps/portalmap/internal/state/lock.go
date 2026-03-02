package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

type LockMetadata struct {
	PID       int       `json:"pid"`
	Host      string    `json:"host"`
	Command   string    `json:"command"`
	StartedAt time.Time `json:"started_at"`
}

type LockOptions struct {
	Timeout        time.Duration
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	StaleAfter     time.Duration
	Now            func() time.Time
	Sleep          func(time.Duration)
	PID            int
	Host           string
	Command        string
	StartedAt      time.Time
	Warningf       func(format string, args ...any)
}

type FileLock struct {
	path string
	meta LockMetadata
}

func (l *FileLock) Metadata() LockMetadata {
	return l.meta
}

func (l *FileLock) Release() error {
	if l == nil || l.path == "" {
		return nil
	}
	err := os.Remove(l.path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("release lock %q: %w", l.path, err)
	}
	return nil
}

func AcquireLock(lockFile string, opts LockOptions) (*FileLock, error) {
	if lockFile == "" {
		return nil, fmt.Errorf("lock file path is required")
	}
	ensureLockOptions(&opts)

	meta := LockMetadata{
		PID:       opts.PID,
		Host:      opts.Host,
		Command:   opts.Command,
		StartedAt: opts.StartedAt,
	}

	start := opts.Now()
	attempt := 0
	for {
		err := createLockFile(lockFile, meta)
		if err == nil {
			return &FileLock{path: lockFile, meta: meta}, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, fmt.Errorf("create lock file %q: %w", lockFile, err)
		}

		stolen, warn, stealErr := maybeStealStaleLock(lockFile, opts)
		if stealErr != nil {
			return nil, stealErr
		}
		if stolen {
			opts.Warningf("%s", warn)
			continue
		}

		if opts.Now().Sub(start) >= opts.Timeout {
			return nil, NewCodedError(CodeStateLockTimeout, fmt.Sprintf("timed out acquiring state lock %q after %s", lockFile, opts.Timeout), nil)
		}

		opts.Sleep(backoffForAttempt(attempt, opts.InitialBackoff, opts.MaxBackoff))
		attempt++
	}
}

func ensureLockOptions(opts *LockOptions) {
	if opts.Timeout <= 0 {
		opts.Timeout = 3 * time.Second
	}
	if opts.InitialBackoff <= 0 {
		opts.InitialBackoff = 10 * time.Millisecond
	}
	if opts.MaxBackoff <= 0 {
		opts.MaxBackoff = 250 * time.Millisecond
	}
	if opts.StaleAfter <= 0 {
		opts.StaleAfter = 30 * time.Second
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Sleep == nil {
		opts.Sleep = time.Sleep
	}
	if opts.PID <= 0 {
		opts.PID = os.Getpid()
	}
	if opts.Host == "" {
		host, err := os.Hostname()
		if err == nil {
			opts.Host = host
		}
	}
	if opts.StartedAt.IsZero() {
		opts.StartedAt = opts.Now().UTC()
	}
	if opts.Warningf == nil {
		opts.Warningf = func(string, ...any) {}
	}
}

func createLockFile(lockFile string, meta LockMetadata) error {
	if err := os.MkdirAll(filepath.Dir(lockFile), 0o755); err != nil {
		return fmt.Errorf("create lock directory: %w", err)
	}

	f, err := os.OpenFile(lockFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(f)
	if err := encoder.Encode(meta); err != nil {
		_ = f.Close()
		return fmt.Errorf("encode lock metadata: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("fsync lock file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close lock file: %w", err)
	}
	return nil
}

func maybeStealStaleLock(lockFile string, opts LockOptions) (bool, string, error) {
	meta, err := readLockMetadata(lockFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, "", nil
		}
		info, statErr := os.Stat(lockFile)
		if statErr != nil {
			if errors.Is(statErr, fs.ErrNotExist) {
				return false, "", nil
			}
			return false, "", fmt.Errorf("stat unreadable lock %q: %w", lockFile, statErr)
		}
		if opts.Now().Sub(info.ModTime()) < opts.StaleAfter {
			return false, "", nil
		}

		warn := fmt.Sprintf("stealing lock %q because metadata is unreadable and file age exceeded stale threshold: %v", lockFile, err)
		if remErr := os.Remove(lockFile); remErr != nil && !errors.Is(remErr, fs.ErrNotExist) {
			return false, "", fmt.Errorf("remove unreadable stale lock %q: %w", lockFile, remErr)
		}
		return true, warn, nil
	}

	now := opts.Now()
	age := now.Sub(meta.StartedAt)
	localHost := meta.Host == "" || meta.Host == opts.Host
	deadPID := localHost && !processExists(meta.PID)
	staleAge := meta.StartedAt.IsZero() || age >= opts.StaleAfter

	if !deadPID && !staleAge {
		return false, "", nil
	}

	reason := ""
	if deadPID {
		reason = fmt.Sprintf("pid %d is not running", meta.PID)
	} else {
		reason = fmt.Sprintf("lock age %s exceeds stale threshold %s", age.Round(time.Millisecond), opts.StaleAfter)
	}

	if err := os.Remove(lockFile); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, "", nil
		}
		return false, "", fmt.Errorf("remove stale lock %q: %w", lockFile, err)
	}

	warn := fmt.Sprintf("stealing stale state lock %q (%s)", lockFile, reason)
	return true, warn, nil
}

func readLockMetadata(lockFile string) (LockMetadata, error) {
	raw, err := os.ReadFile(lockFile)
	if err != nil {
		return LockMetadata{}, err
	}

	var meta LockMetadata
	if err := json.Unmarshal(raw, &meta); err != nil {
		return LockMetadata{}, err
	}
	return meta, nil
}

func processExists(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	if err == nil {
		return true
	}
	if errors.Is(err, syscall.EPERM) {
		return true
	}
	return false
}

func backoffForAttempt(attempt int, initial time.Duration, max time.Duration) time.Duration {
	backoff := initial
	for i := 0; i < attempt; i++ {
		backoff *= 2
		if backoff >= max {
			return max
		}
	}
	if backoff > max {
		return max
	}
	return backoff
}
