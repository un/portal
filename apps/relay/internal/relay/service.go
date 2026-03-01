package relay

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
	"github.com/un/portal/packages/control-backend/mock"
	backendruntime "github.com/un/portal/packages/control-backend/runtime"
)

type LifecycleHooks struct {
	OnStart func(context.Context) error
	OnStop  func(context.Context) error
}

type Service struct {
	config Config
	hooks  LifecycleHooks

	backend       controlbackend.ControlBackend
	authHandshake *AuthHandshake
	sessions      *SessionRegistry
	routes        *RouteTable
	openHandler   *OpenStreamHandler
	streams       *StreamRegistry
	forwarder     *DataForwarder
	warmIdle      *WarmIdleCache
	cleanup       *CleanupScheduler
	observer      *InMemoryObserver
	auditEmitter  *InMemoryAuditEmitter
	tlsReloader   *tlsReloader
	limits        *LimitGuard

	streamMu      sync.Mutex
	activeStreams map[string]*activeRelayStream

	runtimeMu     sync.Mutex
	runtimeCtx    context.Context
	runtimeCancel context.CancelFunc
	backgroundWG  sync.WaitGroup
	revocationMu  sync.Mutex
	revokedTenant map[string]string
	revokeCancel  map[string]context.CancelFunc

	relayServer   *http.Server
	metricsServer *http.Server

	relayListener   net.Listener
	metricsListener net.Listener

	startOnce sync.Once
	stopOnce  sync.Once

	startErr error
	stopErr  error

	auditMu          sync.Mutex
	openStreamAudits []OpenStreamAuditEvent
	denyReasonCounts map[string]int64

	metricsMu            sync.Mutex
	forwardFrameTotal    int64
	forwardPayloadBytes  int64
	forwardCloseTotal    int64
	forwardRequestErrors int64
	sessionEvictionTotal int64
	warmEvictionTotal    int64
	streamEvictionTotal  int64
	reconnectTotal       int64
	tlsReloadErrorsTotal int64
}

type activeRelayStream struct {
	result     OpenStreamResult
	clientConn net.Conn
	serverConn net.Conn
	cancel     context.CancelFunc
	done       chan struct{}
	release    func()
}

func NewService(config Config, hooks LifecycleHooks) (*Service, error) {
	return NewServiceWithDeps(config, hooks, ServiceDeps{})
}

type ServiceDeps struct {
	Backend controlbackend.ControlBackend
}

func NewServiceWithDeps(config Config, hooks LifecycleHooks, deps ServiceDeps) (*Service, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	backend := deps.Backend
	if backend == nil {
		var err error
		backend, err = newControlBackend(config.BackendConfig)
		if err != nil {
			return nil, fmt.Errorf("construct control backend: %w", err)
		}
	}

	tlsReloader, err := newTLSReloader(config)
	if err != nil {
		return nil, fmt.Errorf("load tls configuration: %w", err)
	}

	service := &Service{
		config:  config,
		hooks:   hooks,
		backend: backend,
		sessions: NewSessionRegistry(SessionRegistryConfig{
			HeartbeatTimeout: config.HeartbeatTimeout,
		}),
		routes:           NewRouteTable(),
		streams:          NewStreamRegistry(),
		forwarder:        NewDataForwarder(),
		warmIdle:         NewWarmIdleCache(config.WarmIdleTimeout),
		observer:         NewInMemoryObserver(),
		auditEmitter:     NewInMemoryAuditEmitter(),
		tlsReloader:      tlsReloader,
		limits:           NewLimitGuard(config.Limits),
		activeStreams:    map[string]*activeRelayStream{},
		denyReasonCounts: map[string]int64{},
		revokedTenant:    map[string]string{},
		revokeCancel:     map[string]context.CancelFunc{},
	}
	service.cleanup = NewCleanupScheduler(CleanupSchedulerConfig{
		Interval:           config.CleanupInterval,
		AbandonedStreamTTL: config.AbandonedStreamTT,
	}, service.sessions, service.warmIdle, service.streams)
	service.authHandshake = NewAuthHandshake(service.backend)
	service.openHandler = NewOpenStreamHandler(service.backend, service.sessions, service.routes)
	service.openHandler.SetAuditor(service)

	service.relayServer = &http.Server{
		Handler:           service.relayMux(),
		ReadHeaderTimeout: config.ReadHeaderTimeout,
	}
	service.metricsServer = &http.Server{
		Handler:           service.metricsMux(),
		ReadHeaderTimeout: config.ReadHeaderTimeout,
	}

	return service, nil
}

func newControlBackend(config backendruntime.Config) (controlbackend.ControlBackend, error) {
	return backendruntime.NewBackend(config, backendruntime.FactoryOptions{
		MockFactory: func(config backendruntime.Config) (controlbackend.ControlBackend, error) {
			storage := mock.NewStorage()
			if token := strings.TrimSpace(config.ControlToken); token != "" {
				if err := storage.LoadFixture(mock.Fixture{Identities: []mock.IdentityFixture{{
					Token: token,
					Identity: controlbackend.Identity{
						OrgID:   "org-mock",
						NodeID:  "node-mock-relay",
						Subject: "relay-mock",
					},
				}}}); err != nil {
					return nil, err
				}
			}
			return storage, nil
		},
	})
}

func (s *Service) RecordOpenStreamAudit(event OpenStreamAuditEvent) {
	s.auditMu.Lock()
	s.openStreamAudits = append(s.openStreamAudits, event)
	if event.Outcome == "deny" {
		reason := event.Reason
		if reason == "" {
			reason = "unknown"
		}
		s.denyReasonCounts[reason]++
	}
	s.auditMu.Unlock()

	s.emitAudit("open", event.Outcome, event.Reason, event.SessionID, "", event.TenantID, event.RouteKey)
}

func (s *Service) OpenStreamAudits() []OpenStreamAuditEvent {
	s.auditMu.Lock()
	defer s.auditMu.Unlock()
	out := make([]OpenStreamAuditEvent, len(s.openStreamAudits))
	copy(out, s.openStreamAudits)
	return out
}

func (s *Service) denyMetricsSnapshot() map[string]int64 {
	s.auditMu.Lock()
	defer s.auditMu.Unlock()
	out := make(map[string]int64, len(s.denyReasonCounts))
	for reason, count := range s.denyReasonCounts {
		out[reason] = count
	}
	return out
}

