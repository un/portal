package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type SuffixResolution struct {
	Suffix      int
	Source      string
	RepoRoot    string
	PackageName string
}

const (
	SourceCLI  = "cli"
	SourceApp  = "app"
	SourceRoot = "root"
)

func ResolveSuffix(cwd string, cliSuffix *string) (SuffixResolution, error) {
	if cliSuffix != nil {
		value, err := ParseSuffix(*cliSuffix)
		if err != nil {
			return SuffixResolution{}, err
		}
		return SuffixResolution{Suffix: value, Source: SourceCLI}, nil
	}

	absCWD, err := filepath.Abs(cwd)
	if err != nil {
		return SuffixResolution{}, fmt.Errorf("abs cwd: %w", err)
	}

	repoRoot, err := FindRepoRoot(absCWD)
	if err != nil {
		return SuffixResolution{}, ErrSuffixUnresolved
	}

	resolution := SuffixResolution{RepoRoot: repoRoot}

	packageJSONPath, err := FindNearestPackageJSON(absCWD, repoRoot)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return SuffixResolution{}, fmt.Errorf("find package json: %w", err)
	}

	if err == nil {
		pkg, loadErr := LoadPackageJSON(packageJSONPath)
		if loadErr != nil {
			return SuffixResolution{}, loadErr
		}
		resolution.PackageName = pkg.Name

		if pkg.Portalmap.Suffix != nil {
			return SuffixResolution{
				Suffix:      *pkg.Portalmap.Suffix,
				Source:      SourceApp,
				RepoRoot:    repoRoot,
				PackageName: pkg.Name,
			}, nil
		}
	}

	rootConfig, err := LoadRootConfig(repoRoot)
	if err != nil {
		if errors.Is(err, ErrConfigNotFound) {
			return SuffixResolution{}, ErrSuffixUnresolved
		}
		return SuffixResolution{}, err
	}

	if service, ok := rootConfig.Services[resolution.PackageName]; ok && service.Suffix != nil {
		return SuffixResolution{
			Suffix:      *service.Suffix,
			Source:      SourceRoot,
			RepoRoot:    repoRoot,
			PackageName: resolution.PackageName,
		}, nil
	}

	return SuffixResolution{}, ErrSuffixUnresolved
}
