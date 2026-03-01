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

	authRevoked := FailureAuthRevokedControlBackendSeed()
	if authRevoked.Name != "failure-auth-revoked" {
		t.Fatalf("unexpected auth-revoked seed name: %s", authRevoked.Name)
	}
	if len(authRevoked.Users) != 2 {
		t.Fatalf("expected auth-revoked seed to carry rotated token set")
	}

	enrollmentMisuse := FailureEnrollmentMisuseControlBackendSeed()
	if enrollmentMisuse.Name != "failure-enrollment-misuse" {
		t.Fatalf("unexpected enrollment-misuse seed name: %s", enrollmentMisuse.Name)
	}
	if len(enrollmentMisuse.Enrollments) != 1 || enrollmentMisuse.Enrollments[0].Enrolled {
		t.Fatalf("expected enrollment-misuse seed to mark node as unenrolled")
	}

	policyRevoke := PolicyRevokeControlBackendSeed()
	if policyRevoke.Name != "policy-revoke" {
		t.Fatalf("unexpected policy-revoke seed name: %s", policyRevoke.Name)
	}
	if len(policyRevoke.Events) < 3 {
		t.Fatalf("expected policy-revoke seed to include policy/token revoke events")
	}

	statusDiag := StatusDiagnosticsControlBackendSeed()
	if statusDiag.Name != "status-diagnostics" {
		t.Fatalf("unexpected status-diagnostics seed name: %s", statusDiag.Name)
	}
	if len(statusDiag.Events) < 3 {
		t.Fatalf("expected status-diagnostics seed to include deterministic diagnostics events")
	}
}