func (s *Service) AuditEvents() []RelayAuditEvent {
	if s.auditEmitter == nil {
		return nil
	}
	return s.auditEmitter.Snapshot()
}

func (s *Service) Run(ctx context.Context) error {
	if err := s.Start(ctx); err != nil {
		return err
	}

	<-ctx.Done()
	return s.Shutdown(context.Background())
}

func (s *Service) Start(ctx context.Context) error {
	s.startOnce.Do(func() {
		relayListener, err := s.listenRelay()
		if err != nil {
			s.startErr = fmt.Errorf("listen relay addr: %w", err)
			return
		}

		metricsListener, err := net.Listen("tcp", s.config.MetricsAddr)
		if err != nil {
			_ = relayListener.Close()
			s.startErr = fmt.Errorf("listen metrics addr: %w", err)
			return
		}

		s.relayListener = relayListener
		s.metricsListener = metricsListener

		if s.hooks.OnStart != nil {
			if err := s.hooks.OnStart(ctx); err != nil {
				_ = relayListener.Close()
				_ = metricsListener.Close()
				s.startErr = fmt.Errorf("start hook: %w", err)
				return
			}
		}

		s.startBackgroundLoops()

		go s.serve(s.relayServer, relayListener)
		go s.serve(s.metricsServer, metricsListener)
	})

	return s.startErr
}

func (s *Service) Shutdown(ctx context.Context) error {
	s.stopOnce.Do(func() {
		shutdownCtx, cancel := context.WithTimeout(ctx, s.config.ShutdownTimeout)
		defer cancel()

		if err := s.metricsServer.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.stopErr = errors.Join(s.stopErr, fmt.Errorf("shutdown metrics server: %w", err))
		}
		if err := s.relayServer.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.stopErr = errors.Join(s.stopErr, fmt.Errorf("shutdown relay server: %w", err))
		}

		s.stopBackgroundLoops()

		if s.hooks.OnStop != nil {
			if err := s.hooks.OnStop(shutdownCtx); err != nil {
				s.stopErr = errors.Join(s.stopErr, fmt.Errorf("stop hook: %w", err))
			}
		}
	})

	return s.stopErr
}

func (s *Service) RelayAddr() string {
	if s.relayListener == nil {
		return ""
	}
	return s.relayListener.Addr().String()
}

func (s *Service) MetricsAddr() string {
	if s.metricsListener == nil {
		return ""
	}
	return s.metricsListener.Addr().String()
}

func (s *Service) relayMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleLivez)
	mux.HandleFunc("/livez", s.handleLivez)
	mux.HandleFunc("/readyz", s.handleReadyz)
	mux.HandleFunc("/v1/relay/open-stream", s.handleOpenStream)
	mux.HandleFunc("/v1/relay/session/open", s.handleSessionOpen)
	mux.HandleFunc("/v1/relay/session/heartbeat", s.handleSessionHeartbeat)
	mux.HandleFunc("/v1/relay/session/list", s.handleSessionList)
	mux.HandleFunc("/v1/relay/stream/data", s.handleStreamData)
	mux.HandleFunc("/v1/relay/stream/close", s.handleStreamClose)
	return mux
}

func (s *Service) metricsMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleLivez)
	mux.HandleFunc("/livez", s.handleLivez)
	mux.HandleFunc("/readyz", s.handleReadyz)
	mux.HandleFunc("/metrics", s.handleMetrics)
	return mux
}

func (s *Service) handleLivez(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Service) handleReadyz(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	ready, message := s.readinessProbeStatus(req.Context())
	if !ready {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(message))
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Service) readinessProbeStatus(ctx context.Context) (bool, string) {
	if s == nil || s.backend == nil {
		return false, "backend unavailable"
	}

	s.runtimeMu.Lock()
	runtimeStarted := s.runtimeCtx != nil
	s.runtimeMu.Unlock()
	if !runtimeStarted {
		return false, "runtime loops not started"
	}

	token := strings.TrimSpace(s.config.BackendConfig.ControlToken)
	if s.config.BackendConfig.Mode == backendruntime.ModeMock && token == "" {
		return true, "ok"
	}

	timeout := s.config.BackendConfig.Timeouts.Health
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	health, err := controlbackend.ProbeHealth(probeCtx, s.backend, token)
	if err != nil {
		return false, redactRelaySensitiveText(err.Error())
	}
	if !health.Healthy {
		return false, "backend health degraded"
	}

	return true, "ok"
}

func (s *Service) serve(server *http.Server, listener net.Listener) {
	err := server.Serve(listener)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return
	}
}

func (s *Service) listenRelay() (net.Listener, error) {
	listener, err := net.Listen("tcp", s.config.BindAddr)
	if err != nil {
		return nil, err
	}
	if s.tlsReloader == nil {
		return listener, nil
	}

	tlsConfig := s.tlsReloader.TLSConfig()
	if tlsConfig == nil {
		_ = listener.Close()
		return nil, fmt.Errorf("tls config unavailable")
	}

	return tls.NewListener(listener, tlsConfig), nil
}

var openLatencyHistogramBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2, 5}

func (s *Service) handleMetrics(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = io.WriteString(w, s.renderMetrics())
}

