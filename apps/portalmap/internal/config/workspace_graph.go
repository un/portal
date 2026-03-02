package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type WorkspacePackage struct {
	Name            string
	Dir             string
	PackageJSONPath string
	PackageJSON     PackageJSON
}

type PackageGraph struct {
	RepoRoot     string
	Packages     map[string]WorkspacePackage
	PackageNames []string
}

func DiscoverPackageGraph(repoRoot string) (PackageGraph, error) {
	absRepoRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return PackageGraph{}, fmt.Errorf("resolve repo root %q: %w", repoRoot, err)
	}

	patterns, err := discoverWorkspacePatterns(absRepoRoot)
	if err != nil {
		return PackageGraph{}, err
	}

	dirsByPath := map[string]struct{}{}
	for _, pattern := range patterns {
		dirs, patternErr := expandWorkspacePattern(absRepoRoot, pattern)
		if patternErr != nil {
			return PackageGraph{}, patternErr
		}
		for _, dir := range dirs {
			dirsByPath[dir] = struct{}{}
		}
	}

	dirs := make([]string, 0, len(dirsByPath))
	for dir := range dirsByPath {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)

	packages := make(map[string]WorkspacePackage, len(dirs))
	for _, dir := range dirs {
		packageJSONPath := filepath.Join(dir, "package.json")
		if _, err := os.Stat(packageJSONPath); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return PackageGraph{}, fmt.Errorf("inspect workspace package %q: %w", packageJSONPath, err)
		}

		pkg, err := LoadPackageJSON(packageJSONPath)
		if err != nil {
			return PackageGraph{}, fmt.Errorf("load workspace package %q: %w", packageJSONPath, err)
		}
		if strings.TrimSpace(pkg.Name) == "" {
			return PackageGraph{}, fmt.Errorf("%w: %s", ErrWorkspacePackageNameMissing, packageJSONPath)
		}

		if existing, exists := packages[pkg.Name]; exists {
			return PackageGraph{}, fmt.Errorf("workspace package %q is defined in both %q and %q", pkg.Name, existing.PackageJSONPath, packageJSONPath)
		}

		packages[pkg.Name] = WorkspacePackage{
			Name:            pkg.Name,
			Dir:             dir,
			PackageJSONPath: packageJSONPath,
			PackageJSON:     *pkg,
		}
	}

	names := make([]string, 0, len(packages))
	for name := range packages {
		names = append(names, name)
	}
	sort.Strings(names)

	return PackageGraph{
		RepoRoot:     absRepoRoot,
		Packages:     packages,
		PackageNames: names,
	}, nil
}

func discoverWorkspacePatterns(repoRoot string) ([]string, error) {
	all := make([]string, 0, 8)

	rootPatterns, err := rootPackageWorkspacePatterns(repoRoot)
	if err != nil {
		return nil, err
	}
	all = append(all, rootPatterns...)

	pnpmPatterns, err := pnpmWorkspacePatterns(repoRoot)
	if err != nil {
		return nil, err
	}
	all = append(all, pnpmPatterns...)

	seen := map[string]struct{}{}
	patterns := make([]string, 0, len(all))
	for _, pattern := range all {
		cleaned := strings.TrimSpace(pattern)
		if cleaned == "" {
			continue
		}
		if _, exists := seen[cleaned]; exists {
			continue
		}
		seen[cleaned] = struct{}{}
		patterns = append(patterns, cleaned)
	}
	sort.Strings(patterns)
	return patterns, nil
}

func rootPackageWorkspacePatterns(repoRoot string) ([]string, error) {
	rootPackagePath := filepath.Join(repoRoot, "package.json")
	raw, err := os.ReadFile(rootPackagePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read root package %q: %w", rootPackagePath, err)
	}

	var payload struct {
		Workspaces json.RawMessage `json:"workspaces"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("parse root package %q: %w", rootPackagePath, err)
	}

	if len(payload.Workspaces) == 0 {
		return nil, nil
	}

	var list []string
	if err := json.Unmarshal(payload.Workspaces, &list); err == nil {
		return list, nil
	}

	var object struct {
		Packages []string `json:"packages"`
	}
	if err := json.Unmarshal(payload.Workspaces, &object); err == nil {
		return object.Packages, nil
	}

	return nil, fmt.Errorf("root package workspaces must be an array or object.packages array")
}

func pnpmWorkspacePatterns(repoRoot string) ([]string, error) {
	workspacePath := filepath.Join(repoRoot, "pnpm-workspace.yaml")
	raw, err := os.ReadFile(workspacePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read pnpm workspace %q: %w", workspacePath, err)
	}

	patterns := make([]string, 0, 8)
	lines := strings.Split(string(raw), "\n")
	inPackages := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if !inPackages {
			if trimmed == "packages:" {
				inPackages = true
			}
			continue
		}

		if !strings.HasPrefix(line, " ") && strings.HasSuffix(trimmed, ":") {
			break
		}

		if !strings.HasPrefix(trimmed, "-") {
			continue
		}

		value := strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
		value = strings.Trim(value, `"'`)
		if value != "" {
			patterns = append(patterns, value)
		}
	}

	return patterns, nil
}

func expandWorkspacePattern(repoRoot string, pattern string) ([]string, error) {
	normalized := filepath.Clean(filepath.FromSlash(strings.TrimSpace(pattern)))
	if normalized == "" || normalized == "." {
		return nil, nil
	}
	if filepath.IsAbs(normalized) {
		return nil, fmt.Errorf("workspace pattern %q must be relative to repo root", pattern)
	}
	if normalized == ".." || strings.HasPrefix(normalized, ".."+string(os.PathSeparator)) {
		return nil, fmt.Errorf("workspace pattern %q escapes repository root", pattern)
	}

	absPattern := filepath.Join(repoRoot, normalized)
	paths := []string{}
	if hasGlobMeta(normalized) {
		matches, err := filepath.Glob(absPattern)
		if err != nil {
			return nil, fmt.Errorf("invalid workspace pattern %q: %w", pattern, err)
		}
		paths = matches
	} else {
		paths = []string{absPattern}
	}

	seen := map[string]struct{}{}
	dirs := make([]string, 0, len(paths))
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("inspect workspace path %q: %w", path, err)
		}

		dir := path
		if !info.IsDir() {
			if filepath.Base(path) != "package.json" {
				continue
			}
			dir = filepath.Dir(path)
		}

		canonical, err := filepath.Abs(dir)
		if err != nil {
			return nil, fmt.Errorf("resolve workspace directory %q: %w", dir, err)
		}
		if _, exists := seen[canonical]; exists {
			continue
		}
		seen[canonical] = struct{}{}
		dirs = append(dirs, canonical)
	}

	sort.Strings(dirs)
	return dirs, nil
}

func hasGlobMeta(pattern string) bool {
	return strings.ContainsAny(pattern, "*?[")
}
