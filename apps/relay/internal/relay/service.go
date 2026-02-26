package relay

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
)

type LifecycleHooks struct {
	OnStart func(context.Context) error
	OnStop  func(context.Context) error
}

type Service struct {
	config Config
	hooks  LifecycleHooks

	relayServer   *http.Server
	metricsServer *http.Server

	relayListener   net.Listener
	metricsListener net.Listener

	startOnce sync.Once
	stopOnce  sync.Once

	startErr error
	stopErr  error
}

func NewService(config Config, hooks LifecycleHooks) (*Service, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	service := &Service{
		config: config,
		hooks:  hooks,
	}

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