func (s *Service) renderMetrics() string {
	metrics, _, _, latencies := s.observer.Snapshot()
	denyByReason := s.denyMetricsSnapshot()

	s.metricsMu.Lock()
	forwardFrameTotal := s.forwardFrameTotal
	forwardPayloadBytes := s.forwardPayloadBytes
	forwardCloseTotal := s.forwardCloseTotal
	forwardRequestErrors := s.forwardRequestErrors
	sessionEvictionTotal := s.sessionEvictionTotal
	warmEvictionTotal := s.warmEvictionTotal
	streamEvictionTotal := s.streamEvictionTotal
	reconnectTotal := s.reconnectTotal
	tlsReloadErrorsTotal := s.tlsReloadErrorsTotal
	s.metricsMu.Unlock()

	var builder strings.Builder
	builder.WriteString("# TYPE relay_open_total counter\n")
	fmt.Fprintf(&builder, "relay_open_total %d\n", metrics[MetricOpenTotal])
	builder.WriteString("# TYPE relay_close_total counter\n")
	fmt.Fprintf(&builder, "relay_close_total %d\n", metrics[MetricCloseTotal])
	builder.WriteString("# TYPE relay_error_total counter\n")
	fmt.Fprintf(&builder, "relay_error_total %d\n", metrics[MetricErrorTotal])
	builder.WriteString("# TYPE relay_forward_frames_total counter\n")
	fmt.Fprintf(&builder, "relay_forward_frames_total %d\n", forwardFrameTotal)
	builder.WriteString("# TYPE relay_forward_payload_bytes_total counter\n")
	fmt.Fprintf(&builder, "relay_forward_payload_bytes_total %d\n", forwardPayloadBytes)
	builder.WriteString("# TYPE relay_forward_close_total counter\n")
	fmt.Fprintf(&builder, "relay_forward_close_total %d\n", forwardCloseTotal)
	builder.WriteString("# TYPE relay_forward_request_errors_total counter\n")
	fmt.Fprintf(&builder, "relay_forward_request_errors_total %d\n", forwardRequestErrors)
	builder.WriteString("# TYPE relay_reconnect_total counter\n")
	fmt.Fprintf(&builder, "relay_reconnect_total %d\n", reconnectTotal)
	builder.WriteString("# TYPE relay_cleanup_evicted_sessions_total counter\n")
	fmt.Fprintf(&builder, "relay_cleanup_evicted_sessions_total %d\n", sessionEvictionTotal)
	builder.WriteString("# TYPE relay_cleanup_evicted_warm_entries_total counter\n")
	fmt.Fprintf(&builder, "relay_cleanup_evicted_warm_entries_total %d\n", warmEvictionTotal)
	builder.WriteString("# TYPE relay_cleanup_evicted_streams_total counter\n")
	fmt.Fprintf(&builder, "relay_cleanup_evicted_streams_total %d\n", streamEvictionTotal)
	builder.WriteString("# TYPE relay_tls_reload_errors_total counter\n")
	fmt.Fprintf(&builder, "relay_tls_reload_errors_total %d\n", tlsReloadErrorsTotal)
	builder.WriteString("# TYPE tunnel_policy_deny_total counter\n")

	reasons := make([]string, 0, len(denyByReason))
	for reason := range denyByReason {
		reasons = append(reasons, reason)
	}
	sort.Strings(reasons)
	for _, reason := range reasons {
		fmt.Fprintf(&builder, "tunnel_policy_deny_total{reason=\"%s\"} %d\n", promLabelEscape(reason), denyByReason[reason])
	}

	builder.WriteString("# TYPE relay_open_latency_seconds histogram\n")
	latencySeconds := make([]float64, 0, len(latencies))
	for _, latency := range latencies {
		latencySeconds = append(latencySeconds, latency.Seconds())
	}
	sort.Float64s(latencySeconds)

	cumulative := 0
	for _, bound := range openLatencyHistogramBuckets {
		for cumulative < len(latencySeconds) && latencySeconds[cumulative] <= bound {
			cumulative++
		}
		fmt.Fprintf(&builder, "relay_open_latency_seconds_bucket{le=\"%.3f\"} %d\n", bound, cumulative)
	}
	fmt.Fprintf(&builder, "relay_open_latency_seconds_bucket{le=\"+Inf\"} %d\n", len(latencySeconds))

	var sum float64
	for _, seconds := range latencySeconds {
		sum += seconds
	}
	fmt.Fprintf(&builder, "relay_open_latency_seconds_sum %.6f\n", sum)
	fmt.Fprintf(&builder, "relay_open_latency_seconds_count %d\n", len(latencySeconds))

	return builder.String()
}

func promLabelEscape(value string) string {
	value = strings.ReplaceAll(value, "\\", "\\\\")
	value = strings.ReplaceAll(value, "\"", "\\\"")
	return value
}

func (s *Service) emitAudit(action, outcome, reason, sessionID, streamID, tenantID string, routeKey controlbackend.RouteKey) {
	if s.auditEmitter == nil {
		return
	}
	if outcome == "" {
		outcome = "info"
	}
	normalizedReason := normalizeRelayAuditReason(reason)
	topic := action
	if strings.Contains(normalizedReason, ".") {
		topic = normalizedReason
	}

	ctx := TenantSafeContext(tenantID, routeKey)
	s.auditEmitter.Emit(RelayAuditEvent{
		SchemaVersion: "audit.event.v1",
		Component:     "relay",
		Topic:         topic,
		Action:        action,
		Outcome:       outcome,
		Reason:        normalizedReason,
		SessionID:     sessionID,
		StreamID:      streamID,
		TenantHash:    ctx["tenant_hash"],
		NetworkID:     ctx["network_id"],
		NodeID:        ctx["node_id"],
		RemotePort:    ctx["remote_port"],
	})
}

func auditReasonFromError(err error) string {
	if err == nil {
		return "none"
	}

	var backendErr *controlbackend.BackendError
	if errors.As(err, &backendErr) {
		if backendErr.Code != "" {
			return strings.ToLower(string(backendErr.Code))
		}
	}

	switch {
	case errors.Is(err, ErrOpenInvalidDirection):
		return "invalid_direction"
	case errors.Is(err, ErrOpenSessionNotFound):
		return "session_not_found"
	case errors.Is(err, ErrOpenRouteNotFound):
		return "route_not_found"
	case errors.Is(err, ErrOpenTargetNotFound):
		return "target_session_not_found"
	case errors.Is(err, ErrOpenTenantMismatch):
		return "route_tenant_mismatch"
	default:
		return "error"
	}
}

type sessionOpenRequestJSON struct {
	RequestedOrgID  string `json:"requested_org_id"`
	RequestedNodeID string `json:"requested_node_id"`
	LeaseTTLSeconds int64  `json:"lease_ttl_seconds"`
}

type sessionOpenResponseJSON struct {
	SessionID       string `json:"session_id"`
	TenantID        string `json:"tenant_id"`
	NodeID          string `json:"node_id"`
	Subject         string `json:"subject"`
	AuthenticatedAt string `json:"authenticated_at"`
	LeaseExpiresAt  string `json:"lease_expires_at"`
}

type sessionHeartbeatRequestJSON struct {
	SessionID       string `json:"session_id"`
	LeaseTTLSeconds int64  `json:"lease_ttl_seconds"`
}

type sessionHeartbeatResponseJSON struct {
	SessionID       string `json:"session_id"`
	LastHeartbeatAt string `json:"last_heartbeat_at"`
	LeaseExpiresAt  string `json:"lease_expires_at"`
}

type sessionListResponseJSON struct {
	Sessions []sessionListItemJSON `json:"sessions"`
}

