package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const RootConfigFileName = "portalmap.config.json"

func LoadRootConfig(repoRoot string) (*RootConfig, error) {
	configPath := filepath.Join(repoRoot, RootConfigFileName)
	raw, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("read root config: %w", err)
	}

	var cfg RootConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("parse root config: %w", err)
	}

	if cfg.SchemaVersion == 0 {
		cfg.SchemaVersion = 1
	}
	if cfg.Services == nil {
		cfg.Services = map[string]ServiceConfig{}
	}

	for packageName, service := range cfg.Services {
		if service.Suffix == nil {
			continue
		}
		if err := ValidateSuffix(*service.Suffix); err != nil {
			return nil, fmt.Errorf("service %q: %w", packageName, err)
		}
	}

	return &cfg, nil
}

func LoadPackageJSON(packageJSONPath string) (*PackageJSON, error) {
	raw, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return nil, fmt.Errorf("read package.json: %w", err)
	}

	var pkg PackageJSON
	if err := json.Unmarshal(raw, &pkg); err != nil {
		return nil, fmt.Errorf("parse package.json: %w", err)
	}

	if pkg.Portalmap.Suffix != nil {
		if err := ValidateSuffix(*pkg.Portalmap.Suffix); err != nil {
			return nil, fmt.Errorf("portalmap.suffix: %w", err)
		}
	}

	return &pkg, nil
}
