package relay

import (
	"errors"
	"testing"
	"time"
)

func TestStreamRegistryValidTransitions(t *testing.T) {
	t.Parallel()

	now := time.Unix(12000, 0)
	registry := NewStreamRegistry()
	registry.now = func() time.Time { return now }

	registry.Add("stream_01", "session_01")

	if err := registry.Transition("stream_01", StreamStateClosed); err != nil {
		t.Fatalf("close transition: %v", err)
	}
	if err := registry.Transition("stream_01", StreamStateAbandoned); err != nil {
		t.Fatalf("abandon transition: %v", err)
	}
}

func TestStreamRegistryRejectsInvalidTransition(t *testing.T) {
	t.Parallel()

	registry := NewStreamRegistry()
	registry.Add("stream_01", "session_01")

	if err := registry.Transition("stream_01", StreamStateAbandoned); err != nil {
		t.Fatalf("active -> abandoned should be allowed: %v", err)
	}

	err := registry.Transition("stream_01", StreamStateClosed)
	if !errors.Is(err, ErrInvalidStreamTransition) {
		t.Fatalf("expected invalid transition error, got %v", err)
	}
}

func TestStreamRegistryTransitionMissingStream(t *testing.T) {
	t.Parallel()

	registry := NewStreamRegistry()
	err := registry.Transition("missing", StreamStateClosed)
	if !errors.Is(err, ErrStreamNotFound) {
		t.Fatalf("expected stream not found, got %v", err)
	}
}
