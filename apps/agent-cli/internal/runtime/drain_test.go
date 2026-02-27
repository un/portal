package runtime

import (
	"context"
	"errors"
	"testing"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func TestDrainControllerRejectsNewStreamsWhileDraining(t *testing.T) {
	d := NewDrainController()
	if err := d.BeginStream(); err != nil {
		t.Fatalf("begin stream failed: %v", err)
	}

	d.StartDrain()
	if state := d.State(); state != controlbackend.StateDraining {
		t.Fatalf("expected draining state, got %s", state)
	}

	err := d.BeginStream()
	if !errors.Is(err, ErrDraining) {
		t.Fatalf("expected ErrDraining, got %v", err)
	}
}

func TestDrainControllerWaitsForInFlightStream(t *testing.T) {
	d := NewDrainController()
	if err := d.BeginStream(); err != nil {
		t.Fatalf("begin stream failed: %v", err)
	}
	d.StartDrain()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	waitDone := make(chan error, 1)
	go func() {
		waitDone <- d.Wait(ctx)
	}()

	select {
	case <-waitDone:
		t.Fatalf("wait returned before stream completed")
	case <-time.After(5 * time.Millisecond):
	}

	d.EndStream()

	if err := <-waitDone; err != nil {
		t.Fatalf("wait failed: %v", err)
	}
	if state := d.State(); state != controlbackend.StateDisconnected {
		t.Fatalf("expected disconnected after drain, got %s", state)
	}
}
