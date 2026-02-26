package mock

import (
	"testing"

	controlbackend "github.com/tidy-planet/l4-tunnel/packages/control-backend"
	testfixtures "github.com/tidy-planet/l4-tunnel/packages/test-fixtures"
)

func TestNewStorageStartsEmpty(t *testing.T) {
	t.Parallel()

	storage := NewStorage()
	snapshot := storage.Snapshot()

	if len(snapshot.Identities) != 0 || len(snapshot.Routes) != 0 || len(snapshot.Policies) != 0 || len(snapshot.Active) != 0 || len(snapshot.Leases) != 0 || len(snapshot.Events) != 0 {
		t.Fatalf("expected empty snapshot, got %+v", snapshot)
	}
}

func TestLoadFixtureAndSnapshotAreDeterministic(t *testing.T) {
	t.Parallel()

	seed := testfixtures.HappyPathControlBackendSeed()
	seed.Users = []testfixtures.IdentityRecord{
		{Token: "token_b", Identity: controlbackend.Identity{OrgID: "org_01", Subject: "b"}},
		{Token: "token_a", Identity: controlbackend.Identity{OrgID: "org_01", Subject: "a"}},
	}

	storage, err := NewStorageFromFixture(fixtureFromSeed(seed))
	if err != nil {
		t.Fatalf("expected no error loading fixture: %v", err)
	}

	first := storage.Snapshot()
	second := storage.Snapshot()

	if len(first.Identities) != 2 {
		t.Fatalf("expected 2 identities, got %d", len(first.Identities))
	}
	if first.Identities[0].Token != "token_a" || first.Identities[1].Token != "token_b" {
		t.Fatalf("expected deterministic identity order, got %+v", first.Identities)
	}

	if len(second.Identities) != len(first.Identities) {
		t.Fatalf("expected deterministic snapshots")
	}
	if second.Identities[0].Token != first.Identities[0].Token || second.Identities[1].Token != first.Identities[1].Token {
		t.Fatalf("expected stable ordering across snapshots")
	}
}

func TestHappySeedLoadsFromCleanState(t *testing.T) {
	t.Parallel()

	storage := storageFromSeed(t, testfixtures.HappyPathControlBackendSeed())
	snapshot := storage.Snapshot()

	if len(snapshot.Identities) == 0 || len(snapshot.Routes) == 0 || len(snapshot.Policies) == 0 || len(snapshot.Active) == 0 {
		t.Fatalf("expected happy seed to load required data, got %+v", snapshot)
	}
}

func TestLoadFixtureRejectsInvalidRouteKey(t *testing.T) {
	t.Parallel()

	storage := NewStorage()
	err := storage.LoadFixture(fixtureFromSeed(testfixtures.FailureInvalidRouteControlBackendSeed()))

	if err == nil {
		t.Fatalf("expected invalid route key error")
	}
}
