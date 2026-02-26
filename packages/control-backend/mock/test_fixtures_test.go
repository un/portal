package mock

import (
	"testing"

	controlbackend "github.com/tidy-planet/l4-tunnel/packages/control-backend"
	testfixtures "github.com/tidy-planet/l4-tunnel/packages/test-fixtures"
)

func storageFromSeed(t *testing.T, seed testfixtures.ControlBackendSeed) *Storage {
	t.Helper()

	storage, err := NewStorageFromFixture(fixtureFromSeed(seed))
	if err != nil {
		t.Fatalf("failed to create storage for seed %q: %v", seed.Name, err)
	}

	return storage
}

func fixtureFromSeed(seed testfixtures.ControlBackendSeed) Fixture {
	fixture := Fixture{
		Identities:  make([]IdentityFixture, 0, len(seed.Users)),
		Routes:      make([]RouteFixture, 0, len(seed.Routes)),
		Policies:    make([]PolicyFixture, 0, len(seed.Policies)),
		Active:      make([]ActivePortFixture, 0, len(seed.ActivePorts)),
		Leases:      make([]LeaseFixture, 0, len(seed.Leases)),
		Enrollments: make([]EnrollmentFixture, 0, len(seed.Enrollments)),
		Events:      append([]controlbackend.Event{}, seed.Events...),
	}

	for _, user := range seed.Users {
		fixture.Identities = append(fixture.Identities, IdentityFixture{Token: user.Token, Identity: user.Identity})
	}
	for _, route := range seed.Routes {
		fixture.Routes = append(fixture.Routes, RouteFixture{Route: route})
	}
	for _, policy := range seed.Policies {
		fixture.Policies = append(fixture.Policies, PolicyFixture{Subject: policy.Subject, Route: policy.Key, Policy: policy.Policy})
	}
	for _, port := range seed.ActivePorts {
		fixture.Active = append(fixture.Active, ActivePortFixture{Port: port})
	}
	for _, lease := range seed.Leases {
		fixture.Leases = append(fixture.Leases, LeaseFixture{Lease: lease})
	}
	for _, enrollment := range seed.Enrollments {
		fixture.Enrollments = append(fixture.Enrollments, EnrollmentFixture{NodeID: enrollment.NodeID, Enrolled: enrollment.Enrolled})
	}

	return fixture
}