type sessionListItemJSON struct {
	SessionID       string `json:"session_id"`
	TenantID        string `json:"tenant_id"`
	NodeID          string `json:"node_id"`
	Subject         string `json:"subject"`
	ConnectedAt     string `json:"connected_at"`
	LastHeartbeatAt string `json:"last_heartbeat_at"`
	LeaseExpiresAt  string `json:"lease_expires_at"`
}

func (s *Service) startBackgroundLoops() {
	s.runtimeMu.Lock()
	defer s.runtimeMu.Unlock()
	if s.runtimeCancel != nil {
		return
	}

	runtimeCtx, runtimeCancel := context.WithCancel(context.Background())
	s.runtimeCtx = runtimeCtx
	s.runtimeCancel = runtimeCancel

	s.backgroundWG.Add(1)
	go func() {
		defer s.backgroundWG.Done()
		s.runSessionMaintenance(runtimeCtx)
	}()

	if s.tlsReloader != nil {
		s.backgroundWG.Add(1)
		go func() {
			defer s.backgroundWG.Done()
			s.runTLSReload(runtimeCtx)
		}()
	}
}

func (s *Service) stopBackgroundLoops() {
	s.stopRevocationSubscriptions()

	s.runtimeMu.Lock()
	cancel := s.runtimeCancel
	s.runtimeCancel = nil
	s.runtimeCtx = nil
	s.runtimeMu.Unlock()

	if cancel != nil {
		cancel()
	}
	s.backgroundWG.Wait()
}

func (s *Service) runSessionMaintenance(ctx context.Context) {
	ticker := time.NewTicker(s.config.CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			stats := s.cleanup.Sweep()
			if stats.EvictedSessions == 0 && stats.EvictedWarmEntries == 0 && stats.EvictedStreams == 0 {
				continue
			}
			s.metricsMu.Lock()
			s.sessionEvictionTotal += int64(stats.EvictedSessions)
			s.warmEvictionTotal += int64(stats.EvictedWarmEntries)
			s.streamEvictionTotal += int64(stats.EvictedStreams)
			s.metricsMu.Unlock()

			for _, sessionID := range stats.EvictedSessionIDs {
				s.closeStreamsForSession(sessionID)
			}
		}
	}
}

func (s *Service) runTLSReload(ctx context.Context) {
	ticker := time.NewTicker(s.config.TLSReloadInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.tlsReloader.Reload(); err != nil {
				s.metricsMu.Lock()
				s.tlsReloadErrorsTotal++
				s.metricsMu.Unlock()
				s.observer.RecordError("", controlbackend.RouteKey{}, err)
			}
		}
	}
}

func (s *Service) ensureRevocationSubscription(tenantID string) {
	tenantID = strings.TrimSpace(strings.ToLower(tenantID))
	if tenantID == "" {
		return
	}

	s.revocationMu.Lock()
	if _, exists := s.revokeCancel[tenantID]; exists {
		s.revocationMu.Unlock()
		return
	}

	s.runtimeMu.Lock()
	parentCtx := s.runtimeCtx
	s.runtimeMu.Unlock()
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	subscribeCtx, cancel := context.WithCancel(parentCtx)
	s.revokeCancel[tenantID] = cancel
	s.revocationMu.Unlock()

	stream, err := s.backend.Subscribe(subscribeCtx, controlbackend.SubscriptionScope{OrgID: tenantID})
	if err != nil {
		cancel()
		s.revocationMu.Lock()
		delete(s.revokeCancel, tenantID)
		s.revocationMu.Unlock()
		s.observer.RecordError(tenantID, controlbackend.RouteKey{OrgID: tenantID}, err)
		return
	}

	s.backgroundWG.Add(1)
	go func() {
		defer s.backgroundWG.Done()
		for {
			select {
			case <-subscribeCtx.Done():
				return
			case event, ok := <-stream:
				if !ok {
					return
				}
				if !isRevokeTopic(event.Topic) {
					continue
				}
				s.revocationMu.Lock()
				s.revokedTenant[tenantID] = event.Topic
				s.revocationMu.Unlock()
				s.emitAudit("revoke", "allow", event.Topic, "", "", tenantID, controlbackend.RouteKey{OrgID: tenantID})
			}
		}
	}()
}

func (s *Service) stopRevocationSubscriptions() {
	s.revocationMu.Lock()
	cancels := make([]context.CancelFunc, 0, len(s.revokeCancel))
	for tenantID, cancel := range s.revokeCancel {
		cancels = append(cancels, cancel)
		delete(s.revokeCancel, tenantID)
	}
	s.revocationMu.Unlock()

	for _, cancel := range cancels {
		cancel()
	}
}

func (s *Service) revocationReason(tenantID string) (string, bool) {
	s.revocationMu.Lock()
	defer s.revocationMu.Unlock()
	reason, ok := s.revokedTenant[strings.ToLower(strings.TrimSpace(tenantID))]
	return reason, ok
}

func isRevokeTopic(topic string) bool {
	topic = strings.TrimSpace(strings.ToLower(topic))
	return topic == "token.revoke" || topic == "policy.change"
}

func (s *Service) closeStreamsForSession(sessionID string) {
	s.streamMu.Lock()
	streamIDs := make([]string, 0)
	for streamID, stream := range s.activeStreams {
		if stream.result.FromSessionID == sessionID || stream.result.ToSessionID == sessionID {
			streamIDs = append(streamIDs, streamID)
		}
	}
	s.streamMu.Unlock()

	for _, streamID := range streamIDs {
		s.streamMu.Lock()
		stream, ok := s.activeStreams[streamID]
		s.streamMu.Unlock()
		if !ok {
			continue
		}
		s.emitAudit("revoke", "allow", "session_evicted", sessionID, streamID, stream.result.RequesterTenant, stream.result.ResolvedRoute.Key)
		_ = s.closeActiveStream(streamID, stream, "session_evicted")
	}
}

