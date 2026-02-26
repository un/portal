package relay

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"time"

	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

var (
	ErrOpenSessionNotFound  = errors.New("open stream session not found")
	ErrOpenRouteNotFound    = errors.New("open stream route not found")
	ErrOpenTargetNotFound   = errors.New("open stream target session not found")
	ErrOpenTenantMismatch   = errors.New("open stream tenant mismatch")
	ErrOpenInvalidDirection = errors.New("open stream direction is required")
)

type StreamDirection string

const (
	StreamDirectionClientToServer StreamDirection = "client_to_server"
	StreamDirectionServerToClient StreamDirection = "server_to_client"
)

type OpenStreamRequest struct {
	SessionID string
	RouteKey  controlbackend.RouteKey
	Direction StreamDirection
}

type OpenStreamResult struct {
	StreamID        string
	FromSessionID   string
	ToSessionID     string
	ResolvedRoute   RouteEntry
	OpenedAt        time.Time
	Direction       StreamDirection
	RequesterTenant string
}

type OpenStreamHandler struct {
	policyReader controlbackend.PolicyReader
	sessions     *SessionRegistry
	routes       *RouteTable
	random       io.Reader
	now          func() time.Time
}

func NewOpenStreamHandler(policyReader controlbackend.PolicyReader, sessions *SessionRegistry, routes *RouteTable) *OpenStreamHandler {
	return &OpenStreamHandler{
		policyReader: policyReader,
		sessions:     sessions,
		routes:       routes,
		random:       rand.Reader,
		now:          time.Now,
	}
}

func (h *OpenStreamHandler) Open(ctx context.Context, request OpenStreamRequest) (OpenStreamResult, error) {
	if request.Direction == "" {
		return OpenStreamResult{}, ErrOpenInvalidDirection
	}

	requester, ok := h.sessions.Get(request.SessionID)
	if !ok {
		return OpenStreamResult{}, ErrOpenSessionNotFound
	}

	route, ok, err := h.routes.Get(request.RouteKey, requester.TenantID)
	if err != nil {
		if errors.Is(err, ErrRouteTenantMismatch) {
			return OpenStreamResult{}, ErrOpenTenantMismatch
		}
		return OpenStreamResult{}, fmt.Errorf("resolve route: %w", err)
	}
	if !ok {
		return OpenStreamResult{}, ErrOpenRouteNotFound
	}

	target, ok := h.sessions.Get(route.SessionID)
	if !ok {
		return OpenStreamResult{}, ErrOpenTargetNotFound
	}
	if target.TenantID != requester.TenantID {
		return OpenStreamResult{}, ErrOpenTenantMismatch
	}

	policy, err := h.policyReader.GetPolicy(ctx, requester.Identity, route.Key)
	if err != nil {
		return OpenStreamResult{}, fmt.Errorf("read policy: %w", err)
	}
	if !policy.Allow {
		return OpenStreamResult{}, controlbackend.NewBackendError(
			"relay.openStream",
			controlbackend.ErrorPolicyDenied,
			"policy denied open_stream",
			nil,
		)
	}

	streamID, err := randomStreamID(h.random)
	if err != nil {
		return OpenStreamResult{}, fmt.Errorf("generate stream id: %w", err)
	}

	return OpenStreamResult{
		StreamID:        streamID,
		FromSessionID:   requester.SessionID,
		ToSessionID:     target.SessionID,
		ResolvedRoute:   route,
		OpenedAt:        h.now().UTC(),
		Direction:       request.Direction,
		RequesterTenant: requester.TenantID,
	}, nil
}

func randomStreamID(reader io.Reader) (string, error) {
	buf := make([]byte, 12)
	if _, err := io.ReadFull(reader, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
