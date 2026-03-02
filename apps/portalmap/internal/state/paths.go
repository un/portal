package state

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	defaultStateFileName  = "portalmap.state.json"
	defaultLockFileName   = "portalmap.state.lock"
	defaultTempFileName   = "portalmap.state.tmp"
	defaultBackupFileName = "portalmap.state.backup.json"
)

type Paths struct {
	Dir        string
	StateFile  string
	LockFile   string
	TempFile   string
	BackupFile string
}

func ResolvePaths(stateFileOverride string) (Paths, error) {
	stateFile, err := resolveStateFile(stateFileOverride)
	if err != nil {
		return Paths{}, err
	}

	dir := filepath.Dir(stateFile)
	return Paths{
		Dir:        dir,
		StateFile:  stateFile,
		LockFile:   filepath.Join(dir, defaultLockFileName),
		TempFile:   filepath.Join(dir, defaultTempFileName),
		BackupFile: filepath.Join(dir, defaultBackupFileName),
	}, nil
}

func EnsureDir(paths Paths) error {
	if paths.Dir == "" {
		return fmt.Errorf("state directory is empty")
	}
	if err := os.MkdirAll(paths.Dir, 0o755); err != nil {
		return fmt.Errorf("create state directory %q: %w", paths.Dir, err)
	}
	return nil
}

func resolveStateFile(stateFileOverride string) (string, error) {
	if stateFileOverride != "" {
		abs, err := filepath.Abs(stateFileOverride)
		if err != nil {
			return "", fmt.Errorf("resolve override state file %q: %w", stateFileOverride, err)
		}
		return abs, nil
	}

	stateHome := os.Getenv("XDG_STATE_HOME")
	if stateHome == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve user home: %w", err)
		}
		stateHome = filepath.Join(homeDir, ".local", "state")
	}

	return filepath.Join(stateHome, "portalmap", defaultStateFileName), nil
}
