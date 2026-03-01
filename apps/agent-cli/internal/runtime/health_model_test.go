package runtime

import (
	"context"
	"testing"

	"github.com/un/portal/apps/agent-cli/internal/credentials"
)

func TestRuntimeHealthModelPersistsAndLoads(t *testing.T) {
	store := credentials.NewMemoryStore()
	model := DefaultRuntimeHealth("client")
	model.ConnectionState = "ACTIVE"
	model.Binds.ConflictCount = 2
	model.Subscription.Ready = true
	model.Subscription.Degraded = false
	model.LastCursor = "17"

	if err := SaveRuntimeHealth(context.Background(), store, model); err != nil {
		t.Fatalf("save runtime health failed: %v", err)
	}

	loaded, ok, err := LoadRuntimeHealth(context.Background(), store)
	if err != nil {
		t.Fatalf("load runtime health failed: %v", err)
	}
	if !ok {
		t.Fatalf("expected persisted runtime health to exist")
	}
	if loaded.ConnectionState != "ACTIVE" {
		t.Fatalf("expected active connection state, got %q", loaded.ConnectionState)
	}
	if loaded.Binds.ConflictCount != 2 {
		t.Fatalf("expected bind conflict count 2, got %d", loaded.Binds.ConflictCount)
	}
	if loaded.LastCursor != "17" {
		t.Fatalf("expected last cursor 17, got %q", loaded.LastCursor)
	}
}
