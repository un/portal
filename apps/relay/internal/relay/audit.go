package relay

import (
	"sync"
	"time"
)

type RelayAuditEvent struct {
	At         time.Time
	Action     string
	Outcome    string
	Reason     string
	SessionID  string
	StreamID   string
	TenantHash string
	NetworkID  string
	NodeID     string
	RemotePort string
}

type InMemoryAuditEmitter struct {
	mu     sync.Mutex
	now    func() time.Time
	events []RelayAuditEvent
}

func NewInMemoryAuditEmitter() *InMemoryAuditEmitter {
	return &InMemoryAuditEmitter{
		now:    time.Now,
		events: []RelayAuditEvent{},
	}
}

func (e *InMemoryAuditEmitter) Emit(event RelayAuditEvent) {
	if e == nil {
		return
	}

	event.At = event.At.UTC()
	if event.At.IsZero() {
		event.At = e.now().UTC()
	}

	e.mu.Lock()
	e.events = append(e.events, event)
	e.mu.Unlock()
}

func (e *InMemoryAuditEmitter) Snapshot() []RelayAuditEvent {
	if e == nil {
		return nil
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]RelayAuditEvent, len(e.events))
	copy(out, e.events)
	return out
}
