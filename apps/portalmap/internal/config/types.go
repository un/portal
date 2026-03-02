package config

type RootConfig struct {
	SchemaVersion int                      `json:"schema_version"`
	Services      map[string]ServiceConfig `json:"services"`
	Navigator     NavigatorConfig          `json:"navigator"`
	Env           EnvConfig                `json:"env"`
}

type ServiceConfig struct {
	Suffix *int `json:"suffix"`
}

type NavigatorConfig struct {
	BindHost string `json:"bind_host"`
}

type EnvConfig struct {
	InjectURLs         *bool `json:"inject_urls"`
	InjectServicesJSON *bool `json:"inject_services_json"`
}

type PackageJSON struct {
	Name      string           `json:"name"`
	Portalmap PackagePortalmap `json:"portalmap"`
}

type PackagePortalmap struct {
	Suffix *int `json:"suffix"`
}

func (c RootConfig) ShouldInjectURLs() bool {
	if c.Env.InjectURLs == nil {
		return true
	}
	return *c.Env.InjectURLs
}

func (c RootConfig) ShouldInjectServicesJSON() bool {
	if c.Env.InjectServicesJSON == nil {
		return true
	}
	return *c.Env.InjectServicesJSON
}
