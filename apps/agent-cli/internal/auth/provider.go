package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
)

type StartResponse struct {
	LoginURL string
	State    string
	Expires  time.Time
}

type TokenResponse struct {
	AccessToken      string
	RefreshToken     string
	IssuedAt         time.Time
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

type LoginStarter interface {
	StartLogin(ctx context.Context) (StartResponse, error)
}

type CodeExchanger interface {
	ExchangeCode(ctx context.Context, state, authCode string) (TokenResponse, error)
}

type SessionRefresher interface {
	Refresh(ctx context.Context, refreshToken string) (TokenResponse, error)
}

type SessionValidator interface {
	ValidateSession(ctx context.Context, accessToken string) (controlbackend.Identity, error)
}

type Provider interface {
	LoginStarter
	CodeExchanger
	SessionRefresher
	SessionValidator
}

type MockProvider struct {
	mu            sync.Mutex
	now           func() time.Time
	pendingStates map[string]time.Time
	accessTokens  map[string]mockAccessRecord
}

type mockAccessRecord struct {
	Identity     controlbackend.Identity
	RefreshToken string
}

func NewMockProvider() *MockProvider {
	return &MockProvider{
		now:           time.Now,
		pendingStates: map[string]time.Time{},
		accessTokens:  map[string]mockAccessRecord{},
	}
}

func (p *MockProvider) StartLogin(_ context.Context) (StartResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	state := fmt.Sprintf("st_mock_%d", p.now().UnixNano())
	expires := p.now().Add(5 * time.Minute)
	p.pendingStates[state] = expires

	return StartResponse{
		LoginURL: "https://example.invalid/login?state=" + url.QueryEscape(state),
		State:    state,
		Expires:  expires,
	}, nil
}

func (p *MockProvider) ExchangeCode(_ context.Context, state, authCode string) (TokenResponse, error) {
	state = strings.TrimSpace(state)
	authCode = strings.TrimSpace(authCode)
	if authCode == "" {
		return TokenResponse{}, controlbackend.NewBackendError("auth.exchange", controlbackend.ErrorAuthInvalidToken, "auth code is required", nil)
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	expiresAt, ok := p.pendingStates[state]
	if !ok {
		return TokenResponse{}, controlbackend.NewBackendError("auth.exchange", controlbackend.ErrorAuthInvalidToken, "invalid login state", nil)
	}
	if p.now().After(expiresAt) {
		delete(p.pendingStates, state)
		return TokenResponse{}, controlbackend.NewBackendError("auth.exchange", controlbackend.ErrorAuthExpiredToken, "login state expired", nil)
	}
	delete(p.pendingStates, state)

	now := p.now().UTC()
	accessToken := fmt.Sprintf("at_mock_%d", now.UnixNano())
	refreshToken := fmt.Sprintf("rt_mock_%d", now.UnixNano())
	p.accessTokens[accessToken] = mockAccessRecord{
		Identity: controlbackend.Identity{
			OrgID:   "org-mock",
			NodeID:  "node-client-mock",
			Subject: "user-mock",
		},
		RefreshToken: refreshToken,
	}

	return TokenResponse{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		IssuedAt:         now,
		AccessExpiresAt:  now.Add(15 * time.Minute),
		RefreshExpiresAt: now.Add(30 * 24 * time.Hour),
	}, nil
}

func (p *MockProvider) Refresh(_ context.Context, refreshToken string) (TokenResponse, error) {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return TokenResponse{}, controlbackend.NewBackendError("auth.refresh", controlbackend.ErrorAuthInvalidToken, "refresh token is required", nil)
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	var identity controlbackend.Identity
	found := false
	for _, record := range p.accessTokens {
		if record.RefreshToken == refreshToken {
			identity = record.Identity
			found = true
			break
		}
	}
	if !found {
		return TokenResponse{}, controlbackend.NewBackendError("auth.refresh", controlbackend.ErrorAuthInvalidToken, "invalid refresh token", nil)
	}

	now := p.now().UTC()
	accessToken := fmt.Sprintf("at_mock_%d", now.UnixNano())
	rotatedRefresh := fmt.Sprintf("rt_mock_%d", now.UnixNano())
	p.accessTokens[accessToken] = mockAccessRecord{Identity: identity, RefreshToken: rotatedRefresh}

	return TokenResponse{
		AccessToken:      accessToken,
		RefreshToken:     rotatedRefresh,
		IssuedAt:         now,
		AccessExpiresAt:  now.Add(15 * time.Minute),
		RefreshExpiresAt: now.Add(30 * 24 * time.Hour),
	}, nil
}

func (p *MockProvider) ValidateSession(_ context.Context, accessToken string) (controlbackend.Identity, error) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return controlbackend.Identity{}, controlbackend.NewBackendError("auth.validate", controlbackend.ErrorAuthInvalidToken, "access token is required", nil)
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	record, ok := p.accessTokens[accessToken]
	if !ok {
		return controlbackend.Identity{}, controlbackend.NewBackendError("auth.validate", controlbackend.ErrorAuthInvalidToken, "invalid access token", nil)
	}

	return record.Identity, nil
}

type LiveProviderOptions struct {
	HTTPClient        *http.Client
	ClientName        string
	RedirectURI       string
	Now               func() time.Time
	DefaultAccessTTL  time.Duration
	DefaultRefreshTTL time.Duration
}

type LiveProvider struct {
	endpoint          string
	client            *http.Client
	clientName        string
	redirectURI       string
	now               func() time.Time
	defaultAccessTTL  time.Duration
	defaultRefreshTTL time.Duration

	mu            sync.Mutex
	pendingStates map[string]time.Time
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
		client = &http.Client{Timeout: 10 * time.Second}
	}

	clientName := strings.TrimSpace(options.ClientName)
	if clientName == "" {
		clientName = "agent-cli"
	}

	redirectURI := strings.TrimSpace(options.RedirectURI)
	if redirectURI == "" {
		redirectURI = "http://127.0.0.1:53682/callback"
	}

	now := options.Now
	if now == nil {
		now = time.Now
	}

	accessTTL := options.DefaultAccessTTL
	if accessTTL <= 0 {
		accessTTL = 15 * time.Minute
	}

	refreshTTL := options.DefaultRefreshTTL
	if refreshTTL <= 0 {
		refreshTTL = 30 * 24 * time.Hour
	}

	return &LiveProvider{
		endpoint:          endpoint,
		client:            client,
		clientName:        clientName,
		redirectURI:       redirectURI,
		now:               now,
		defaultAccessTTL:  accessTTL,
		defaultRefreshTTL: refreshTTL,
		pendingStates:     map[string]time.Time{},
	}, nil
}

