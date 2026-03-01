package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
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

	service := &Service{
		config:  config,
		hooks:   hooks,
		backend: backend,
		sessions: NewSessionRegistry(SessionRegistryConfig{
			HeartbeatTimeout: 30 * time.Second,
		}),
		routes: NewRouteTable(),
	}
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
	s.auditMu.Unlock()
}

func (s *Service) OpenStreamAudits() []OpenStreamAuditEvent {
	s.auditMu.Lock()
	defer s.auditMu.Unlock()
	out := make([]OpenStreamAuditEvent, len(s.openStreamAudits))
	copy(out, s.openStreamAudits)
	return out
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
		relayListener, err := net.Listen("tcp", s.config.BindAddr)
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
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/v1/relay/open-stream", s.handleOpenStream)
	return mux
}

func (s *Service) metricsMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}

func (s *Service) serve(server *http.Server, listener net.Listener) {
	err := server.Serve(listener)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return
	}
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
		writeBackendError(w, status, controlbackend.WrapError("relay.openStream", err), nil)
		return
	}

	result, err := s.openHandler.Open(req.Context(), OpenStreamRequest{
		SessionID: body.SessionID,
		RouteKey: controlbackend.RouteKey{
			OrgID:        body.RouteKey.OrgID,
			NetworkID:    body.RouteKey.NetworkID,
			ServerNodeID: body.RouteKey.ServerNodeID,
			RemotePort:   body.RouteKey.RemotePort,
		},
		Direction: StreamDirection(body.Direction),
	})
	if err != nil {
		status := http.StatusBadRequest
		wrapped := controlbackend.WrapError("relay.openStream", err)
		switch {
		case errors.Is(err, ErrOpenRouteNotFound), wrapped.Code == controlbackend.ErrorRouteNotFound:
			status = http.StatusNotFound
		case wrapped.Code == controlbackend.ErrorPolicyDenied:
			status = http.StatusForbidden
		case errors.Is(err, ErrOpenSessionNotFound):
			status = http.StatusUnauthorized
		}
		writeBackendError(w, status, wrapped, nil)
		return
	}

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
