package config

type RootConfig struct {
	SchemaVersion int                      `json:"schema_version"`
	Services      map[string]ServiceConfig `json:"services"`
}

type ServiceConfig struct {
	Suffix *int `json:"suffix"`
}

type PackageJSON struct {
	Name      string           `json:"name"`
	Portalmap PackagePortalmap `json:"portalmap"`
}

type PackagePortalmap struct {
	Suffix *int `json:"suffix"`
}
