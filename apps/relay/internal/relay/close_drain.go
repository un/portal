package relay

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrDrainDeadlineExceeded = errors.New("stream drain deadline exceeded")

type StreamTerminator struct {
	Left  DuplexStream
	Right DuplexStream
}

func (t StreamTerminator) HalfCloseLeft() error {
	if t.Right == nil {
		return nil
	}
	return halfClose(t.Right)
}

func (t StreamTerminator) HalfCloseRight() error {
	if t.Left == nil {
		return nil
	}
	return halfClose(t.Left)
}

func (t StreamTerminator) HalfCloseBoth() error {
	errLeft := t.HalfCloseLeft()
	errRight := t.HalfCloseRight()
	return errors.Join(errLeft, errRight)
}

func (t StreamTerminator) ForceClose() error {
	var leftErr error
	if t.Left != nil {
		leftErr = t.Left.Close()
	}
	var rightErr error
	if t.Right != nil {
		rightErr = t.Right.Close()
	}
	return errors.Join(leftErr, rightErr)
}

func DrainUntil(ctx context.Context, done <-chan struct{}, timeout time.Duration, terminator StreamTerminator) error {
	if timeout <= 0 {
		return fmt.Errorf("drain timeout must be positive")
	}

	if err := terminator.HalfCloseBoth(); err != nil {
		return fmt.Errorf("half-close stream: %w", err)
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-done:
		return terminator.ForceClose()
	case <-timer.C:
		_ = terminator.ForceClose()
		return ErrDrainDeadlineExceeded
	case <-ctx.Done():
		_ = terminator.ForceClose()
		return ctx.Err()
	}
}

func halfClose(stream DuplexStream) error {
	if closer, ok := stream.(closeWriter); ok {
		return closer.CloseWrite()
	}
	return stream.Close()
}
