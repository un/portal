package config

import (
	"errors"
	"fmt"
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
	return ResolveSuffixWithRepoOverride(cwd, "", cliSuffix)
}

func ResolveSuffixWithRepoOverride(cwd string, repoRootOverride string, cliSuffix *string) (SuffixResolution, error) {
	if cliSuffix != nil {
		value, err := ParseSuffix(*cliSuffix)
		if err != nil {
			return SuffixResolution{}, err
		}
		return SuffixResolution{Suffix: value, Source: SourceCLI}, nil
	}

	repo, err := DiscoverRepo(cwd, repoRootOverride)
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return SuffixResolution{}, ErrSuffixUnresolved
		}
		return SuffixResolution{}, err
	}

	packages, err := DiscoverPackages(cwd, repo.RepoRoot)
	if err != nil {
		return SuffixResolution{}, err
	}

	resolution := SuffixResolution{
		RepoRoot:    repo.RepoRoot,
		PackageName: packages.ServicePackage.Name,
	}

	rootConfig, err := LoadRootConfig(repo.RepoRoot)
	if err != nil {
		if errors.Is(err, ErrConfigNotFound) {
			if packages.ServicePackage.Portalmap.Suffix == nil {
				return SuffixResolution{}, ErrSuffixUnresolved
			}
			return SuffixResolution{
				Suffix:      *packages.ServicePackage.Portalmap.Suffix,
				Source:      SourceApp,
				RepoRoot:    repo.RepoRoot,
				PackageName: packages.ServicePackage.Name,
			}, nil
		}
		return SuffixResolution{}, err
	}

	var rootSuffix *int
	if service, ok := rootConfig.Services[resolution.PackageName]; ok && service.Suffix != nil {
		rootSuffix = service.Suffix
	}

	if packages.ServicePackage.Portalmap.Suffix != nil {
		if rootSuffix != nil && *rootSuffix != *packages.ServicePackage.Portalmap.Suffix {
			return SuffixResolution{}, fmt.Errorf("%w: %s has portalmap.suffix=%02d but root config has %02d", ErrSuffixCollision, resolution.PackageName, *packages.ServicePackage.Portalmap.Suffix, *rootSuffix)
		}
		return SuffixResolution{
			Suffix:      *packages.ServicePackage.Portalmap.Suffix,
			Source:      SourceApp,
			RepoRoot:    repo.RepoRoot,
			PackageName: resolution.PackageName,
		}, nil
	}

	if rootSuffix != nil {
		return SuffixResolution{
			Suffix:      *rootSuffix,
			Source:      SourceRoot,
			RepoRoot:    repo.RepoRoot,
			PackageName: resolution.PackageName,
		}, nil
	}

	return SuffixResolution{}, ErrSuffixUnresolved
}
