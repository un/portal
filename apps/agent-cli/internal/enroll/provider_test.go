package enroll

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLiveProviderExchangeBootstrap(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/enrollment/exchange" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = fmt.Fprint(w, `{"node_identity":{"node_id":"node-1","org_id":"org-1","network_id":"net-1"}}`)
	}))
	defer server.Close()

	provider, err := NewLiveProvider(server.URL, LiveProviderOptions{Hostname: "host-1", AgentVersion: "1.0.0"})
	if err != nil {
		t.Fatalf("new live provider: %v", err)
	}

	identity, err := provider.ExchangeBootstrap(context.Background(), "bootstrap-token")
	if err != nil {
		t.Fatalf("exchange bootstrap: %v", err)
	}
	if identity.NodeID != "node-1" || identity.OrgID != "org-1" || identity.NetworkID != "net-1" {
		t.Fatalf("unexpected identity: %#v", identity)
	}
}

func TestMockProviderTokenSingleUse(t *testing.T) {
	provider := NewMockProvider()
	if _, err := provider.ExchangeBootstrap(context.Background(), "mock-bootstrap"); err != nil {
		t.Fatalf("first exchange failed: %v", err)
	}
	if _, err := provider.ExchangeBootstrap(context.Background(), "mock-bootstrap"); err == nil {
		t.Fatalf("second exchange should fail")
	}
}