func (s *Service) handleSessionOpen(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()
	var body sessionOpenRequestJSON
	if err := decoder.Decode(&body); err != nil {
		writeBackendError(w, http.StatusBadRequest, controlbackend.NewBackendError("relay.sessionOpen", controlbackend.ErrorUnknown, "invalid request body", err), nil)
		return
	}

	token, err := bearerToken(req.Header.Get("Authorization"))
	if err != nil {
		s.emitAudit("session_open", "deny", auditReasonFromError(err), "", "", "", controlbackend.RouteKey{})
		writeBackendError(w, http.StatusUnauthorized, controlbackend.WrapError("relay.sessionOpen", err), nil)
		return
	}

	authSession, err := s.authHandshake.Authenticate(req.Context(), AuthRequest{
		Token:           token,
		RequestedOrgID:  body.RequestedOrgID,
		RequestedNodeID: body.RequestedNodeID,
	})
	if err != nil {
		wrapped := controlbackend.WrapError("relay.sessionOpen", err)
		status := http.StatusUnauthorized
		if errors.Is(err, ErrTenantScopeMismatch) || errors.Is(err, ErrNodeScopeMismatch) {
			status = http.StatusForbidden
		}
		s.emitAudit("session_open", "deny", auditReasonFromError(wrapped), "", "", "", controlbackend.RouteKey{})
		writeBackendError(w, status, wrapped, nil)
		return
	}

	if s.hasSessionForIdentity(authSession.Identity) {
		s.metricsMu.Lock()
		s.reconnectTotal++
		s.metricsMu.Unlock()
	}

	leaseTTL := s.config.SessionLeaseTTL
	if body.LeaseTTLSeconds > 0 {
		leaseTTL = time.Duration(body.LeaseTTLSeconds) * time.Second
	}
	session := s.sessions.Add(authSession, leaseTTL)
	s.ensureRevocationSubscription(session.TenantID)
	s.emitAudit("session_open", "allow", "authenticated", session.SessionID, "", session.TenantID, controlbackend.RouteKey{OrgID: session.TenantID})

	writeJSON(w, http.StatusOK, sessionOpenResponseJSON{
		SessionID:       session.SessionID,
		TenantID:        session.TenantID,
		NodeID:          session.Identity.NodeID,
		Subject:         session.Identity.Subject,
		AuthenticatedAt: authSession.AuthenticatedAt.Format(time.RFC3339Nano),
		LeaseExpiresAt:  session.LeaseExpiresAt.Format(time.RFC3339Nano),
	})
}

func (s *Service) handleSessionHeartbeat(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()
	var body sessionHeartbeatRequestJSON
	if err := decoder.Decode(&body); err != nil {
		writeBackendError(w, http.StatusBadRequest, controlbackend.NewBackendError("relay.sessionHeartbeat", controlbackend.ErrorUnknown, "invalid request body", err), nil)
		return
	}

	if err := s.authorizeOpenRequest(req.Context(), req.Header.Get("Authorization"), body.SessionID); err != nil {
		status := http.StatusUnauthorized
		wrapped := controlbackend.WrapError("relay.sessionHeartbeat", err)
		if wrapped.Code == controlbackend.ErrorPolicyDenied {
			status = http.StatusForbidden
		}
		writeBackendError(w, status, wrapped, nil)
		return
	}

	leaseTTL := time.Duration(body.LeaseTTLSeconds) * time.Second
	if body.LeaseTTLSeconds <= 0 {
		leaseTTL = s.config.SessionLeaseTTL
	}
	if err := s.sessions.Touch(body.SessionID, leaseTTL); err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			writeBackendError(w, http.StatusNotFound, controlbackend.NewBackendError("relay.sessionHeartbeat", controlbackend.ErrorRouteNotFound, "session not found", err), nil)
			return
		}
		writeBackendError(w, http.StatusBadGateway, controlbackend.NewBackendError("relay.sessionHeartbeat", controlbackend.ErrorUnavailable, "touch session failed", err), nil)
		return
	}

	session, _ := s.sessions.Get(body.SessionID)
	writeJSON(w, http.StatusOK, sessionHeartbeatResponseJSON{
		SessionID:       session.SessionID,
		LastHeartbeatAt: session.LastHeartbeatAt.Format(time.RFC3339Nano),
		LeaseExpiresAt:  session.LeaseExpiresAt.Format(time.RFC3339Nano),
	})
}

func (s *Service) handleSessionList(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	token, err := bearerToken(req.Header.Get("Authorization"))
	if err != nil {
		writeBackendError(w, http.StatusUnauthorized, controlbackend.WrapError("relay.sessionList", err), nil)
		return
	}
	identity, err := s.backend.ValidateSession(req.Context(), token)
	if err != nil {
		writeBackendError(w, http.StatusUnauthorized, controlbackend.WrapError("relay.sessionList", err), nil)
		return
	}

	sessions := s.sessions.List()
	items := make([]sessionListItemJSON, 0, len(sessions))
	for _, session := range sessions {
		if session.TenantID != identity.OrgID {
			continue
		}
		items = append(items, sessionListItemJSON{
			SessionID:       session.SessionID,
			TenantID:        session.TenantID,
			NodeID:          session.Identity.NodeID,
			Subject:         session.Identity.Subject,
			ConnectedAt:     session.ConnectedAt.Format(time.RFC3339Nano),
			LastHeartbeatAt: session.LastHeartbeatAt.Format(time.RFC3339Nano),
			LeaseExpiresAt:  session.LeaseExpiresAt.Format(time.RFC3339Nano),
		})
	}

	writeJSON(w, http.StatusOK, sessionListResponseJSON{Sessions: items})
}

func (s *Service) hasSessionForIdentity(identity controlbackend.Identity) bool {
	sessions := s.sessions.List()
	for _, session := range sessions {
		if session.Identity.OrgID == identity.OrgID && session.Identity.NodeID == identity.NodeID && session.Identity.Subject == identity.Subject {
			return true
		}
	}
	return false
}

type routeKeyJSON struct {
	OrgID        string `json:"org_id"`
	NetworkID    string `json:"network_id"`
	ServerNodeID string `json:"server_node_id"`
	RemotePort   uint16 `json:"remote_port"`
}

type openStreamRequestJSON struct {
	SessionID string       `json:"session_id"`
	RouteKey  routeKeyJSON `json:"route_key"`
	Direction string       `json:"direction"`
}

