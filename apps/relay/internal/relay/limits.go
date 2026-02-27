package relay

import (
	"fmt"
	"sync"
	"time"
)

const (
	LimitKindGlobalStreams  = "global_stream_cap"
	LimitKindTenantStreams  = "tenant_stream_cap"
	LimitKindSessionStreams = "session_stream_cap"
	LimitKindIdentityRate   = "identity_rate_limit"
)

type LimitConfig struct {
	MaxConcurrentGlobal      int
	MaxConcurrentPerTenant   int
	MaxConcurrentPerSession  int
	MaxOpenPerMinuteIdentity int
}

type LimitViolation struct {
	Kind      string
	Identity  string
	TenantID  string
	SessionID string
	Current   int
	Limit     int
	At        time.Time
}

type LimitError struct {
	Violation LimitViolation
}

func (e *LimitError) Error() string {
	return fmt.Sprintf("%s exceeded current=%d limit=%d", e.Violation.Kind, e.Violation.Current, e.Violation.Limit)
}

type identityWindow struct {
	WindowStarted time.Time
	Count         int
}

type LimitGuard struct {
	mu sync.Mutex

	config LimitConfig
	now    func() time.Time

	activeGlobal  int
	activeTenant  map[string]int
	activeSession map[string]int
	rateIdentity  map[string]identityWindow
	violations    []LimitViolation
}

func NewLimitGuard(config LimitConfig) *LimitGuard {
	return &LimitGuard{
		config:        config,
		now:           time.Now,
		activeTenant:  map[string]int{},
		activeSession: map[string]int{},
		rateIdentity:  map[string]identityWindow{},
		violations:    []LimitViolation{},
	}
}

func (g *LimitGuard) TryAcquire(identity, tenantID, sessionID string) (func(), error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := g.now().UTC()

	if g.config.MaxOpenPerMinuteIdentity > 0 {
		window := g.rateIdentity[identity]
		if window.WindowStarted.IsZero() || now.Sub(window.WindowStarted) >= time.Minute {
			window = identityWindow{WindowStarted: now, Count: 0}
		}
		window.Count++
		g.rateIdentity[identity] = window
		if window.Count > g.config.MaxOpenPerMinuteIdentity {
			return nil, g.limitViolation(now, LimitViolation{
				Kind:     LimitKindIdentityRate,
				Identity: identity,
				TenantID: tenantID,
				Current:  window.Count,
				Limit:    g.config.MaxOpenPerMinuteIdentity,
			})
		}
	}

	globalNext := g.activeGlobal + 1
	if g.config.MaxConcurrentGlobal > 0 && globalNext > g.config.MaxConcurrentGlobal {
		return nil, g.limitViolation(now, LimitViolation{
			Kind:      LimitKindGlobalStreams,
			Identity:  identity,
			TenantID:  tenantID,
			SessionID: sessionID,
			Current:   globalNext,
			Limit:     g.config.MaxConcurrentGlobal,
		})
	}

	tenantNext := g.activeTenant[tenantID] + 1
	if g.config.MaxConcurrentPerTenant > 0 && tenantNext > g.config.MaxConcurrentPerTenant {
		return nil, g.limitViolation(now, LimitViolation{
			Kind:      LimitKindTenantStreams,
			Identity:  identity,
			TenantID:  tenantID,
			SessionID: sessionID,
			Current:   tenantNext,
			Limit:     g.config.MaxConcurrentPerTenant,
		})
	}

	sessionNext := g.activeSession[sessionID] + 1
	if g.config.MaxConcurrentPerSession > 0 && sessionNext > g.config.MaxConcurrentPerSession {
		return nil, g.limitViolation(now, LimitViolation{
			Kind:      LimitKindSessionStreams,
			Identity:  identity,
			TenantID:  tenantID,
			SessionID: sessionID,
			Current:   sessionNext,
			Limit:     g.config.MaxConcurrentPerSession,
		})
	}

	g.activeGlobal = globalNext
	g.activeTenant[tenantID] = tenantNext
	g.activeSession[sessionID] = sessionNext

	released := false
	release := func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		if released {
			return
		}
		released = true

		if g.activeGlobal > 0 {
			g.activeGlobal--
		}
		if g.activeTenant[tenantID] > 1 {
			g.activeTenant[tenantID]--
		} else {
			delete(g.activeTenant, tenantID)
		}
		if g.activeSession[sessionID] > 1 {
			g.activeSession[sessionID]--
		} else {
			delete(g.activeSession, sessionID)
		}
	}

	return release, nil
}

func (g *LimitGuard) Violations() []LimitViolation {
	g.mu.Lock()
	defer g.mu.Unlock()

	out := make([]LimitViolation, len(g.violations))
	copy(out, g.violations)
	return out
}

func (g *LimitGuard) limitViolation(now time.Time, violation LimitViolation) error {
	violation.At = now
	g.violations = append(g.violations, violation)
	return &LimitError{Violation: violation}
}
