package relay

import (
	"errors"
	"strings"
	"testing"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
)

func TestInMemoryObserverEmitsCoreMetrics(t *testing.T) {
	t.Parallel()

	observer := NewInMemoryObserver()
	now := time.Unix(11000, 0)
	observer.now = func() time.Time { return now }

	route := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8080}
	observer.RecordOpen("org_01", "stream_01", route)
	observer.RecordClose("org_01", "stream_01", route)
	observer.RecordError("org_01", route, errors.New("boom"))
	observer.RecordLatency("open_latency", 120*time.Millisecond, "org_01", route)

	metrics, logs, traces, latencies := observer.Snapshot()
	if metrics[MetricOpenTotal] != 1 {
		t.Fatalf("expected open metric 1, got %d", metrics[MetricOpenTotal])
	}
	if metrics[MetricCloseTotal] != 1 {
		t.Fatalf("expected close metric 1, got %d", metrics[MetricCloseTotal])
	}
	if metrics[MetricErrorTotal] != 1 {
		t.Fatalf("expected error metric 1, got %d", metrics[MetricErrorTotal])
	}
	if len(logs) != 3 {
		t.Fatalf("expected 3 logs, got %d", len(logs))
	}
	if len(traces) != 1 {
		t.Fatalf("expected 1 trace, got %d", len(traces))
	}
	if len(latencies) != 1 || latencies[0] != 120*time.Millisecond {
		t.Fatalf("expected one 120ms latency, got %v", latencies)
	}
}

func TestTenantSafeContextDoesNotExposeTenantID(t *testing.T) {
	t.Parallel()

	observer := NewInMemoryObserver()
	route := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8080}
	observer.RecordOpen("org_sensitive", "stream_01", route)

	_, logs, _, _ := observer.Snapshot()
	if len(logs) != 1 {
		t.Fatalf("expected one log entry")
	}
	fields := logs[0].Fields
	if fields["tenant_hash"] == "" {
		t.Fatalf("tenant hash should exist")
	}
	for _, value := range fields {
		if strings.Contains(value, "org_sensitive") {
			t.Fatalf("expected tenant-safe log context, found raw tenant id in %q", value)
		}
	}
}

func TestInMemoryObserverRedactsTokenLikeErrorMessage(t *testing.T) {
	t.Parallel()

	observer := NewInMemoryObserver()
	route := controlbackend.RouteKey{OrgID: "org_01", NetworkID: "net_01", ServerNodeID: "node_01", RemotePort: 8080}

	observer.RecordError("org_01", route, errors.New("authorization failed: Bearer token_live_123"))

	_, logs, _, _ := observer.Snapshot()
	if len(logs) != 1 {
		t.Fatalf("expected one log entry")
	}
	errorField := logs[0].Fields["error"]
	if strings.Contains(errorField, "token_live_123") {
		t.Fatalf("expected token value to be redacted, got %q", errorField)
	}
	if !strings.Contains(errorField, "<redacted>") {
		t.Fatalf("expected redaction marker in error field, got %q", errorField)
	}
}
