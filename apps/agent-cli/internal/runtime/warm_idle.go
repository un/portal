package runtime

import (
	"sync"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

type warmEntry struct {
	state      controlbackend.ConnectionState
	active     int
	idleSince  time.Time
	lastUpdate time.Time
}

type WarmIdleLifecycle struct {
	mu      sync.Mutex
	timeout time.Duration
	now     func() time.Time
	entries map[string]*warmEntry
}

func NewWarmIdleLifecycle(timeout time.Duration) *WarmIdleLifecycle {
	if timeout <= 0 {
		timeout = 15 * time.Minute
	}
	return &WarmIdleLifecycle{
		timeout: timeout,
		now:     time.Now,
		entries: map[string]*warmEntry{},
	}
}

func (l *WarmIdleLifecycle) OnConnect(mappingID string) (shouldDial bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	entry, ok := l.entries[mappingID]
	if !ok {
		l.entries[mappingID] = &warmEntry{state: controlbackend.StateActive, active: 1, lastUpdate: now}
		return true
	}

	if entry.state == controlbackend.StateWarmIdle && now.Sub(entry.idleSince) > l.timeout {
		entry.state = controlbackend.StateDisconnected
		entry.active = 0
	}

	if entry.state == controlbackend.StateWarmIdle || entry.state == controlbackend.StateActive {
		entry.state = controlbackend.StateActive
		entry.active++
		entry.lastUpdate = now
		return false
	}

	entry.state = controlbackend.StateActive
	entry.active = 1
	entry.lastUpdate = now
	return true
}

func (l *WarmIdleLifecycle) OnStreamClosed(mappingID string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.entries[mappingID]
	if !ok {
		return
	}

	if entry.active > 0 {
		entry.active--
	}
	if entry.active == 0 {
		now := l.now()
		entry.state = controlbackend.StateWarmIdle
		entry.idleSince = now
		entry.lastUpdate = now
	}
}

func (l *WarmIdleLifecycle) ExpireIdle() []string {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	expired := []string{}
	for id, entry := range l.entries {
		if entry.state != controlbackend.StateWarmIdle {
			continue
		}
		if now.Sub(entry.idleSince) <= l.timeout {
			continue
		}
		entry.state = controlbackend.StateDisconnected
		entry.active = 0
		expired = append(expired, id)
	}
	return expired
}

func (l *WarmIdleLifecycle) State(mappingID string) controlbackend.ConnectionState {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.entries[mappingID]
	if !ok {
		return controlbackend.StateDisconnected
	}
	return entry.state
}

func (l *WarmIdleLifecycle) Disconnect(mappingID string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.entries[mappingID]
	if !ok {
		return
	}
	entry.state = controlbackend.StateDisconnected
	entry.active = 0
	entry.idleSince = time.Time{}
	entry.lastUpdate = l.now()
}
