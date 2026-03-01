package relay

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
	"github.com/un/portal/packages/control-backend/mock"
)

func TestSessionLifecycleEvictsStaleSession(t *testing.T) {
	t.Parallel()

	backend, err := mock.NewStorageFromFixture(mock.Fixture{Identities: []mock.IdentityFixture{{
		Token:    "token_client",
		Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"},
	}}})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	service := newTestServiceWithBackendConfig(t, backend, ConfigMutator(func(cfg *Config) {
		cfg.SessionLeaseTTL = 40 * time.Millisecond
		cfg.SessionSweep = 10 * time.Millisecond
		cfg.CleanupInterval = 10 * time.Millisecond
		cfg.HeartbeatTimeout = 80 * time.Millisecond
	}))

	openRes, openBody := postSessionOpen(t, service, "token_client", sessionOpenRequestJSON{})
	if openRes.StatusCode != http.StatusOK {
		t.Fatalf("open status=%d body=%s", openRes.StatusCode, openBody)
	}

	var openPayload sessionOpenResponseJSON
	if err := json.Unmarshal(openBody, &openPayload); err != nil {
		t.Fatalf("decode open response: %v", err)
	}

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		listRes, listBody := getSessionList(t, service, "token_client")
		if listRes.StatusCode != http.StatusOK {
			t.Fatalf("list status=%d body=%s", listRes.StatusCode, listBody)
		}

		var listPayload sessionListResponseJSON
		if err := json.Unmarshal(listBody, &listPayload); err != nil {
			t.Fatalf("decode list response: %v", err)
		}

		found := false
		for _, item := range listPayload.Sessions {
			if item.SessionID == openPayload.SessionID {
				found = true
				break
			}
		}
		if !found {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}

	t.Fatalf("expected stale session to be evicted")
}

func TestSessionLifecycleHeartbeatKeepsSessionActive(t *testing.T) {
	t.Parallel()

	backend, err := mock.NewStorageFromFixture(mock.Fixture{Identities: []mock.IdentityFixture{{
		Token:    "token_client",
		Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"},
	}}})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	service := newTestServiceWithBackendConfig(t, backend, ConfigMutator(func(cfg *Config) {
		cfg.SessionLeaseTTL = 50 * time.Millisecond
		cfg.SessionSweep = 10 * time.Millisecond
		cfg.CleanupInterval = 10 * time.Millisecond
		cfg.HeartbeatTimeout = 200 * time.Millisecond
	}))

	openRes, openBody := postSessionOpen(t, service, "token_client", sessionOpenRequestJSON{})
	if openRes.StatusCode != http.StatusOK {
		t.Fatalf("open status=%d body=%s", openRes.StatusCode, openBody)
	}

	var openPayload sessionOpenResponseJSON
	if err := json.Unmarshal(openBody, &openPayload); err != nil {
		t.Fatalf("decode open response: %v", err)
	}

	time.Sleep(25 * time.Millisecond)
	heartbeatRes, heartbeatBody := postSessionHeartbeat(t, service, "token_client", sessionHeartbeatRequestJSON{SessionID: openPayload.SessionID, LeaseTTLSeconds: 1})
	if heartbeatRes.StatusCode != http.StatusOK {
		t.Fatalf("heartbeat status=%d body=%s", heartbeatRes.StatusCode, heartbeatBody)
	}

	time.Sleep(120 * time.Millisecond)
	listRes, listBody := getSessionList(t, service, "token_client")
	if listRes.StatusCode != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listRes.StatusCode, listBody)
	}

	var listPayload sessionListResponseJSON
	if err := json.Unmarshal(listBody, &listPayload); err != nil {
		t.Fatalf("decode list response: %v", err)
	}

	for _, item := range listPayload.Sessions {
		if item.SessionID == openPayload.SessionID {
			return
		}
	}
	t.Fatalf("expected heartbeat to keep session active")
}

type ConfigMutator func(*Config)

func newTestServiceWithBackendConfig(t *testing.T, backend controlbackend.ControlBackend, mutator ConfigMutator) *Service {
	t.Helper()

	cfg := DefaultConfig()
	cfg.BindAddr = "127.0.0.1:0"
	cfg.MetricsAddr = "127.0.0.1:0"
	if mutator != nil {
		mutator(&cfg)
	}

	service, err := NewServiceWithDeps(cfg, LifecycleHooks{}, ServiceDeps{Backend: backend})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	if err := service.Start(context.Background()); err != nil {
		t.Fatalf("start service: %v", err)
	}
	t.Cleanup(func() {
		_ = service.Shutdown(context.Background())
	})
	return service
}

func postSessionOpen(t *testing.T, service *Service, token string, request sessionOpenRequestJSON) (*http.Response, []byte) {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal session open request: %v", err)
	}

	httpReq, err := http.NewRequest(http.MethodPost, "http://"+service.RelayAddr()+"/v1/relay/session/open", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new session open request: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Do(httpReq)
	if err != nil {
		t.Fatalf("session open request failed: %v", err)
	}
	t.Cleanup(func() {
		_ = res.Body.Close()
	})

	payload, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read session open response: %v", err)
	}
	return res, payload
}

func postSessionHeartbeat(t *testing.T, service *Service, token string, request sessionHeartbeatRequestJSON) (*http.Response, []byte) {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal heartbeat request: %v", err)
	}

	httpReq, err := http.NewRequest(http.MethodPost, "http://"+service.RelayAddr()+"/v1/relay/session/heartbeat", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new heartbeat request: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Do(httpReq)
	if err != nil {
		t.Fatalf("heartbeat request failed: %v", err)
	}
	t.Cleanup(func() {
		_ = res.Body.Close()
	})

	payload, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read heartbeat response: %v", err)
	}
	return res, payload
}

func getSessionList(t *testing.T, service *Service, token string) (*http.Response, []byte) {
	t.Helper()
	httpReq, err := http.NewRequest(http.MethodGet, "http://"+service.RelayAddr()+"/v1/relay/session/list", nil)
	if err != nil {
		t.Fatalf("new session list request: %v", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Do(httpReq)
	if err != nil {
		t.Fatalf("session list request failed: %v", err)
	}
	t.Cleanup(func() {
		_ = res.Body.Close()
	})

	payload, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read session list response: %v", err)
	}
	return res, payload
}
