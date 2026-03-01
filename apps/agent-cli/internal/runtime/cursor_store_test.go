package runtime

import (
	"context"
	"errors"
	"testing"

	"github.com/un/portal/apps/agent-cli/internal/credentials"
)

func TestCredentialCursorStorePersistsAcrossInstances(t *testing.T) {
	store := credentials.NewMemoryStore()
	first := NewCredentialCursorStore(store)
	if err := first.Save(context.Background(), "42"); err != nil {
		t.Fatalf("save cursor failed: %v", err)
	}

	second := NewCredentialCursorStore(store)
	cursor, err := second.Load(context.Background())
	if err != nil {
		t.Fatalf("load cursor failed: %v", err)
	}
	if cursor != "42" {
		t.Fatalf("expected cursor 42, got %q", cursor)
	}
}

func TestCredentialCursorStoreClearsInvalidCursor(t *testing.T) {
	store := credentials.NewMemoryStore()
	if err := store.Save(context.Background(), RuntimeCursorStoreKey, "bad-cursor"); err != nil {
		t.Fatalf("seed invalid cursor: %v", err)
	}

	cursorStore := NewCredentialCursorStore(store)
	cursor, err := cursorStore.Load(context.Background())
	if !errors.Is(err, ErrInvalidSubscriptionCursor) {
		t.Fatalf("expected invalid cursor error, got %v", err)
	}
	if cursor != "" {
		t.Fatalf("expected empty cursor after invalid value, got %q", cursor)
	}

	if _, err := store.Load(context.Background(), RuntimeCursorStoreKey); !errors.Is(err, credentials.ErrNotFound) {
		t.Fatalf("expected invalid cursor key to be removed, got %v", err)
	}
}
