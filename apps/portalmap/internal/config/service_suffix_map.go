package config

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

type ServiceSuffix struct {
	PackageName string
	Suffix      int
	Source      string
}

type ServiceSuffixMap struct {
	Services           map[string]ServiceSuffix
	OrderedPackages    []string
	InjectURLs         bool
	InjectServicesJSON bool
}

func BuildServiceSuffixMap(repoRoot string, packageCtx PackageContext, current SuffixResolution) (ServiceSuffixMap, error) {
	if strings.TrimSpace(current.PackageName) == "" {
		return ServiceSuffixMap{}, fmt.Errorf("current package name is required")
	}

	graph, err := DiscoverPackageGraph(repoRoot)
	if err != nil {
		return ServiceSuffixMap{}, err
	}

	rootConfig, err := LoadRootConfig(repoRoot)
	if err != nil && !errors.Is(err, ErrConfigNotFound) {
		return ServiceSuffixMap{}, err
	}

	type candidate struct {
		name       string
		appSuffix  *int
		rootSuffix *int
		include    bool
	}

	candidates := map[string]candidate{}
	upsert := func(name string, mutate func(current candidate) candidate) {
		c := candidates[name]
		c.name = name
		c = mutate(c)
		candidates[name] = c
	}

	upsert(current.PackageName, func(c candidate) candidate {
		c.include = true
		c.appSuffix = packageCtx.ServicePackage.Portalmap.Suffix
		return c
	})

	for _, packageName := range graph.PackageNames {
		pkg := graph.Packages[packageName]
		if pkg.PackageJSON.Portalmap.Suffix == nil {
			continue
		}
		upsert(packageName, func(c candidate) candidate {
			c.include = true
			c.appSuffix = pkg.PackageJSON.Portalmap.Suffix
			return c
		})
	}

	if rootConfig != nil {
		for packageName, service := range rootConfig.Services {
			upsert(packageName, func(c candidate) candidate {
				c.include = true
				c.rootSuffix = service.Suffix
				return c
			})
		}
	}

	resolved := make(map[string]ServiceSuffix, len(candidates))
	missing := make([]string, 0)
	for packageName, item := range candidates {
		if !item.include {
			continue
		}

		if packageName == current.PackageName {
			resolved[packageName] = ServiceSuffix{
				PackageName: packageName,
				Suffix:      current.Suffix,
				Source:      current.Source,
			}
			continue
		}

		if item.appSuffix != nil && item.rootSuffix != nil && *item.appSuffix != *item.rootSuffix {
			return ServiceSuffixMap{}, fmt.Errorf("%w: %s has portalmap.suffix=%02d but root config has %02d", ErrSuffixCollision, packageName, *item.appSuffix, *item.rootSuffix)
		}

		switch {
		case item.appSuffix != nil:
			resolved[packageName] = ServiceSuffix{PackageName: packageName, Suffix: *item.appSuffix, Source: SourceApp}
		case item.rootSuffix != nil:
			resolved[packageName] = ServiceSuffix{PackageName: packageName, Suffix: *item.rootSuffix, Source: SourceRoot}
		default:
			missing = append(missing, packageName)
		}
	}

	if len(missing) > 0 {
		sort.Strings(missing)
		return ServiceSuffixMap{}, fmt.Errorf("%w: missing suffix for services %s; set portalmap.suffix in package.json or services.<name>.suffix in portalmap.config.json", ErrSuffixUnresolved, strings.Join(missing, ", "))
	}

	bySuffix := map[int]string{}
	names := make([]string, 0, len(resolved))
	for packageName := range resolved {
		names = append(names, packageName)
	}
	sort.Strings(names)
	for _, packageName := range names {
		entry := resolved[packageName]
		if err := ValidateSuffix(entry.Suffix); err != nil {
			return ServiceSuffixMap{}, fmt.Errorf("%w: %s has invalid suffix: %v", ErrSuffixCollision, packageName, err)
		}
		if existing, exists := bySuffix[entry.Suffix]; exists {
			return ServiceSuffixMap{}, fmt.Errorf("%w: services %s and %s share suffix %02d", ErrSuffixCollision, existing, packageName, entry.Suffix)
		}
		bySuffix[entry.Suffix] = packageName
	}

	injectURLs := true
	injectServicesJSON := true
	if rootConfig != nil {
		injectURLs = rootConfig.ShouldInjectURLs()
		injectServicesJSON = rootConfig.ShouldInjectServicesJSON()
	}

	return ServiceSuffixMap{
		Services:           resolved,
		OrderedPackages:    names,
		InjectURLs:         injectURLs,
		InjectServicesJSON: injectServicesJSON,
	}, nil
}