type openStreamResponseJSON struct {
	StreamID      string       `json:"stream_id"`
	FromSessionID string       `json:"from_session_id"`
	ToSessionID   string       `json:"to_session_id"`
	RouteKey      routeKeyJSON `json:"route_key"`
	Direction     string       `json:"direction"`
	OpenedAt      string       `json:"opened_at"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    controlbackend.ErrorCode     `json:"code"`
	Message string                       `json:"message"`
	Retry   controlbackend.RetryCategory `json:"retry"`
	Op      string                       `json:"op"`
	Details map[string]string            `json:"details,omitempty"`
}

func (s *Service) handleOpenStream(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()
	var body openStreamRequestJSON
	if err := decoder.Decode(&body); err != nil {
		writeBackendError(w, http.StatusBadRequest, controlbackend.NewBackendError("relay.openStream", controlbackend.ErrorUnknown, "invalid request body", err), nil)
		return
	}

	if err := s.authorizeOpenRequest(req.Context(), req.Header.Get("Authorization"), body.SessionID); err != nil {
		status := http.StatusUnauthorized
		var backendErr *controlbackend.BackendError
		if errors.As(err, &backendErr) && backendErr.Code == controlbackend.ErrorPolicyDenied {
			status = http.StatusForbidden
		}
		s.emitAudit("open", "deny", auditReasonFromError(err), body.SessionID, "", "", controlbackend.RouteKey{
			OrgID:        body.RouteKey.OrgID,
			NetworkID:    body.RouteKey.NetworkID,
			ServerNodeID: body.RouteKey.ServerNodeID,
			RemotePort:   body.RouteKey.RemotePort,
		})
		writeBackendError(w, status, controlbackend.WrapError("relay.openStream", err), nil)
		return
	}

	if session, ok := s.sessions.Get(body.SessionID); ok {
		if reason, revoked := s.revocationReason(session.TenantID); revoked {
			deny := controlbackend.NewBackendError("relay.openStream", controlbackend.ErrorPolicyDenied, "tenant revoked", nil)
			s.emitAudit("open", "deny", reason, body.SessionID, "", session.TenantID, controlbackend.RouteKey{
				OrgID:        body.RouteKey.OrgID,
				NetworkID:    body.RouteKey.NetworkID,
				ServerNodeID: body.RouteKey.ServerNodeID,
				RemotePort:   body.RouteKey.RemotePort,
			})
			s.observer.RecordError(session.TenantID, controlbackend.RouteKey{OrgID: body.RouteKey.OrgID, NetworkID: body.RouteKey.NetworkID, ServerNodeID: body.RouteKey.ServerNodeID, RemotePort: body.RouteKey.RemotePort}, deny)
			writeBackendError(w, http.StatusForbidden, deny, nil)
			return
		}
	}

	openRequest := OpenStreamRequest{
		SessionID: body.SessionID,
		RouteKey: controlbackend.RouteKey{
			OrgID:        body.RouteKey.OrgID,
			NetworkID:    body.RouteKey.NetworkID,
			ServerNodeID: body.RouteKey.ServerNodeID,
			RemotePort:   body.RouteKey.RemotePort,
		},
		Direction: StreamDirection(body.Direction),
	}
	openStartedAt := time.Now()

	result, err := s.openHandler.Open(req.Context(), openRequest)
	if err != nil && errors.Is(err, ErrOpenRouteNotFound) {
		if warmEntry, ok, warmErr := s.warmIdle.Acquire(openRequest.RouteKey); warmErr == nil && ok {
			if requester, requesterOK := s.sessions.Get(openRequest.SessionID); requesterOK {
				if target, targetOK := s.sessions.Get(warmEntry.SessionID); targetOK && target.TenantID == requester.TenantID {
					_ = s.routes.Upsert(RouteEntry{
						Key:       openRequest.RouteKey,
						TenantID:  requester.TenantID,
						SessionID: target.SessionID,
						TargetID:  "warm-idle",
					})
					result, err = s.openHandler.Open(req.Context(), openRequest)
				}
			}
		}
	}
	if err != nil {
		status := http.StatusBadRequest
		wrapped := controlbackend.WrapError("relay.openStream", err)
		switch {
		case errors.Is(err, ErrOpenRouteNotFound), wrapped.Code == controlbackend.ErrorRouteNotFound:
			status = http.StatusNotFound
		case wrapped.Code == controlbackend.ErrorPolicyDenied:
			status = http.StatusForbidden
		case wrapped.Code == controlbackend.ErrorRateLimited:
			status = http.StatusTooManyRequests
		case errors.Is(err, ErrOpenSessionNotFound):
			status = http.StatusUnauthorized
		}
		tenantID := ""
		if session, ok := s.sessions.Get(body.SessionID); ok {
			tenantID = session.TenantID
		}
		s.emitAudit("open", "deny", auditReasonFromError(wrapped), body.SessionID, "", tenantID, openRequest.RouteKey)
		s.observer.RecordError(tenantID, openRequest.RouteKey, wrapped)
		writeBackendError(w, status, wrapped, nil)
		return
	}

	_, _ = s.warmIdle.Put(result.ResolvedRoute.Key, result.ToSessionID)

	requesterSession, ok := s.sessions.Get(result.FromSessionID)
	if !ok {
		writeBackendError(w, http.StatusUnauthorized, controlbackend.NewBackendError("relay.openStream", controlbackend.ErrorAuthInvalidToken, "requester session expired", nil), nil)
		return
	}
	releaseLimit, limitErr := s.limits.TryAcquire(requesterSession.Identity.Subject, requesterSession.TenantID, requesterSession.SessionID)
	if limitErr != nil {
		wrapped := controlbackend.NewBackendError("relay.openStream", controlbackend.ErrorRateLimited, "stream limit exceeded", limitErr)
		s.emitAudit("open", "deny", "rate_limited", result.FromSessionID, result.StreamID, result.RequesterTenant, result.ResolvedRoute.Key)
		s.observer.RecordError(result.RequesterTenant, result.ResolvedRoute.Key, wrapped)
		writeBackendError(w, http.StatusTooManyRequests, wrapped, nil)
		return
	}

	if err := s.startStreamForwarder(result, releaseLimit); err != nil {
		releaseLimit()
		s.emitAudit("open", "deny", "forward_start_failed", result.FromSessionID, result.StreamID, result.RequesterTenant, result.ResolvedRoute.Key)
		s.observer.RecordError(result.RequesterTenant, result.ResolvedRoute.Key, err)
		writeBackendError(w, http.StatusInternalServerError, controlbackend.NewBackendError("relay.openStream", controlbackend.ErrorUnavailable, "start stream forwarding failed", err), nil)
		return
	}

	s.observer.RecordOpen(result.RequesterTenant, result.StreamID, result.ResolvedRoute.Key)
	s.observer.RecordLatency("open_latency", time.Since(openStartedAt), result.RequesterTenant, result.ResolvedRoute.Key)

	writeJSON(w, http.StatusOK, openStreamResponseJSON{
		StreamID:      result.StreamID,
		FromSessionID: result.FromSessionID,
		ToSessionID:   result.ToSessionID,
		RouteKey: routeKeyJSON{
			OrgID:        result.ResolvedRoute.Key.OrgID,
			NetworkID:    result.ResolvedRoute.Key.NetworkID,
			ServerNodeID: result.ResolvedRoute.Key.ServerNodeID,
			RemotePort:   result.ResolvedRoute.Key.RemotePort,
		},
		Direction: string(result.Direction),
		OpenedAt:  result.OpenedAt.Format(time.RFC3339Nano),
	})
}

type streamDataRequestJSON struct {
	SessionID   string `json:"session_id"`
	StreamID    string `json:"stream_id"`
	Direction   string `json:"direction"`
	PayloadBase string `json:"payload_base64"`
	EndOfStream bool   `json:"end_of_stream"`
}

type streamDataResponseJSON struct {
	StreamID       string `json:"stream_id"`
	Direction      string `json:"direction"`
	PayloadBase    string `json:"payload_base64"`
	ForwardedBytes int    `json:"forwarded_bytes"`
	EndOfStream    bool   `json:"end_of_stream"`
}

type streamCloseRequestJSON struct {
	SessionID string `json:"session_id"`
	StreamID  string `json:"stream_id"`
	Reason    string `json:"reason"`
}

type streamCloseResponseJSON struct {
	StreamID string `json:"stream_id"`
	Closed   bool   `json:"closed"`
	Reason   string `json:"reason"`
}

func (s *Service) handleStreamData(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()
	var body streamDataRequestJSON
	if err := decoder.Decode(&body); err != nil {
		s.recordForwardError()
		writeBackendError(w, http.StatusBadRequest, controlbackend.NewBackendError("relay.streamData", controlbackend.ErrorUnknown, "invalid request body", err), nil)
		return
	}

	stream, err := s.requireAuthorizedStream(req.Context(), req.Header.Get("Authorization"), body.StreamID, body.SessionID)
	if err != nil {
		s.recordForwardError()
		status := http.StatusUnauthorized
		wrapped := controlbackend.WrapError("relay.streamData", err)
		if wrapped.Code == controlbackend.ErrorPolicyDenied {
			status = http.StatusForbidden
		}
		writeBackendError(w, status, wrapped, nil)
		return
	}

	payload, err := base64.StdEncoding.DecodeString(strings.TrimSpace(body.PayloadBase))
	if err != nil {
		s.recordForwardError()
		writeBackendError(w, http.StatusBadRequest, controlbackend.NewBackendError("relay.streamData", controlbackend.ErrorUnknown, "payload_base64 must be valid base64", err), nil)
		return
	}

	writeConn, readConn, ok := stream.streamConns(StreamDirection(body.Direction))
	if !ok {
		s.recordForwardError()
		writeBackendError(w, http.StatusBadRequest, controlbackend.NewBackendError("relay.streamData", controlbackend.ErrorUnknown, "direction must be client_to_server or server_to_client", nil), nil)
		return
	}

	forwarded := make([]byte, len(payload))
	readErrCh := make(chan error, 1)
	go func() {
		_, readErr := io.ReadFull(readConn, forwarded)
		readErrCh <- readErr
	}()

	if len(payload) > 0 {
		if _, err := writeConn.Write(payload); err != nil {
			s.recordForwardError()
			s.observer.RecordError(stream.result.RequesterTenant, stream.result.ResolvedRoute.Key, err)
			writeBackendError(w, http.StatusBadGateway, controlbackend.NewBackendError("relay.streamData", controlbackend.ErrorUnavailable, "write payload failed", err), nil)
			return
		}
	}

	if body.EndOfStream {
		if err := halfCloseConn(writeConn); err != nil {
			s.recordForwardError()
			s.observer.RecordError(stream.result.RequesterTenant, stream.result.ResolvedRoute.Key, err)
			writeBackendError(w, http.StatusBadGateway, controlbackend.NewBackendError("relay.streamData", controlbackend.ErrorUnavailable, "half-close stream failed", err), nil)
			return
		}
	}

	if len(payload) > 0 {
		select {
		case readErr := <-readErrCh:
			if readErr != nil {
				s.recordForwardError()
				s.observer.RecordError(stream.result.RequesterTenant, stream.result.ResolvedRoute.Key, readErr)
				writeBackendError(w, http.StatusBadGateway, controlbackend.NewBackendError("relay.streamData", controlbackend.ErrorUnavailable, "read forwarded payload failed", readErr), nil)
				return
			}
		case <-time.After(2 * time.Second):
			s.recordForwardError()
			s.observer.RecordError(stream.result.RequesterTenant, stream.result.ResolvedRoute.Key, controlbackend.NewBackendError("relay.streamData", controlbackend.ErrorTimeout, "forwarding timeout", nil))
			writeBackendError(w, http.StatusGatewayTimeout, controlbackend.NewBackendError("relay.streamData", controlbackend.ErrorTimeout, "forwarding timeout", nil), nil)
			return
		}
	}

	s.streams.Touch(body.StreamID)
	s.recordForwardFrame(len(payload))

	writeJSON(w, http.StatusOK, streamDataResponseJSON{
		StreamID:       body.StreamID,
		Direction:      body.Direction,
		PayloadBase:    base64.StdEncoding.EncodeToString(forwarded),
		ForwardedBytes: len(payload),
		EndOfStream:    body.EndOfStream,
	})
}

func (s *Service) handleStreamClose(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()
	var body streamCloseRequestJSON
	if err := decoder.Decode(&body); err != nil {
		writeBackendError(w, http.StatusBadRequest, controlbackend.NewBackendError("relay.streamClose", controlbackend.ErrorUnknown, "invalid request body", err), nil)
		return
	}

	stream, err := s.requireAuthorizedStream(req.Context(), req.Header.Get("Authorization"), body.StreamID, body.SessionID)
	if err != nil {
		status := http.StatusUnauthorized
		wrapped := controlbackend.WrapError("relay.streamClose", err)
		if wrapped.Code == controlbackend.ErrorPolicyDenied {
			status = http.StatusForbidden
		}
		writeBackendError(w, status, wrapped, nil)
		return
	}

	if err := s.closeActiveStream(body.StreamID, stream, body.Reason); err != nil {
		s.observer.RecordError(stream.result.RequesterTenant, stream.result.ResolvedRoute.Key, err)
		writeBackendError(w, http.StatusBadGateway, controlbackend.NewBackendError("relay.streamClose", controlbackend.ErrorUnavailable, "close stream failed", err), nil)
		return
	}

	writeJSON(w, http.StatusOK, streamCloseResponseJSON{StreamID: body.StreamID, Closed: true, Reason: body.Reason})
}

func (s *Service) startStreamForwarder(result OpenStreamResult, releaseLimit func()) error {
	clientConn, relayLeft := net.Pipe()
	serverConn, relayRight := net.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func(routeKey controlbackend.RouteKey, tenantID string) {
		err := s.forwarder.Forward(ctx, relayLeft, relayRight)
		if err != nil && !errors.Is(err, context.Canceled) {
			s.recordForwardError()
		}
		s.streams.MarkAbandoned(result.StreamID)
		_ = relayLeft.Close()
		_ = relayRight.Close()
		close(done)
	}(result.ResolvedRoute.Key, result.RequesterTenant)

	s.streamMu.Lock()
	if _, exists := s.activeStreams[result.StreamID]; exists {
		s.streamMu.Unlock()
		cancel()
		_ = clientConn.Close()
		_ = serverConn.Close()
		return fmt.Errorf("stream %s already active", result.StreamID)
	}
	s.activeStreams[result.StreamID] = &activeRelayStream{
		result:     result,
		clientConn: clientConn,
		serverConn: serverConn,
		cancel:     cancel,
		done:       done,
		release:    releaseLimit,
	}
	s.streamMu.Unlock()

	s.streams.Add(result.StreamID, result.FromSessionID)
	return nil
}

func (s *Service) requireAuthorizedStream(ctx context.Context, authHeader, streamID, sessionID string) (*activeRelayStream, error) {
	if err := s.authorizeOpenRequest(ctx, authHeader, sessionID); err != nil {
		return nil, err
	}

	s.streamMu.Lock()
	defer s.streamMu.Unlock()

	stream, ok := s.activeStreams[streamID]
	if !ok {
		return nil, controlbackend.NewBackendError("relay.stream", controlbackend.ErrorRouteNotFound, "stream not found", nil)
	}
	if stream.result.FromSessionID != sessionID {
		return nil, controlbackend.NewBackendError("relay.stream", controlbackend.ErrorPolicyDenied, "stream session mismatch", nil)
	}

	return stream, nil
}

func (s *Service) closeActiveStream(streamID string, stream *activeRelayStream, reason string) error {
	if reason == "" {
		reason = "normal"
	}

	stream.cancel()
	err := DrainUntil(context.Background(), stream.done, 500*time.Millisecond, StreamTerminator{Left: stream.clientConn, Right: stream.serverConn})
	if err != nil && !errors.Is(err, ErrDrainDeadlineExceeded) {
		return err
	}

	s.streams.MarkClosed(streamID)
	s.emitAudit("close", "allow", reason, stream.result.FromSessionID, streamID, stream.result.RequesterTenant, stream.result.ResolvedRoute.Key)
	s.observer.RecordClose(stream.result.RequesterTenant, streamID, stream.result.ResolvedRoute.Key)
	s.recordForwardClose()

	s.streamMu.Lock()
	delete(s.activeStreams, streamID)
	s.streamMu.Unlock()
	if stream.release != nil {
		stream.release()
	}

	return nil
}

func (s *Service) recordForwardFrame(bytes int) {
	s.metricsMu.Lock()
	s.forwardFrameTotal++
	s.forwardPayloadBytes += int64(bytes)
	s.metricsMu.Unlock()
}

func (s *Service) recordForwardClose() {
	s.metricsMu.Lock()
	s.forwardCloseTotal++
	s.metricsMu.Unlock()
}

func (s *Service) recordForwardError() {
	s.metricsMu.Lock()
	s.forwardRequestErrors++
	s.metricsMu.Unlock()
}

func (s *activeRelayStream) streamConns(direction StreamDirection) (net.Conn, net.Conn, bool) {
	switch direction {
	case StreamDirectionClientToServer:
		return s.clientConn, s.serverConn, true
	case StreamDirectionServerToClient:
		return s.serverConn, s.clientConn, true
	default:
		return nil, nil, false
	}
}

func halfCloseConn(conn net.Conn) error {
	type closeWriterConn interface {
		CloseWrite() error
	}
	if closer, ok := conn.(closeWriterConn); ok {
		return closer.CloseWrite()
	}
	return conn.Close()
}

func (s *Service) authorizeOpenRequest(ctx context.Context, authHeader string, sessionID string) error {
	token, err := bearerToken(authHeader)
	if err != nil {
		return err
	}

	identity, err := s.backend.ValidateSession(ctx, token)
	if err != nil {
		return err
	}

	session, ok := s.sessions.Get(sessionID)
	if !ok {
		return ErrOpenSessionNotFound
	}

	if identity.OrgID != session.Identity.OrgID || identity.NodeID != session.Identity.NodeID || identity.Subject != session.Identity.Subject {
		return controlbackend.NewBackendError("relay.openStream", controlbackend.ErrorPolicyDenied, "session identity mismatch", nil)
	}

	return nil
}

func bearerToken(authHeader string) (string, error) {
	authHeader = strings.TrimSpace(authHeader)
	if authHeader == "" {
		return "", controlbackend.NewBackendError("relay.auth", controlbackend.ErrorAuthInvalidToken, "authorization bearer token is required", nil)
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(strings.TrimSpace(parts[0]), "bearer") {
		return "", controlbackend.NewBackendError("relay.auth", controlbackend.ErrorAuthInvalidToken, "authorization header must be bearer token", nil)
	}

	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", controlbackend.NewBackendError("relay.auth", controlbackend.ErrorAuthInvalidToken, "authorization bearer token is required", nil)
	}
	return token, nil
}

func writeBackendError(w http.ResponseWriter, status int, backendErr *controlbackend.BackendError, details map[string]string) {
	if backendErr == nil {
		backendErr = controlbackend.NewBackendError("relay", controlbackend.ErrorUnknown, "unexpected relay error", nil)
	}

	writeJSON(w, status, errorEnvelope{Error: errorBody{
		Code:    backendErr.Code,
		Message: backendErr.Message,
		Retry:   backendErr.Retry,
		Op:      backendErr.Op,
		Details: details,
	}})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
