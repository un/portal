package enroll

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"

	controlbackend "github.com/un/portal/packages/control-backend"
)

type NodeIdentity struct {
	NodeID    string `json:"node_id"`
	OrgID     string `json:"org_id"`
	NetworkID string `json:"network_id"`
}

type BootstrapExchanger interface {
	ExchangeBootstrap(ctx context.Context, bootstrapToken string) (NodeIdentity, error)
}

type Provider interface {
	BootstrapExchanger
}

type MockProvider struct {
	mu       sync.Mutex
	consumed map[string]bool
}

func NewMockProvider() *MockProvider {
	return &MockProvider{consumed: map[string]bool{}}
}

func (p *MockProvider) ExchangeBootstrap(_ context.Context, bootstrapToken string) (NodeIdentity, error) {
	bootstrapToken = strings.TrimSpace(bootstrapToken)
	if bootstrapToken == "" {
		return NodeIdentity{}, controlbackend.NewBackendError("enrollment.exchange", controlbackend.ErrorAuthInvalidToken, "bootstrap token is required", nil)
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.consumed[bootstrapToken] {
		return NodeIdentity{}, controlbackend.NewBackendError("enrollment.exchange", controlbackend.ErrorAuthInvalidToken, "bootstrap token already consumed", nil)
	}
	if bootstrapToken != "mock-bootstrap" {
		return NodeIdentity{}, controlbackend.NewBackendError("enrollment.exchange", controlbackend.ErrorAuthInvalidToken, "bootstrap token invalid", nil)
	}

	p.consumed[bootstrapToken] = true
	return NodeIdentity{NodeID: "node-server-mock", OrgID: "org-mock", NetworkID: "net-mock"}, nil
}

type LiveProviderOptions struct {
	HTTPClient   *http.Client
	AgentVersion string
	Hostname     string
}

type LiveProvider struct {
	endpoint     string
	client       *http.Client
	agentVersion string
	hostname     string
}

func NewLiveProvider(endpoint string, options LiveProviderOptions) (*LiveProvider, error) {
	endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if endpoint == "" {
		return nil, fmt.Errorf("control backend endpoint is required")
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("control backend endpoint must be a valid URL")
	}

	client := options.HTTPClient
	if client == nil {
		client = &http.Client{}
	}

	agentVersion := strings.TrimSpace(options.AgentVersion)
	if agentVersion == "" {
		agentVersion = "0.1.0"
	}

	hostname := strings.TrimSpace(options.Hostname)
	if hostname == "" {
		hostname, _ = os.Hostname()
	}
	if strings.TrimSpace(hostname) == "" {
		hostname = "unknown-host"
	}

	return &LiveProvider{
		endpoint:     endpoint,
		client:       client,
		agentVersion: agentVersion,
		hostname:     hostname,
	}, nil
}

func (p *LiveProvider) ExchangeBootstrap(ctx context.Context, bootstrapToken string) (NodeIdentity, error) {
	bootstrapToken = strings.TrimSpace(bootstrapToken)
	if bootstrapToken == "" {
		return NodeIdentity{}, controlbackend.NewBackendError("enrollment.exchange", controlbackend.ErrorAuthInvalidToken, "bootstrap token is required", nil)
	}

	payload, err := json.Marshal(map[string]any{
		"bootstrap_token": bootstrapToken,
		"node_metadata": map[string]string{
			"hostname":      p.hostname,
			"agent_version": p.agentVersion,
		},
	})
	if err != nil {
		return NodeIdentity{}, controlbackend.WrapError("enrollment.exchange", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", p.endpoint+"/v1/enrollment/exchange", bytes.NewReader(payload))
	if err != nil {
		return NodeIdentity{}, controlbackend.WrapError("enrollment.exchange", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return NodeIdentity{}, controlbackend.WrapError("enrollment.exchange", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return NodeIdentity{}, controlbackend.WrapError("enrollment.exchange", fmt.Errorf("read response: %w", err))
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return NodeIdentity{}, backendErrorFromResponse("enrollment.exchange", resp.StatusCode, body)
	}

	var decoded struct {
		NodeIdentity NodeIdentity `json:"node_identity"`
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		return NodeIdentity{}, controlbackend.WrapError("enrollment.exchange", fmt.Errorf("decode response: %w", err))
	}

	decoded.NodeIdentity.NodeID = strings.TrimSpace(decoded.NodeIdentity.NodeID)
	decoded.NodeIdentity.OrgID = strings.TrimSpace(decoded.NodeIdentity.OrgID)
	decoded.NodeIdentity.NetworkID = strings.TrimSpace(decoded.NodeIdentity.NetworkID)
	if decoded.NodeIdentity.NodeID == "" || decoded.NodeIdentity.OrgID == "" || decoded.NodeIdentity.NetworkID == "" {
		return NodeIdentity{}, controlbackend.NewBackendError("enrollment.exchange", controlbackend.ErrorUnknown, "enrollment response missing node identity fields", nil)
	}

	return decoded.NodeIdentity, nil
}

func backendErrorFromResponse(op string, statusCode int, payload []byte) error {
	var envelope struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(payload, &envelope)

	code := parseBackendCode(envelope.Error.Code)
	if code == "" {
		switch {
		case statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden:
			code = controlbackend.ErrorAuthInvalidToken
		case statusCode == http.StatusConflict:
			code = controlbackend.ErrorConflict
		case statusCode == http.StatusRequestTimeout:
			code = controlbackend.ErrorTimeout
		case statusCode >= 500:
			code = controlbackend.ErrorUnavailable
		default:
			code = controlbackend.ErrorUnknown
		}
	}

	message := strings.TrimSpace(envelope.Error.Message)
	if message == "" {
		message = "request failed with status " + strconv.Itoa(statusCode)
	}

	return controlbackend.NewBackendError(op, code, message, nil)
}

func parseBackendCode(value string) controlbackend.ErrorCode {
	switch controlbackend.ErrorCode(strings.TrimSpace(value)) {
	case controlbackend.ErrorAuthInvalidToken,
		controlbackend.ErrorAuthExpiredToken,
		controlbackend.ErrorPolicyDenied,
		controlbackend.ErrorRouteNotFound,
		controlbackend.ErrorLeaseExpired,
		controlbackend.ErrorConflict,
		controlbackend.ErrorRateLimited,
		controlbackend.ErrorTimeout,
		controlbackend.ErrorUnavailable,
		controlbackend.ErrorInternal,
		controlbackend.ErrorUnknown:
		return controlbackend.ErrorCode(strings.TrimSpace(value))
	default:
		return ""
	}
}
