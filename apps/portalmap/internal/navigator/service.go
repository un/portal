package navigator

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/un/portal/apps/portalmap/internal/state"
)

const DefaultScanInterval = 2 * time.Second

type SnapshotReader interface {
	ReadSnapshot() (state.Snapshot, error)
}

type ServiceOptions struct {
	AliasHost     string
	AliasBasePort int
	ScanInterval  time.Duration
	Logger        io.Writer
	Listen        func(network string, address string) (net.Listener, error)
}

type Service struct {
	reader       SnapshotReader
	options      ServiceOptions
	listeners    map[int]*aliasListener
	bindFailures map[int]string
}

type aliasListener struct {
	suffix   int
	port     int
	listener net.Listener
	server   *http.Server
}

func NewService(reader SnapshotReader, options ServiceOptions) *Service {
	if options.AliasHost == "" {
		options.AliasHost = DefaultAliasHost
	}
	if options.AliasBasePort == 0 {
		options.AliasBasePort = DefaultAliasBasePort
	}
	if options.ScanInterval <= 0 {
		options.ScanInterval = DefaultScanInterval
	}
	if options.Listen == nil {
		options.Listen = net.Listen
	}

	return &Service{
		reader:       reader,
		options:      options,
		listeners:    map[int]*aliasListener{},
		bindFailures: map[int]string{},
	}
}

func (s *Service) Run(ctx context.Context) error {
	if s == nil || s.reader == nil {
		return fmt.Errorf("navigator service is not configured")
	}

	initial, err := s.reader.ReadSnapshot()
	if err != nil {
		return fmt.Errorf("initial state read failed: %w", err)
	}
	s.syncListeners(initial)

	ticker := time.NewTicker(s.options.ScanInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.closeAll()
			return nil
		case <-ticker.C:
			snapshot, err := s.reader.ReadSnapshot()
			if err != nil {
				s.logf("portalmap nav: state read failed: %v", err)
				continue
			}
			s.syncListeners(snapshot)
		}
	}
}

func (s *Service) syncListeners(snapshot state.Snapshot) {
	activeSuffixes := ActiveSuffixes(snapshot)
	activeSet := make(map[int]struct{}, len(activeSuffixes))
	for _, suffix := range activeSuffixes {
		activeSet[suffix] = struct{}{}
	}

	for suffix, existing := range s.listeners {
		if _, ok := activeSet[suffix]; ok {
			continue
		}
		s.logf("portalmap nav: closing alias listener for suffix %02d", suffix)
		s.closeListener(existing)
		delete(s.listeners, suffix)
		delete(s.bindFailures, suffix)
	}

	for _, suffix := range activeSuffixes {
		if _, ok := s.listeners[suffix]; ok {
			continue
		}
		s.startListener(suffix)
	}
}

func (s *Service) startListener(suffix int) {
	port := s.options.AliasBasePort + suffix
	addr := net.JoinHostPort(s.options.AliasHost, strconv.Itoa(port))
	listener, err := s.options.Listen("tcp", addr)
	if err != nil {
		current := err.Error()
		if s.bindFailures[suffix] != current {
			s.logf("portalmap nav: alias %02d unavailable on %s: %v", suffix, addr, err)
		}
		s.bindFailures[suffix] = current
		return
	}

	if _, hadFailure := s.bindFailures[suffix]; hadFailure {
		s.logf("portalmap nav: alias %02d recovered on %s", suffix, addr)
	}
	delete(s.bindFailures, suffix)

	handler := &aliasHandler{
		reader:        s.reader,
		aliasBasePort: s.options.AliasBasePort,
	}
	server := &http.Server{Handler: handler}
	alias := &aliasListener{
		suffix:   suffix,
		port:     port,
		listener: listener,
		server:   server,
	}
	s.listeners[suffix] = alias

	s.logf("portalmap nav: listening on %s for suffix %02d", addr, suffix)
	go func(suffix int, port int, srv *http.Server, ln net.Listener) {
		err := srv.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logf("portalmap nav: alias %02d serve error on %d: %v", suffix, port, err)
		}
	}(suffix, port, server, listener)
}

