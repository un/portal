package runtime

import (
	"context"
	"errors"
	"sync"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

var ErrDraining = errors.New("runtime is draining")

type DrainController struct {
	mu      sync.Mutex
	state   controlbackend.ConnectionState
	active  int
	drained chan struct{}
	closed  bool
}

func NewDrainController() *DrainController {
	return &DrainController{state: controlbackend.StateActive, drained: make(chan struct{})}
}

func (d *DrainController) BeginStream() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.state == controlbackend.StateDraining || d.state == controlbackend.StateDisconnected {
		return ErrDraining
	}
	if d.state == controlbackend.StateWarmIdle {
		d.state = controlbackend.StateActive
	}
	d.active++
	return nil
}

func (d *DrainController) EndStream() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.active > 0 {
		d.active--
	}
	if d.state == controlbackend.StateDraining && d.active == 0 {
		d.state = controlbackend.StateDisconnected
		d.closeDrainedLocked()
	}
}

func (d *DrainController) StartDrain() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.state == controlbackend.StateDraining || d.state == controlbackend.StateDisconnected {
		return
	}
	d.state = controlbackend.StateDraining
	if d.active == 0 {
		d.state = controlbackend.StateDisconnected
		d.closeDrainedLocked()
	}
}

func (d *DrainController) Wait(ctx context.Context) error {
	d.mu.Lock()
	state := d.state
	drained := d.drained
	d.mu.Unlock()

	if state != controlbackend.StateDraining {
		return nil
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-drained:
		return nil
	}
}

func (d *DrainController) State() controlbackend.ConnectionState {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.state
}

func (d *DrainController) closeDrainedLocked() {
	if d.closed {
		return
	}
	close(d.drained)
	d.closed = true
}
