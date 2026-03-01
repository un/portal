package relay

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
	"github.com/un/portal/packages/control-backend/mock"
)

func TestRelayLimitRegressionEnforcesConcurrencyCaps(t *testing.T) {
	t.Parallel()

	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 5432}
	backend, err := mock.NewStorageFromFixture(mock.Fixture{
		Identities: []mock.IdentityFixture{{Token: "token_client", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"}}},
		Policies:   []mock.PolicyFixture{{Subject: "subject_client", Route: key, Policy: controlbackend.Policy{Allow: true, Scope: "network"}}},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	service := newTestServiceWithBackendConfig(t, backend, ConfigMutator(func(cfg *Config) {
		cfg.Limits.MaxConcurrentGlobal = 2
		cfg.Limits.MaxConcurrentPerTenant = 2
		cfg.Limits.MaxConcurrentPerSession = 2
		cfg.Limits.MaxOpenPerMinuteIdentity = 100
	}))

	clientSession := service.sessions.Add(AuthSession{SessionID: "session_client", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"}, TenantID: "org_01"}, time.Minute)
	serverSession := service.sessions.Add(AuthSession{SessionID: "session_server", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_server", Subject: "subject_server"}, TenantID: "org_01"}, time.Minute)
	if err := service.routes.Upsert(RouteEntry{Key: key, TenantID: "org_01", SessionID: serverSession.SessionID, TargetID: "db"}); err != nil {
		t.Fatalf("upsert route: %v", err)
	}

	openOne := mustOpenStream(t, service, "token_client", clientSession.SessionID, key)
	openTwo := mustOpenStream(t, service, "token_client", clientSession.SessionID, key)

	blockedRes, blockedBody := postOpenStream(t, service, "token_client", openStreamRequestJSON{SessionID: clientSession.SessionID, RouteKey: routeKeyJSON{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort}, Direction: string(StreamDirectionClientToServer)})
	if blockedRes.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 when limits exceeded, got %d body=%s", blockedRes.StatusCode, blockedBody)
	}

	mustCloseStream(t, service, "token_client", clientSession.SessionID, openOne.StreamID)
	_ = openTwo

	recoveredRes, recoveredBody := postOpenStream(t, service, "token_client", openStreamRequestJSON{SessionID: clientSession.SessionID, RouteKey: routeKeyJSON{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort}, Direction: string(StreamDirectionClientToServer)})
	if recoveredRes.StatusCode != http.StatusOK {
		t.Fatalf("expected open success after slot release, got %d body=%s", recoveredRes.StatusCode, recoveredBody)
	}
}

func TestRelayLoadRegressionBurstOpenForwardCloseNoDeadlock(t *testing.T) {
	t.Parallel()

	key := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_server", RemotePort: 5432}
	backend, err := mock.NewStorageFromFixture(mock.Fixture{
		Identities: []mock.IdentityFixture{{Token: "token_client", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"}}},
		Policies:   []mock.PolicyFixture{{Subject: "subject_client", Route: key, Policy: controlbackend.Policy{Allow: true, Scope: "network"}}},
	})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}

	service := newTestServiceWithBackendConfig(t, backend, ConfigMutator(func(cfg *Config) {
		cfg.Limits.MaxConcurrentGlobal = 256
		cfg.Limits.MaxConcurrentPerTenant = 256
		cfg.Limits.MaxConcurrentPerSession = 256
		cfg.Limits.MaxOpenPerMinuteIdentity = 1000
	}))

	clientSession := service.sessions.Add(AuthSession{SessionID: "session_client", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_client", Subject: "subject_client"}, TenantID: "org_01"}, time.Minute)
	serverSession := service.sessions.Add(AuthSession{SessionID: "session_server", Identity: controlbackend.Identity{OrgID: "org_01", NodeID: "node_server", Subject: "subject_server"}, TenantID: "org_01"}, time.Minute)
	if err := service.routes.Upsert(RouteEntry{Key: key, TenantID: "org_01", SessionID: serverSession.SessionID, TargetID: "db"}); err != nil {
		t.Fatalf("upsert route: %v", err)
	}

	const workers = 12
	const perWorker = 8
	var wg sync.WaitGroup
	errCh := make(chan error, workers*perWorker)

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				openRes, openBody := postOpenStream(t, service, "token_client", openStreamRequestJSON{SessionID: clientSession.SessionID, RouteKey: routeKeyJSON{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort}, Direction: string(StreamDirectionClientToServer)})
				if openRes.StatusCode != http.StatusOK {
					errCh <- &statusError{status: openRes.StatusCode, body: string(openBody)}
					return
				}

				var openPayload openStreamResponseJSON
				if err := json.Unmarshal(openBody, &openPayload); err != nil {
					errCh <- err
					return
				}

				dataRes, dataBody := postStreamData(t, service, "token_client", streamDataRequestJSON{SessionID: clientSession.SessionID, StreamID: openPayload.StreamID, Direction: string(StreamDirectionClientToServer), PayloadBase: base64.StdEncoding.EncodeToString([]byte("load"))})
				if dataRes.StatusCode != http.StatusOK {
					errCh <- &statusError{status: dataRes.StatusCode, body: string(dataBody)}
					return
				}

				closeRes, closeBody := postStreamClose(t, service, "token_client", streamCloseRequestJSON{SessionID: clientSession.SessionID, StreamID: openPayload.StreamID, Reason: "normal"})
				if closeRes.StatusCode != http.StatusOK {
					errCh <- &statusError{status: closeRes.StatusCode, body: string(closeBody)}
					return
				}
			}
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(4 * time.Second):
		t.Fatalf("burst load regression timed out")
	}

	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatalf("burst load encountered error: %v", err)
		}
	}
}

func mustOpenStream(t *testing.T, service *Service, token, sessionID string, key controlbackend.RouteKey) openStreamResponseJSON {
	t.Helper()
	res, body := postOpenStream(t, service, token, openStreamRequestJSON{SessionID: sessionID, RouteKey: routeKeyJSON{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort}, Direction: string(StreamDirectionClientToServer)})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("open stream failed status=%d body=%s", res.StatusCode, body)
	}
	var payload openStreamResponseJSON
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("decode open response: %v", err)
	}
	return payload
}

func mustCloseStream(t *testing.T, service *Service, token, sessionID, streamID string) {
	t.Helper()
	res, body := postStreamClose(t, service, token, streamCloseRequestJSON{SessionID: sessionID, StreamID: streamID, Reason: "normal"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("close stream failed status=%d body=%s", res.StatusCode, body)
	}
}

type statusError struct {
	status int
	body   string
}

func (e *statusError) Error() string {
	return "unexpected status " + strconv.Itoa(e.status) + ": " + e.body
}
