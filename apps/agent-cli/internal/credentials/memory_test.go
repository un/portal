package credentials

import (
	"context"
	"errors"
	"testing"
)

func TestMemoryStoreRoundTrip(t *testing.T) {
	store := NewMemoryStore()

	if err := store.Save(context.Background(), "token", "secret-value"); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	value, err := store.Load(context.Background(), "token")
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if value != "secret-value" {
		t.Fatalf("unexpected value %q", value)
	}

	if err := store.Delete(context.Background(), "token"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	_, err = store.Load(context.Background(), "token")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
