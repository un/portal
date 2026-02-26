package schema

import (
	"errors"
	"fmt"
)

type IndexSchema struct {
	Name   string
	Fields []string
}

type TableSchema struct {
	Name     string
	Fields   []string
	Required []string
	Indexes  []IndexSchema
}

type Schema struct {
	Tables map[string]TableSchema
}

func Model() Schema {
	return Schema{
		Tables: map[string]TableSchema{
			"users": {
				Name:     "users",
				Fields:   []string{"id", "email", "external_auth_id", "created_at"},
				Required: []string{"id", "email", "external_auth_id", "created_at"},
				Indexes: []IndexSchema{
					{Name: "by_external_auth_id", Fields: []string{"external_auth_id"}},
					{Name: "by_email", Fields: []string{"email"}},
				},
			},
			"orgs": {
				Name:     "orgs",
				Fields:   []string{"id", "slug", "name", "created_at"},
				Required: []string{"id", "slug", "name", "created_at"},
				Indexes: []IndexSchema{
					{Name: "by_slug", Fields: []string{"slug"}},
				},
			},
			"memberships": {
				Name:     "memberships",
				Fields:   []string{"id", "org_id", "user_id", "role", "created_at"},
				Required: []string{"id", "org_id", "user_id", "role", "created_at"},
				Indexes: []IndexSchema{
					{Name: "by_org_user", Fields: []string{"org_id", "user_id"}},
					{Name: "by_user", Fields: []string{"user_id"}},
				},
			},
			"networks": {
				Name:     "networks",
				Fields:   []string{"id", "org_id", "slug", "name", "created_at"},
				Required: []string{"id", "org_id", "slug", "name", "created_at"},
				Indexes: []IndexSchema{
					{Name: "by_org_slug", Fields: []string{"org_id", "slug"}},
					{Name: "by_org", Fields: []string{"org_id"}},
				},
			},
			"nodes": {
				Name:     "nodes",
				Fields:   []string{"id", "org_id", "network_id", "kind", "name", "created_at"},
				Required: []string{"id", "org_id", "network_id", "kind", "name", "created_at"},
				Indexes: []IndexSchema{
					{Name: "by_network", Fields: []string{"network_id"}},
					{Name: "by_org_network_name", Fields: []string{"org_id", "network_id", "name"}},
				},
			},
			"policies": {
				Name:     "policies",
				Fields:   []string{"id", "org_id", "network_id", "client_node_id", "server_node_id", "remote_port", "enabled", "updated_at"},
				Required: []string{"id", "org_id", "network_id", "client_node_id", "server_node_id", "remote_port", "enabled", "updated_at"},
				Indexes: []IndexSchema{
					{Name: "by_mapping", Fields: []string{"org_id", "network_id", "client_node_id", "server_node_id", "remote_port"}},
					{Name: "by_server", Fields: []string{"server_node_id"}},
				},
			},
			"active_ports": {
				Name:     "active_ports",
				Fields:   []string{"id", "org_id", "network_id", "server_node_id", "remote_port", "state", "revision", "updated_at"},
				Required: []string{"id", "org_id", "network_id", "server_node_id", "remote_port", "state", "revision", "updated_at"},
				Indexes: []IndexSchema{
					{Name: "by_mapping", Fields: []string{"org_id", "network_id", "server_node_id", "remote_port"}},
					{Name: "by_network", Fields: []string{"network_id"}},
				},
			},
			"leases": {
				Name:     "leases",
				Fields:   []string{"id", "org_id", "network_id", "server_node_id", "remote_port", "lease_owner", "expires_at", "updated_at"},
				Required: []string{"id", "org_id", "network_id", "server_node_id", "remote_port", "lease_owner", "expires_at", "updated_at"},
				Indexes: []IndexSchema{
					{Name: "by_mapping", Fields: []string{"org_id", "network_id", "server_node_id", "remote_port"}},
					{Name: "by_expiry", Fields: []string{"expires_at"}},
				},
			},
			"audit_events": {
				Name:     "audit_events",
				Fields:   []string{"id", "org_id", "actor_user_id", "event_type", "resource_type", "resource_id", "created_at", "payload"},
				Required: []string{"id", "org_id", "event_type", "resource_type", "resource_id", "created_at"},
				Indexes: []IndexSchema{
					{Name: "by_org_created_at", Fields: []string{"org_id", "created_at"}},
					{Name: "by_resource", Fields: []string{"resource_type", "resource_id"}},
				},
			},
		},
	}
}

func Validate(s Schema) error {
	if len(s.Tables) == 0 {
		return errors.New("schema must define at least one table")
	}

	for tableName, table := range s.Tables {
		if table.Name == "" {
			return fmt.Errorf("table %q must define a name", tableName)
		}
		if table.Name != tableName {
			return fmt.Errorf("table %q has mismatched name %q", tableName, table.Name)
		}

		fieldSet := map[string]struct{}{}
		for _, field := range table.Fields {
			if _, ok := fieldSet[field]; ok {
				return fmt.Errorf("table %q has duplicate field %q", tableName, field)
			}
			fieldSet[field] = struct{}{}
		}

		for _, required := range table.Required {
			if _, ok := fieldSet[required]; !ok {
				return fmt.Errorf("table %q requires unknown field %q", tableName, required)
			}
		}

		indexNames := map[string]struct{}{}
		for _, index := range table.Indexes {
			if index.Name == "" {
				return fmt.Errorf("table %q has unnamed index", tableName)
			}
			if _, ok := indexNames[index.Name]; ok {
				return fmt.Errorf("table %q has duplicate index name %q", tableName, index.Name)
			}
			indexNames[index.Name] = struct{}{}

			if len(index.Fields) == 0 {
				return fmt.Errorf("table %q index %q must include fields", tableName, index.Name)
			}
			for _, field := range index.Fields {
				if _, ok := fieldSet[field]; !ok {
					return fmt.Errorf("table %q index %q references unknown field %q", tableName, index.Name, field)
				}
			}
		}
	}

	return nil
}
