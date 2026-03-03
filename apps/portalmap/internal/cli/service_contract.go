package cli

import (
	"errors"
	"sort"

	"github.com/un/portal/apps/portalmap/internal/config"
	"github.com/un/portal/apps/portalmap/internal/envmap"
)

type serviceContractDiagnostics struct {
	RepoRoot            string                             `json:"repo_root,omitempty"`
	CurrentPackageName  string                             `json:"current_package_name,omitempty"`
	Services            []serviceContractEntry             `json:"services"`
	MissingSuffixes     []string                           `json:"missing_suffixes,omitempty"`
	SuffixCollisions    []suffixCollisionDiagnostic        `json:"suffix_collisions,omitempty"`
	SourceConflicts     []sourceConflictDiagnostic         `json:"source_conflicts,omitempty"`
	EnvCollisions       []envCollisionDiagnostic           `json:"env_collisions,omitempty"`
	EnvOptions          serviceContractEnvOptions          `json:"env_options"`
	WorkspacePatterns   config.WorkspacePatternDiagnostics `json:"workspace_patterns"`
	DiscoveryErrors     []string                           `json:"discovery_errors,omitempty"`
	ResolvedServiceMap  map[string]int                     `json:"resolved_service_map,omitempty"`
	DiagnosticsComplete bool                               `json:"diagnostics_complete"`
	Valid               bool                               `json:"valid"`
}

type serviceContractEntry struct {
	PackageName string `json:"package_name"`
	AppSuffix   *int   `json:"app_suffix,omitempty"`
	RootSuffix  *int   `json:"root_suffix,omitempty"`
	Suffix      *int   `json:"suffix,omitempty"`
	Source      string `json:"source"`
	EnvToken    string `json:"env_token,omitempty"`
	Status      string `json:"status"`
}

type suffixCollisionDiagnostic struct {
	Suffix   int      `json:"suffix"`
	Packages []string `json:"packages"`
}

type sourceConflictDiagnostic struct {
	PackageName string `json:"package_name"`
	AppSuffix   int    `json:"app_suffix"`
	RootSuffix  int    `json:"root_suffix"`
}

type envCollisionDiagnostic struct {
	Token    string   `json:"token"`
	Packages []string `json:"packages"`
}

type serviceContractEnvOptions struct {
	InjectURLs         bool `json:"inject_urls"`
	InjectServicesJSON bool `json:"inject_services_json"`
}

