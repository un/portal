package config

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type RepoContext struct {
	RepoRoot     string
	GitCommonDir string
	Branch       string
}

type PackageContext struct {
	ServicePackagePath string
	ServicePackage     PackageJSON
	RootPackagePath    string
	RootPackage        *PackageJSON
}

func DiscoverRepo(startDir string, repoRootOverride string) (RepoContext, error) {
	lookupDir := startDir
	if repoRootOverride != "" {
		lookupDir = repoRootOverride
	}

	absLookup, err := filepath.Abs(lookupDir)
	if err != nil {
		return RepoContext{}, fmt.Errorf("resolve repository path %q: %w", lookupDir, err)
	}

	info, err := os.Stat(absLookup)
	if err != nil {
		return RepoContext{}, fmt.Errorf("inspect repository path %q: %w", absLookup, err)
	}
	if !info.IsDir() {
		return RepoContext{}, fmt.Errorf("repository path %q is not a directory", absLookup)
	}

	repoRoot, err := runGit(absLookup, "rev-parse", "--show-toplevel")
	if err != nil {
		return RepoContext{}, fmt.Errorf("%w: run from a git worktree or pass --repo-root", ErrRepoNotFound)
	}

	gitCommonDir, err := runGit(absLookup, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		gitCommonDir, err = runGit(absLookup, "rev-parse", "--git-common-dir")
		if err != nil {
			return RepoContext{}, fmt.Errorf("resolve git common dir from %q: %w", absLookup, err)
		}
		if !filepath.IsAbs(gitCommonDir) {
			gitCommonDir = filepath.Clean(filepath.Join(repoRoot, gitCommonDir))
		}
	}

	branch, err := runGit(absLookup, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		branch = ""
	}

	return RepoContext{
		RepoRoot:     repoRoot,
		GitCommonDir: gitCommonDir,
		Branch:       branch,
	}, nil
}

func DiscoverPackages(startDir string, repoRoot string) (PackageContext, error) {
	absStart, err := filepath.Abs(startDir)
	if err != nil {
		return PackageContext{}, fmt.Errorf("resolve start directory %q: %w", startDir, err)
	}
	absRepoRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return PackageContext{}, fmt.Errorf("resolve repo root %q: %w", repoRoot, err)
	}

	servicePackagePath, err := FindNearestPackageJSON(absStart, absRepoRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return PackageContext{}, fmt.Errorf("%w: add a package.json to the service directory or run portalmap from a package", ErrServicePackageNotFound)
		}
		return PackageContext{}, err
	}

	servicePackage, err := LoadPackageJSON(servicePackagePath)
	if err != nil {
		return PackageContext{}, fmt.Errorf("load service package %q: %w", servicePackagePath, err)
	}
	if strings.TrimSpace(servicePackage.Name) == "" {
		return PackageContext{}, fmt.Errorf("%w: %s", ErrServicePackageNameMissing, servicePackagePath)
	}

	ctx := PackageContext{
		ServicePackagePath: servicePackagePath,
		ServicePackage:     *servicePackage,
		RootPackagePath:    filepath.Join(absRepoRoot, "package.json"),
	}

	if _, err := os.Stat(ctx.RootPackagePath); err == nil {
		rootPackage, loadErr := LoadPackageJSON(ctx.RootPackagePath)
		if loadErr != nil {
			return PackageContext{}, fmt.Errorf("load root package %q: %w", ctx.RootPackagePath, loadErr)
		}
		ctx.RootPackage = rootPackage
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return PackageContext{}, fmt.Errorf("inspect root package %q: %w", ctx.RootPackagePath, err)
	}

	return ctx, nil
}

func FindRepoRoot(startDir string) (string, error) {
	ctx, err := DiscoverRepo(startDir, "")
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return "", ErrConfigNotFound
		}
		return "", err
	}
	return ctx.RepoRoot, nil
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

func runGit(dir string, args ...string) (string, error) {
	commandArgs := append([]string{"-C", dir}, args...)
	cmd := exec.Command("git", commandArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		trimmed := strings.TrimSpace(string(output))
		if trimmed == "" {
			return "", err
		}
		return "", fmt.Errorf("%w: %s", err, trimmed)
	}
	return strings.TrimSpace(string(output)), nil
}
