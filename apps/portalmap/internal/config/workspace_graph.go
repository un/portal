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

type WorkspacePatternRecord struct {
	Pattern       string `json:"pattern"`
	Source        string `json:"source"`
	Support       string `json:"support"`
	ExpandedCount int    `json:"expanded_count"`
}

type WorkspacePatternIssue struct {
	Pattern     string `json:"pattern"`
	Source      string `json:"source"`
	Severity    string `json:"severity"`
	Message     string `json:"message"`
	Remediation string `json:"remediation"`
}

type WorkspacePatternDiagnostics struct {
	Patterns []WorkspacePatternRecord `json:"patterns"`
	Issues   []WorkspacePatternIssue  `json:"issues,omitempty"`
}

type workspacePatternSource struct {
	Pattern string
	Source  string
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
	sources, err := discoverWorkspacePatternSources(repoRoot)
	if err != nil {
		return nil, err
	}

	seen := map[string]struct{}{}
	patterns := make([]string, 0, len(sources))
	for _, source := range sources {
		pattern := source.Pattern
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

func DiagnoseWorkspacePatterns(repoRoot string) (WorkspacePatternDiagnostics, error) {
	absRepoRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return WorkspacePatternDiagnostics{}, fmt.Errorf("resolve repo root %q: %w", repoRoot, err)
	}

	sources, err := discoverWorkspacePatternSources(absRepoRoot)
	if err != nil {
		return WorkspacePatternDiagnostics{}, err
	}

	report := WorkspacePatternDiagnostics{
		Patterns: make([]WorkspacePatternRecord, 0, len(sources)),
		Issues:   make([]WorkspacePatternIssue, 0, len(sources)),
	}

	for _, source := range sources {
		support, issue := classifyWorkspacePattern(source.Pattern, source.Source)
		record := WorkspacePatternRecord{
			Pattern: source.Pattern,
			Source:  source.Source,
			Support: support,
		}

		if issue != nil {
			report.Issues = append(report.Issues, *issue)
		}

		if support == "unsupported" {
			report.Patterns = append(report.Patterns, record)
			continue
		}

		dirs, expandErr := expandWorkspacePattern(absRepoRoot, source.Pattern)
		if expandErr != nil {
			report.Issues = append(report.Issues, WorkspacePatternIssue{
				Pattern:     source.Pattern,
				Source:      source.Source,
				Severity:    "error",
				Message:     expandErr.Error(),
				Remediation: "use repository-relative include patterns such as apps/* or packages/*",
			})
		} else {
			record.ExpandedCount = len(dirs)
		}

		report.Patterns = append(report.Patterns, record)
	}

	return report, nil
}

func classifyWorkspacePattern(pattern string, source string) (string, *WorkspacePatternIssue) {
	trimmed := strings.TrimSpace(pattern)
	if trimmed == "" {
		return "unsupported", &WorkspacePatternIssue{
			Pattern:     pattern,
			Source:      source,
			Severity:    "warning",
			Message:     "empty workspace pattern is ignored",
			Remediation: "remove empty entries from workspace definitions",
		}
	}

	if strings.HasPrefix(trimmed, "!") {
		return "unsupported", &WorkspacePatternIssue{
			Pattern:     pattern,
			Source:      source,
			Severity:    "warning",
			Message:     "workspace exclusion patterns are not supported",
			Remediation: "replace negated entries with explicit include-only patterns",
		}
	}

	if strings.ContainsAny(trimmed, "{}") {
		return "unsupported", &WorkspacePatternIssue{
			Pattern:     pattern,
			Source:      source,
			Severity:    "warning",
			Message:     "workspace brace expansion patterns are not supported",
			Remediation: "expand brace patterns into explicit entries (for example apps/web and apps/api)",
		}
	}

	if strings.Contains(trimmed, "**") {
		return "partial", &WorkspacePatternIssue{
			Pattern:     pattern,
			Source:      source,
			Severity:    "info",
			Message:     "recursive ** pattern support is partial and may miss deep paths",
			Remediation: "prefer one-level globs such as apps/* or multiple explicit depth patterns",
		}
	}

	return "supported", nil
}

func discoverWorkspacePatternSources(repoRoot string) ([]workspacePatternSource, error) {
	all := make([]workspacePatternSource, 0, 8)

	rootPatterns, err := rootPackageWorkspacePatternSources(repoRoot)
	if err != nil {
		return nil, err
	}
	all = append(all, rootPatterns...)

	pnpmPatterns, err := pnpmWorkspacePatternSources(repoRoot)
	if err != nil {
		return nil, err
	}
	all = append(all, pnpmPatterns...)

	seen := map[string]struct{}{}
	result := make([]workspacePatternSource, 0, len(all))
	for _, source := range all {
		key := source.Source + "\x00" + strings.TrimSpace(source.Pattern)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, source)
	}

	sort.Slice(result, func(i int, j int) bool {
		if result[i].Source != result[j].Source {
			return result[i].Source < result[j].Source
		}
		return result[i].Pattern < result[j].Pattern
	})
	return result, nil
}

func rootPackageWorkspacePatterns(repoRoot string) ([]string, error) {
	sources, err := rootPackageWorkspacePatternSources(repoRoot)
	if err != nil {
		return nil, err
	}
	result := make([]string, 0, len(sources))
	for _, source := range sources {
		result = append(result, source.Pattern)
	}
	return result, nil
}

func rootPackageWorkspacePatternSources(repoRoot string) ([]workspacePatternSource, error) {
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
		result := make([]workspacePatternSource, 0, len(list))
		for _, pattern := range list {
			result = append(result, workspacePatternSource{Pattern: pattern, Source: "package.json#workspaces"})
		}
		return result, nil
	}

	var object struct {
		Packages []string `json:"packages"`
	}
	if err := json.Unmarshal(payload.Workspaces, &object); err == nil {
		result := make([]workspacePatternSource, 0, len(object.Packages))
		for _, pattern := range object.Packages {
			result = append(result, workspacePatternSource{Pattern: pattern, Source: "package.json#workspaces.packages"})
		}
		return result, nil
	}

	return nil, fmt.Errorf("root package workspaces must be an array or object.packages array")
}

func pnpmWorkspacePatterns(repoRoot string) ([]string, error) {
	sources, err := pnpmWorkspacePatternSources(repoRoot)
	if err != nil {
		return nil, err
	}
	result := make([]string, 0, len(sources))
	for _, source := range sources {
		result = append(result, source.Pattern)
	}
	return result, nil
}

func pnpmWorkspacePatternSources(repoRoot string) ([]workspacePatternSource, error) {
	workspacePath := filepath.Join(repoRoot, "pnpm-workspace.yaml")
	raw, err := os.ReadFile(workspacePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read pnpm workspace %q: %w", workspacePath, err)
	}

	patterns := make([]workspacePatternSource, 0, 8)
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
			patterns = append(patterns, workspacePatternSource{Pattern: value, Source: "pnpm-workspace.yaml#packages"})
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
