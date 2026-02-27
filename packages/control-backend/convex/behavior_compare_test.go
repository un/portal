package convex

import (
	"context"
	"reflect"
	"sort"
	"testing"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
	"github.com/remcode/l4-tunnel/packages/control-backend/mock"
	testfixtures "github.com/remcode/l4-tunnel/packages/test-fixtures"
)

func TestConvexAdapterMatchesMockBehavior(t *testing.T) {
	t.Parallel()

	seed := testfixtures.HappyPathControlBackendSeed()
	convexBackend := adapterFromSeed(t, seed)
	mockBackend := mockFromSeed(t, seed)

	ctx := context.Background()
	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 3000}

	convexRoute, err := convexBackend.GetRoute(ctx, key)
	if err != nil {
		t.Fatalf("convex get route failed: %v", err)
	}
	mockRoute, err := mockBackend.GetRoute(ctx, key)
	if err != nil {
		t.Fatalf("mock get route failed: %v", err)
	}
	if !reflect.DeepEqual(convexRoute, mockRoute) {
		t.Fatalf("route drift: convex=%+v mock=%+v", convexRoute, mockRoute)
	}

	identity := controlbackend.Identity{OrgID: "org_01", Subject: "subject_a"}
	convexPolicy, err := convexBackend.GetPolicy(ctx, identity, key)
	if err != nil {
		t.Fatalf("convex get policy failed: %v", err)
	}
	mockPolicy, err := mockBackend.GetPolicy(ctx, identity, key)
	if err != nil {
		t.Fatalf("mock get policy failed: %v", err)
	}
	if !reflect.DeepEqual(convexPolicy, mockPolicy) {
		t.Fatalf("policy drift: convex=%+v mock=%+v", convexPolicy, mockPolicy)
	}

	port := controlbackend.ActivePort{Key: key, Advertiser: "node_01", LeaseID: "lease_01"}
	if err := convexBackend.UpsertActivePort(ctx, port); err != nil {
		t.Fatalf("convex upsert failed: %v", err)
	}
	if err := mockBackend.UpsertActivePort(ctx, port); err != nil {
		t.Fatalf("mock upsert failed: %v", err)
	}

	convexPorts, err := convexBackend.ListActivePorts(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("convex list active ports failed: %v", err)
	}
	mockPorts, err := mockBackend.ListActivePorts(ctx, controlbackend.SubscriptionScope{OrgID: "org_01", NetworkID: "net_01"})
	if err != nil {
		t.Fatalf("mock list active ports failed: %v", err)
	}

	sort.Slice(convexPorts, func(i, j int) bool { return convexPorts[i].Advertiser < convexPorts[j].Advertiser })
	sort.Slice(mockPorts, func(i, j int) bool { return mockPorts[i].Advertiser < mockPorts[j].Advertiser })
	if !reflect.DeepEqual(convexPorts, mockPorts) {
		t.Fatalf("active port drift: convex=%+v mock=%+v", convexPorts, mockPorts)
	}
}

func mockFromSeed(t *testing.T, seed testfixtures.ControlBackendSeed) controlbackend.ControlBackend {
	t.Helper()

	storage, err := mock.NewStorageFromFixture(mockFixtureFromSeed(seed))
	if err != nil {
		t.Fatalf("mock storage seed failed: %v", err)
	}
	return storage
}

func mockFixtureFromSeed(seed testfixtures.ControlBackendSeed) mock.Fixture {
	fixture := mock.Fixture{
		Identities:  make([]mock.IdentityFixture, 0, len(seed.Users)),
		Routes:      make([]mock.RouteFixture, 0, len(seed.Routes)),
		Policies:    make([]mock.PolicyFixture, 0, len(seed.Policies)),
		Active:      make([]mock.ActivePortFixture, 0, len(seed.ActivePorts)),
		Leases:      make([]mock.LeaseFixture, 0, len(seed.Leases)),
		Enrollments: make([]mock.EnrollmentFixture, 0, len(seed.Enrollments)),
		Events:      append([]controlbackend.Event{}, seed.Events...),
	}

	for _, user := range seed.Users {
		fixture.Identities = append(fixture.Identities, mock.IdentityFixture{Token: user.Token, Identity: user.Identity})
	}
	for _, route := range seed.Routes {
		fixture.Routes = append(fixture.Routes, mock.RouteFixture{Route: route})
	}
	for _, policy := range seed.Policies {
		fixture.Policies = append(fixture.Policies, mock.PolicyFixture{Subject: policy.Subject, Route: policy.Key, Policy: policy.Policy})
	}
	for _, port := range seed.ActivePorts {
		fixture.Active = append(fixture.Active, mock.ActivePortFixture{Port: port})
	}
	for _, lease := range seed.Leases {
		fixture.Leases = append(fixture.Leases, mock.LeaseFixture{Lease: lease})
	}
	for _, enrollment := range seed.Enrollments {
		fixture.Enrollments = append(fixture.Enrollments, mock.EnrollmentFixture{NodeID: enrollment.NodeID, Enrolled: enrollment.Enrolled})
	}

	return fixture
}