func (p *LiveProvider) StartLogin(ctx context.Context) (StartResponse, error) {
	body, err := p.doRequest(ctx, requestSpec{
		Method: "POST",
		Path:   "/v1/auth/login/start",
		Body: map[string]string{
			"client":       p.clientName,
			"redirect_uri": p.redirectURI,
		},
		Op: "auth.login.start",
	})
	if err != nil {
		return StartResponse{}, err
	}

	var payload struct {
		LoginURL  string `json:"login_url"`
		State     string `json:"state"`
		ExpiresAt string `json:"expires_at"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return StartResponse{}, controlbackend.WrapError("auth.login.start", fmt.Errorf("decode login start response: %w", err))
	}

	if strings.TrimSpace(payload.LoginURL) == "" || strings.TrimSpace(payload.State) == "" {
		return StartResponse{}, controlbackend.NewBackendError("auth.login.start", controlbackend.ErrorUnknown, "login start response missing login_url or state", nil)
	}

	expires := p.now().Add(5 * time.Minute).UTC()
	if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(payload.ExpiresAt)); err == nil {
		expires = parsed.UTC()
	}

	p.mu.Lock()
	p.pendingStates[payload.State] = expires
	p.mu.Unlock()

	return StartResponse{LoginURL: payload.LoginURL, State: payload.State, Expires: expires}, nil
}

func (p *LiveProvider) ExchangeCode(ctx context.Context, state, authCode string) (TokenResponse, error) {
	state = strings.TrimSpace(state)
	authCode = strings.TrimSpace(authCode)
	if state == "" {
		return TokenResponse{}, controlbackend.NewBackendError("auth.exchange", controlbackend.ErrorAuthInvalidToken, "state is required", nil)
	}
	if authCode == "" {
		return TokenResponse{}, controlbackend.NewBackendError("auth.exchange", controlbackend.ErrorAuthInvalidToken, "auth code is required", nil)
	}

	p.mu.Lock()
	expiresAt, ok := p.pendingStates[state]
	if ok && p.now().After(expiresAt) {
		delete(p.pendingStates, state)
		ok = false
	}
	p.mu.Unlock()

	if !ok {
		return TokenResponse{}, controlbackend.NewBackendError("auth.exchange", controlbackend.ErrorAuthInvalidToken, "invalid login state", nil)
	}

	body, err := p.doRequest(ctx, requestSpec{
		Method: "POST",
		Path:   "/v1/auth/login/exchange",
		Body: map[string]string{
			"state":     state,
			"auth_code": authCode,
		},
		Op: "auth.exchange",
	})
	if err != nil {
		return TokenResponse{}, err
	}

	response, err := p.decodeTokenResponse("auth.exchange", body)
	if err != nil {
		return TokenResponse{}, err
	}

	p.mu.Lock()
	delete(p.pendingStates, state)
	p.mu.Unlock()

	return response, nil
}

func (p *LiveProvider) Refresh(ctx context.Context, refreshToken string) (TokenResponse, error) {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return TokenResponse{}, controlbackend.NewBackendError("auth.refresh", controlbackend.ErrorAuthInvalidToken, "refresh token is required", nil)
	}

	body, err := p.doRequest(ctx, requestSpec{
		Method: "POST",
		Path:   "/v1/auth/session/refresh",
		Body: map[string]string{
			"refresh_token": refreshToken,
		},
		Op: "auth.refresh",
	})
	if err != nil {
		return TokenResponse{}, err
	}

	return p.decodeTokenResponse("auth.refresh", body)
}

func (p *LiveProvider) ValidateSession(ctx context.Context, accessToken string) (controlbackend.Identity, error) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return controlbackend.Identity{}, controlbackend.NewBackendError("auth.validate", controlbackend.ErrorAuthInvalidToken, "access token is required", nil)
	}

	body, err := p.doRequest(ctx, requestSpec{
		Method:      "GET",
		Path:        "/v1/auth/session",
		BearerToken: accessToken,
		Op:          "auth.validate",
	})
	if err != nil {
		return controlbackend.Identity{}, err
	}

	var payload struct {
		Identity struct {
			OrgID   string `json:"org_id"`
			NodeID  string `json:"node_id"`
			Subject string `json:"subject"`
		} `json:"identity"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return controlbackend.Identity{}, controlbackend.WrapError("auth.validate", fmt.Errorf("decode session response: %w", err))
	}

	identity := controlbackend.Identity{
		OrgID:   strings.TrimSpace(payload.Identity.OrgID),
		NodeID:  strings.TrimSpace(payload.Identity.NodeID),
		Subject: strings.TrimSpace(payload.Identity.Subject),
	}

	if identity.OrgID == "" || identity.Subject == "" {
		return controlbackend.Identity{}, controlbackend.NewBackendError("auth.validate", controlbackend.ErrorUnknown, "session response missing identity", nil)
	}

	return identity, nil
}

