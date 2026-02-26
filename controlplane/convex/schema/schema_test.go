package schema

import "testing"

func TestSchemaCoversControlEntities(t *testing.T) {
	t.Parallel()

	requiredTables := []string{
		"users",
		"orgs",
		"memberships",
		"networks",
		"nodes",
		"policies",
		"active_ports",
		"leases",
		"audit_events",
	}

	model := Model()
	for _, table := range requiredTables {
		if _, ok := model.Tables[table]; !ok {
			t.Fatalf("missing required table: %s", table)
		}
	}
}

func TestPrimaryIndexesExistForControlLookups(t *testing.T) {
	t.Parallel()

	requiredIndexes := map[string][]string{
		"users":        {"by_external_auth_id"},
		"orgs":         {"by_slug"},
		"memberships":  {"by_org_user"},
		"networks":     {"by_org_slug"},
		"nodes":        {"by_org_network_name"},
		"policies":     {"by_mapping"},
		"active_ports": {"by_mapping"},
		"leases":       {"by_mapping", "by_expiry"},
		"audit_events": {"by_org_created_at"},
	}

	model := Model()
	for tableName, indexes := range requiredIndexes {
		table, ok := model.Tables[tableName]
		if !ok {
			t.Fatalf("table %s missing", tableName)
		}

		set := map[string]struct{}{}
		for _, index := range table.Indexes {
			set[index.Name] = struct{}{}
		}

		for _, name := range indexes {
			if _, ok := set[name]; !ok {
				t.Fatalf("table %s missing index %s", tableName, name)
			}
		}
	}
}

func TestSchemaValidationPasses(t *testing.T) {
	t.Parallel()

	if err := Validate(Model()); err != nil {
		t.Fatalf("expected schema to validate, got error: %v", err)
	}
}
