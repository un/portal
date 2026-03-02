package envmap

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
)

type ServiceRecord struct {
	Suffix int    `json:"suffix"`
	Port   int    `json:"port"`
	URL    string `json:"url"`
}

type BuildOptions struct {
	Prefix             int
	CurrentPackageName string
	RepoID             string
	WorktreeID         string
	InjectURLs         bool
	InjectServicesJSON bool
}

type Payload struct {
	Overrides  map[string]string
	Services   map[string]ServiceRecord
	Normalized map[string]string
}

func BuildPayload(serviceSuffixes map[string]int, options BuildOptions) (Payload, error) {
	if options.Prefix < 1 || options.Prefix > 99 {
		return Payload{}, fmt.Errorf("prefix %d is outside valid range", options.Prefix)
	}
	if options.CurrentPackageName == "" {
		return Payload{}, fmt.Errorf("current package name is required")
	}
	if len(serviceSuffixes) == 0 {
		return Payload{}, fmt.Errorf("at least one service suffix mapping is required")
	}

	packageNames := make([]string, 0, len(serviceSuffixes))
	for packageName := range serviceSuffixes {
		packageNames = append(packageNames, packageName)
	}
	sort.Strings(packageNames)

	normalized, err := BuildNormalizedMap(packageNames)
	if err != nil {
		return Payload{}, err
	}

	currentSuffix, ok := serviceSuffixes[options.CurrentPackageName]
	if !ok {
		return Payload{}, fmt.Errorf("current package %q is missing from service map", options.CurrentPackageName)
	}
	if err := validateSuffix(currentSuffix); err != nil {
		return Payload{}, fmt.Errorf("current package %q: %w", options.CurrentPackageName, err)
	}
	currentPort := options.Prefix*100 + currentSuffix

	overrides := make(map[string]string, len(serviceSuffixes)*2+8)
	services := make(map[string]ServiceRecord, len(serviceSuffixes))
	for _, packageName := range packageNames {
		suffix := serviceSuffixes[packageName]
		if err := validateSuffix(suffix); err != nil {
			return Payload{}, fmt.Errorf("service %q: %w", packageName, err)
		}

		port := options.Prefix*100 + suffix
		url := localhostURL(port)
		token := normalized[packageName]

		overrides["PORT_"+token] = strconv.Itoa(port)
		if options.InjectURLs {
			overrides["URL_"+token] = url
		}

		services[packageName] = ServiceRecord{
			Suffix: suffix,
			Port:   port,
			URL:    url,
		}
	}

	overrides["PORT"] = strconv.Itoa(currentPort)
	overrides["PORTALMAP_PREFIX"] = strconv.Itoa(options.Prefix)
	overrides["PORTALMAP_SUFFIX"] = fmt.Sprintf("%02d", currentSuffix)
	overrides["PORTALMAP_REPO_ID"] = options.RepoID
	overrides["PORTALMAP_WORKTREE_ID"] = options.WorktreeID

	if options.InjectServicesJSON {
		encoded, err := json.Marshal(services)
		if err != nil {
			return Payload{}, fmt.Errorf("marshal services payload: %w", err)
		}
		overrides["PORTALMAP_SERVICES_JSON"] = string(encoded)
	}

	return Payload{
		Overrides:  overrides,
		Services:   services,
		Normalized: normalized,
	}, nil
}

func validateSuffix(suffix int) error {
	if suffix < 0 || suffix > 99 {
		return fmt.Errorf("suffix %d out of range 0..99", suffix)
	}
	return nil
}

func localhostURL(port int) string {
	return "http://127.0.0.1:" + strconv.Itoa(port)
}