func (p *LiveProvider) decodeTokenResponse(op string, body []byte) (TokenResponse, error) {
	var payload struct {
		AccessToken      string `json:"access_token"`
		RefreshToken     string `json:"refresh_token"`
		ExpiresInSeconds int64  `json:"expires_in_seconds"`
		IssuedAt         string `json:"issued_at"`
		AccessExpiresAt  string `json:"access_expires_at"`
		RefreshExpiresAt string `json:"refresh_expires_at"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return TokenResponse{}, controlbackend.WrapError(op, fmt.Errorf("decode token response: %w", err))
	}

	accessToken := strings.TrimSpace(payload.AccessToken)
	refreshToken := strings.TrimSpace(payload.RefreshToken)
	if accessToken == "" || refreshToken == "" {
		return TokenResponse{}, controlbackend.NewBackendError(op, controlbackend.ErrorUnknown, "token response missing access_token or refresh_token", nil)
	}

	issuedAt := p.now().UTC()
	if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(payload.IssuedAt)); err == nil {
		issuedAt = parsed.UTC()
	}

	accessExpiresAt := issuedAt.Add(p.defaultAccessTTL)
	if payload.ExpiresInSeconds > 0 {
		accessExpiresAt = issuedAt.Add(time.Duration(payload.ExpiresInSeconds) * time.Second)
	}
	if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(payload.AccessExpiresAt)); err == nil {
		accessExpiresAt = parsed.UTC()
	}

	refreshExpiresAt := issuedAt.Add(p.defaultRefreshTTL)
	if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(payload.RefreshExpiresAt)); err == nil {
		refreshExpiresAt = parsed.UTC()
	}

	return TokenResponse{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		IssuedAt:         issuedAt,
		AccessExpiresAt:  accessExpiresAt,
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}

type requestSpec struct {
	Method      string
	Path        string
	Body        any
	BearerToken string
	Op          string
}

func (p *LiveProvider) doRequest(ctx context.Context, spec requestSpec) ([]byte, error) {
	var bodyReader io.Reader
	if spec.Body != nil {
		payload, err := json.Marshal(spec.Body)
		if err != nil {
			return nil, controlbackend.WrapError(spec.Op, fmt.Errorf("encode request: %w", err))
		}
		bodyReader = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, spec.Method, p.endpoint+spec.Path, bodyReader)
	if err != nil {
		return nil, controlbackend.WrapError(spec.Op, err)
	}
	req.Header.Set("Accept", "application/json")
	if spec.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token := strings.TrimSpace(spec.BearerToken); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, controlbackend.WrapError(spec.Op, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, controlbackend.WrapError(spec.Op, fmt.Errorf("read response: %w", err))
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return body, nil
	}

	return nil, backendErrorFromResponse(spec.Op, resp.StatusCode, body)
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
