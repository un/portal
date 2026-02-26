package testfixtures

import "testing"

func TestHappyPathControlBackendSeedHasCoreEntities(t *testing.T) {
	t.Parallel()

	seed := HappyPathControlBackendSeed()
	if seed.Name != "happy-path" {
		t.Fatalf("unexpected seed name: %s", seed.Name)
	}
	if len(seed.Users) == 0 || len(seed.Networks) == 0 || len(seed.Nodes) == 0 {
		t.Fatalf("expected users/networks/nodes in happy seed")
	}
	if len(seed.Policies) == 0 || len(seed.ActivePorts) == 0 {
		t.Fatalf("expected policies and active ports in happy seed")
	}
}

func TestFailureSeedsRepresentExpectedFailureModes(t *testing.T) {
	t.Parallel()

	invalidRoute := FailureInvalidRouteControlBackendSeed()
	if invalidRoute.Name != "failure-invalid-route" {
		t.Fatalf("unexpected invalid-route seed name: %s", invalidRoute.Name)
	}
	if len(invalidRoute.Routes) < 2 {
		t.Fatalf("expected invalid-route seed to include extra invalid route")
	}

	crossTenant := FailureCrossTenantPolicyControlBackendSeed()
	if crossTenant.Name != "failure-cross-tenant-policy" {
		t.Fatalf("unexpected cross-tenant seed name: %s", crossTenant.Name)
	}
	if len(crossTenant.Users) < 3 {
		t.Fatalf("expected cross-tenant seed to include additional user")
	}
}