func collectServiceContractDiagnostics(cwd string) serviceContractDiagnostics {
	diag := serviceContractDiagnostics{
		Services:           []serviceContractEntry{},
		EnvOptions:         serviceContractEnvOptions{InjectURLs: true, InjectServicesJSON: true},
		WorkspacePatterns:  config.WorkspacePatternDiagnostics{Patterns: []config.WorkspacePatternRecord{}},
		ResolvedServiceMap: map[string]int{},
	}

	repoCtx, err := config.DiscoverRepo(cwd, "")
	if err != nil {
		diag.DiscoveryErrors = append(diag.DiscoveryErrors, err.Error())
		diag.DiagnosticsComplete = false
		diag.Valid = false
		return diag
	}
	diag.RepoRoot = repoCtx.RepoRoot

	workspaceDiag, workspaceErr := config.DiagnoseWorkspacePatterns(repoCtx.RepoRoot)
	if workspaceErr != nil {
		diag.DiscoveryErrors = append(diag.DiscoveryErrors, workspaceErr.Error())
	} else {
		diag.WorkspacePatterns = workspaceDiag
	}

	packageCtx, packageErr := config.DiscoverPackages(cwd, repoCtx.RepoRoot)
	if packageErr == nil {
		diag.CurrentPackageName = packageCtx.ServicePackage.Name
	} else {
		diag.DiscoveryErrors = append(diag.DiscoveryErrors, packageErr.Error())
	}

	var rootCfg *config.RootConfig
	rootCfg, err = config.LoadRootConfig(repoCtx.RepoRoot)
	if err != nil {
		if !errors.Is(err, config.ErrConfigNotFound) {
			diag.DiscoveryErrors = append(diag.DiscoveryErrors, err.Error())
		}
	} else {
		diag.EnvOptions.InjectURLs = rootCfg.ShouldInjectURLs()
		diag.EnvOptions.InjectServicesJSON = rootCfg.ShouldInjectServicesJSON()
	}

	graph, graphErr := config.DiscoverPackageGraph(repoCtx.RepoRoot)
	if graphErr != nil {
		diag.DiscoveryErrors = append(diag.DiscoveryErrors, graphErr.Error())
	}

	type suffixCandidate struct {
		name       string
		appSuffix  *int
		rootSuffix *int
	}

	candidates := map[string]suffixCandidate{}
	upsert := func(name string, mutator func(current suffixCandidate) suffixCandidate) {
		item := candidates[name]
		item.name = name
		item = mutator(item)
		candidates[name] = item
	}

	if graphErr == nil {
		for _, packageName := range graph.PackageNames {
			pkg := graph.Packages[packageName]
			upsert(packageName, func(current suffixCandidate) suffixCandidate {
				current.appSuffix = pkg.PackageJSON.Portalmap.Suffix
				return current
			})
		}
	}

	if packageErr == nil {
		upsert(packageCtx.ServicePackage.Name, func(current suffixCandidate) suffixCandidate {
			current.appSuffix = packageCtx.ServicePackage.Portalmap.Suffix
			return current
		})
	}

	if rootCfg != nil {
		for packageName, service := range rootCfg.Services {
			upsert(packageName, func(current suffixCandidate) suffixCandidate {
				current.rootSuffix = service.Suffix
				return current
			})
		}
	}

	packageNames := make([]string, 0, len(candidates))
	for packageName := range candidates {
		packageNames = append(packageNames, packageName)
	}
	sort.Strings(packageNames)

	resolvedBySuffix := map[int][]string{}
	envByToken := map[string][]string{}

	for _, packageName := range packageNames {
		item := candidates[packageName]
		entry := serviceContractEntry{
			PackageName: packageName,
			AppSuffix:   item.appSuffix,
			RootSuffix:  item.rootSuffix,
			Source:      "unresolved",
			Status:      "missing_suffix",
		}

		token, tokenErr := envmap.NormalizePackageName(packageName)
		if tokenErr != nil {
			diag.DiscoveryErrors = append(diag.DiscoveryErrors, tokenErr.Error())
		} else {
			entry.EnvToken = token
			envByToken[token] = append(envByToken[token], packageName)
		}

		switch {
		case item.appSuffix != nil && item.rootSuffix != nil && *item.appSuffix != *item.rootSuffix:
			entry.Status = "source_conflict"
			entry.Source = "conflict"
			diag.SourceConflicts = append(diag.SourceConflicts, sourceConflictDiagnostic{
				PackageName: packageName,
				AppSuffix:   *item.appSuffix,
				RootSuffix:  *item.rootSuffix,
			})
		case item.appSuffix != nil:
			suffix := *item.appSuffix
			entry.Suffix = &suffix
			entry.Source = config.SourceApp
			entry.Status = "resolved"
			diag.ResolvedServiceMap[packageName] = suffix
			resolvedBySuffix[suffix] = append(resolvedBySuffix[suffix], packageName)
		case item.rootSuffix != nil:
			suffix := *item.rootSuffix
			entry.Suffix = &suffix
			entry.Source = config.SourceRoot
			entry.Status = "resolved"
			diag.ResolvedServiceMap[packageName] = suffix
			resolvedBySuffix[suffix] = append(resolvedBySuffix[suffix], packageName)
		default:
			diag.MissingSuffixes = append(diag.MissingSuffixes, packageName)
		}

		diag.Services = append(diag.Services, entry)
	}

	for suffix, packages := range resolvedBySuffix {
		if len(packages) < 2 {
			continue
		}
		sort.Strings(packages)
		diag.SuffixCollisions = append(diag.SuffixCollisions, suffixCollisionDiagnostic{Suffix: suffix, Packages: packages})
	}
	sort.Slice(diag.SuffixCollisions, func(i int, j int) bool {
		return diag.SuffixCollisions[i].Suffix < diag.SuffixCollisions[j].Suffix
	})

	for token, packages := range envByToken {
		if len(packages) < 2 {
			continue
		}
		sort.Strings(packages)
		diag.EnvCollisions = append(diag.EnvCollisions, envCollisionDiagnostic{Token: token, Packages: packages})
	}
	sort.Slice(diag.EnvCollisions, func(i int, j int) bool {
		return diag.EnvCollisions[i].Token < diag.EnvCollisions[j].Token
	})

	diag.DiagnosticsComplete = len(diag.DiscoveryErrors) == 0
	diag.Valid = diag.DiagnosticsComplete && len(diag.MissingSuffixes) == 0 && len(diag.SuffixCollisions) == 0 && len(diag.SourceConflicts) == 0 && len(diag.EnvCollisions) == 0

	return diag
}
