package relay

import (
	"errors"
	"sync"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

var ErrSessionNotFound = errors.New("session not found")

type Session struct {
	SessionID        string
	Identity         controlbackend.Identity
	TenantID         string
	ConnectedAt      time.Time
	LastHeartbeatAt  time.Time
	LeaseExpiresAt   time.Time
	InFlightStreams  int
	MaxStreamPerConn int
}

type SessionRegistryConfig struct {
	HeartbeatTimeout time.Duration
}

type SessionRegistry struct {
	mu       sync.RWMutex
	config   SessionRegistryConfig
	now      func() time.Time
	sessions map[string]Session
}

func NewSessionRegistry(config SessionRegistryConfig) *SessionRegistry {
	if config.HeartbeatTimeout <= 0 {
		config.HeartbeatTimeout = 30 * time.Second
	}

	return &SessionRegistry{
		config:   config,
		now:      time.Now,
		sessions: map[string]Session{},
	}
}

func (r *SessionRegistry) Add(authSession AuthSession, leaseTTL time.Duration) Session {
	now := r.now().UTC()
	session := Session{
		SessionID:       authSession.SessionID,
		Identity:        authSession.Identity,
		TenantID:        authSession.TenantID,
		ConnectedAt:     now,
		LastHeartbeatAt: now,
		LeaseExpiresAt:  now.Add(leaseTTL),
	}

	r.mu.Lock()
	r.sessions[session.SessionID] = session
	r.mu.Unlock()

	return session
}

func (r *SessionRegistry) Remove(sessionID string) {
	r.mu.Lock()
	delete(r.sessions, sessionID)
	r.mu.Unlock()
}

func (r *SessionRegistry) Get(sessionID string) (Session, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	session, ok := r.sessions[sessionID]
	return session, ok
}

func (r *SessionRegistry) List() []Session {
	r.mu.RLock()
	defer r.mu.RUnlock()

	sessions := make([]Session, 0, len(r.sessions))
	for _, session := range r.sessions {
		sessions = append(sessions, session)
	}
	return sessions
}

func (r *SessionRegistry) Touch(sessionID string, leaseTTL time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	session, ok := r.sessions[sessionID]
	if !ok {
		return ErrSessionNotFound
	}

	now := r.now().UTC()
	session.LastHeartbeatAt = now
	if leaseTTL > 0 {
		session.LeaseExpiresAt = now.Add(leaseTTL)
	}
	r.sessions[sessionID] = session

	return nil
}

func (r *SessionRegistry) EvictStale() []Session {
	now := r.now().UTC()

	r.mu.Lock()
	defer r.mu.Unlock()

	evicted := make([]Session, 0)
	for sessionID, session := range r.sessions {
		leaseExpired := !session.LeaseExpiresAt.IsZero() && !session.LeaseExpiresAt.After(now)
		heartbeatExpired := now.Sub(session.LastHeartbeatAt) > r.config.HeartbeatTimeout
		if leaseExpired || heartbeatExpired {
			evicted = append(evicted, session)
			delete(r.sessions, sessionID)
		}
	}

	return evicted
}