func (s *Service) closeListener(listener *aliasListener) {
	if listener == nil {
		return
	}
	if listener.server != nil {
		_ = listener.server.Close()
	}
	if listener.listener != nil {
		_ = listener.listener.Close()
	}
}

func (s *Service) closeAll() {
	for suffix, listener := range s.listeners {
		s.closeListener(listener)
		delete(s.listeners, suffix)
	}
}

func (s *Service) logf(format string, args ...any) {
	if s.options.Logger == nil {
		return
	}
	_, _ = fmt.Fprintf(s.options.Logger, format+"\n", args...)
}

type aliasHandler struct {
	reader        SnapshotReader
	aliasBasePort int
}

func (h *aliasHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	port, err := localPortFromRequest(r)
	if err != nil {
		http.Error(w, "failed to resolve local alias port", http.StatusBadRequest)
		return
	}

	suffix, err := SuffixFromAliasPort(port, h.aliasBasePort)
	if err != nil {
		http.Error(w, "alias port is outside managed suffix range", http.StatusBadRequest)
		return
	}

	snapshot, err := h.reader.ReadSnapshot()
	if err != nil {
		writeStateReadFailure(w)
		return
	}

	targets := ResolveTargets(snapshot, suffix)
	requestURI := preserveRequestURI(r)
	chooserTargets := make([]ChooserTarget, 0, len(targets))
	for _, target := range targets {
		chooserTargets = append(chooserTargets, ChooserTarget{
			URL:          localhostTargetURL(target.Port, requestURI),
			RepoName:     target.RepoName,
			Branch:       target.Branch,
			WorktreePath: target.WorktreePath,
			PackageName:  target.PackageName,
			Port:         target.Port,
		})
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := RenderChooser(w, ChooserPage{
		Suffix:     suffix,
		RequestURI: requestURI,
		Targets:    chooserTargets,
	}); err != nil {
		http.Error(w, "failed to render chooser", http.StatusInternalServerError)
		return
	}
}

func localPortFromRequest(r *http.Request) (int, error) {
	if r == nil {
		return 0, fmt.Errorf("request is nil")
	}
	addr := r.Context().Value(http.LocalAddrContextKey)
	if addr == nil {
		return 0, fmt.Errorf("local address unavailable")
	}
	if tcp, ok := addr.(*net.TCPAddr); ok {
		return tcp.Port, nil
	}
	netAddr, ok := addr.(net.Addr)
	if !ok {
		return 0, fmt.Errorf("local address has unexpected type %T", addr)
	}
	_, portText, err := net.SplitHostPort(netAddr.String())
	if err != nil {
		return 0, fmt.Errorf("parse local address %q: %w", netAddr.String(), err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return 0, fmt.Errorf("parse local port %q: %w", portText, err)
	}
	return port, nil
}

func preserveRequestURI(r *http.Request) string {
	if r == nil {
		return "/"
	}

	raw := r.RequestURI
	if raw == "" && r.URL != nil {
		raw = r.URL.RequestURI()
	}
	if raw == "" {
		return "/"
	}

	if parsed, err := url.ParseRequestURI(raw); err == nil {
		if parsed.Scheme != "" && parsed.Host != "" {
			raw = parsed.RequestURI()
		}
	}

	if !strings.HasPrefix(raw, "/") {
		raw = "/" + strings.TrimPrefix(raw, "/")
	}
	return raw
}

func localhostTargetURL(port int, requestURI string) string {
	if requestURI == "" {
		requestURI = "/"
	}
	if !strings.HasPrefix(requestURI, "/") {
		requestURI = "/" + strings.TrimPrefix(requestURI, "/")
	}
	return "http://127.0.0.1:" + strconv.Itoa(port) + requestURI
}

func writeStateReadFailure(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = io.WriteString(w, "<!doctype html><html><body><h1>portalmap navigator unavailable</h1><p>State read failed. Retry in a moment or run portalmap gc --repair --dry-run.</p></body></html>")
}
