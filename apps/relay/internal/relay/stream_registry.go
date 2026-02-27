package relay

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrStreamNotFound          = errors.New("stream not found")
	ErrInvalidStreamTransition = errors.New("invalid stream transition")
)

type StreamState string

const (
	StreamStateActive    StreamState = "active"
	StreamStateClosed    StreamState = "closed"
	StreamStateAbandoned StreamState = "abandoned"
)

type StreamRecord struct {
	StreamID       string
	SessionID      string
	State          StreamState
	LastActivityAt time.Time
	ClosedAt       time.Time
}

type StreamRegistry struct {
	mu      sync.RWMutex
	now     func() time.Time
	streams map[string]StreamRecord
}

func NewStreamRegistry() *StreamRegistry {
	return &StreamRegistry{
		now:     time.Now,
		streams: map[string]StreamRecord{},
	}
}

func (r *StreamRegistry) Add(streamID, sessionID string) {
	now := r.now().UTC()

	r.mu.Lock()
	r.streams[streamID] = StreamRecord{
		StreamID:       streamID,
		SessionID:      sessionID,
		State:          StreamStateActive,
		LastActivityAt: now,
	}
	r.mu.Unlock()
}

func (r *StreamRegistry) Touch(streamID string) {
	now := r.now().UTC()

	r.mu.Lock()
	record, ok := r.streams[streamID]
	if !ok {
		r.mu.Unlock()
		return
	}
	record.LastActivityAt = now
	r.streams[streamID] = record
	r.mu.Unlock()
}

func (r *StreamRegistry) MarkClosed(streamID string) {
	_ = r.Transition(streamID, StreamStateClosed)
}

func (r *StreamRegistry) MarkAbandoned(streamID string) {
	_ = r.Transition(streamID, StreamStateAbandoned)
}

func (r *StreamRegistry) Transition(streamID string, nextState StreamState) error {
	now := r.now().UTC()

	r.mu.Lock()
	defer r.mu.Unlock()

	record, ok := r.streams[streamID]
	if !ok {
		return ErrStreamNotFound
	}

	if !isAllowedStreamTransition(record.State, nextState) {
		return fmt.Errorf("%s -> %s: %w", record.State, nextState, ErrInvalidStreamTransition)
	}

	record.State = nextState
	if nextState == StreamStateClosed {
		record.ClosedAt = now
	}
	record.LastActivityAt = now
	r.streams[streamID] = record

	return nil
}

func (r *StreamRegistry) EvictAbandoned(maxIdle time.Duration) []StreamRecord {
	now := r.now().UTC()

	r.mu.Lock()
	defer r.mu.Unlock()

	evicted := make([]StreamRecord, 0)
	for streamID, record := range r.streams {
		if record.State == StreamStateActive {
			continue
		}
		if now.Sub(record.LastActivityAt) < maxIdle {
			continue
		}
		evicted = append(evicted, record)
		delete(r.streams, streamID)
	}

	return evicted
}

func (r *StreamRegistry) Exists(streamID string) bool {
	r.mu.RLock()
	_, ok := r.streams[streamID]
	r.mu.RUnlock()
	return ok
}

func isAllowedStreamTransition(current, next StreamState) bool {
	switch current {
	case StreamStateActive:
		return next == StreamStateClosed || next == StreamStateAbandoned
	case StreamStateClosed:
		return next == StreamStateAbandoned
	case StreamStateAbandoned:
		return false
	default:
		return false
	}
}
