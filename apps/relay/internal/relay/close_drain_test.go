package relay

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

type spyDuplexStream struct {
	closeWriteCalls int
	closeCalls      int
}

func (s *spyDuplexStream) Read([]byte) (int, error) {
	return 0, io.EOF
}

func (s *spyDuplexStream) Write(p []byte) (int, error) {
	return len(p), nil
}

func (s *spyDuplexStream) Close() error {
	s.closeCalls++
	return nil
}

func (s *spyDuplexStream) CloseWrite() error {
	s.closeWriteCalls++
	return nil
}

func TestStreamTerminatorHalfCloseUsesCloseWrite(t *testing.T) {
	t.Parallel()

	left := &spyDuplexStream{}
	right := &spyDuplexStream{}

	terminator := StreamTerminator{Left: left, Right: right}
	if err := terminator.HalfCloseLeft(); err != nil {
		t.Fatalf("half close left: %v", err)
	}
	if err := terminator.HalfCloseRight(); err != nil {
		t.Fatalf("half close right: %v", err)
	}

	if right.closeWriteCalls != 1 {
		t.Fatalf("expected right closeWrite once, got %d", right.closeWriteCalls)
	}
	if left.closeWriteCalls != 1 {
		t.Fatalf("expected left closeWrite once, got %d", left.closeWriteCalls)
	}
}

func TestDrainUntilHonorsDeadline(t *testing.T) {
	t.Parallel()

	left := &spyDuplexStream{}
	right := &spyDuplexStream{}
	done := make(chan struct{})

	err := DrainUntil(context.Background(), done, 20*time.Millisecond, StreamTerminator{Left: left, Right: right})
	if !errors.Is(err, ErrDrainDeadlineExceeded) {
		t.Fatalf("expected drain deadline exceeded, got %v", err)
	}
	if left.closeCalls == 0 || right.closeCalls == 0 {
		t.Fatalf("expected force close on deadline")
	}
}

func TestDrainUntilCompletesBeforeDeadline(t *testing.T) {
	t.Parallel()

	left := &spyDuplexStream{}
	right := &spyDuplexStream{}
	done := make(chan struct{})
	close(done)

	err := DrainUntil(context.Background(), done, time.Second, StreamTerminator{Left: left, Right: right})
	if err != nil {
		t.Fatalf("expected successful drain, got %v", err)
	}
	if left.closeCalls == 0 || right.closeCalls == 0 {
		t.Fatalf("expected force close after drain")
	}
}
