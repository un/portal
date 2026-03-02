package identity

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
)

func CanonicalPath(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	realPath, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		return "", err
	}

	return filepath.Clean(realPath), nil
}

func DeriveRepoID(gitCommonDir string) (string, error) {
	canonical, err := CanonicalPath(gitCommonDir)
	if err != nil {
		return "", err
	}

	return "repo_" + shortSHA1(canonical), nil
}

func DeriveWorktreeID(worktreePath string) (string, error) {
	canonical, err := CanonicalPath(worktreePath)
	if err != nil {
		return "", err
	}

	return "wt_" + shortSHA1(canonical), nil
}

func ServiceKey(worktreeID string, packageName string) string {
	trimmedWorktree := strings.TrimSpace(worktreeID)
	trimmedPackage := strings.TrimSpace(packageName)
	return fmt.Sprintf("%s|%s", trimmedWorktree, trimmedPackage)
}

func shortSHA1(input string) string {
	sum := sha1.Sum([]byte(input))
	return hex.EncodeToString(sum[:])[:12]
}
