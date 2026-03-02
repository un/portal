package config

import (
	"errors"
	"os"
	"path/filepath"
)

func FindRepoRoot(startDir string) (string, error) {
	current := startDir
	for {
		gitPath := filepath.Join(current, ".git")
		if _, err := os.Stat(gitPath); err == nil {
			return current, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}

		parent := filepath.Dir(current)
		if parent == current {
			return "", ErrConfigNotFound
		}
		current = parent
	}
}

func FindNearestPackageJSON(startDir string, stopDir string) (string, error) {
	current := startDir
	stopClean := filepath.Clean(stopDir)

	for {
		candidate := filepath.Join(current, "package.json")
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}

		if filepath.Clean(current) == stopClean {
			return "", os.ErrNotExist
		}

		parent := filepath.Dir(current)
		if parent == current {
			return "", os.ErrNotExist
		}
		current = parent
	}
}
