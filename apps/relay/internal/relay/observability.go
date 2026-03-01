package relay

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"sync"
	"time"

	controlbackend "github.com/un/portal/packages/control-backend"
)

const (
	MetricOpenTotal  = "relay_open_total"
	MetricCloseTotal = "relay_close_total"
	MetricErrorTotal = "relay_error_total"
)

type LogEntry struct {
	Level   string
	Message string
	Fields  map[string]string
	At      time.Time
}

type TraceSpan struct {
	Name      string
	StartTime time.Time
	EndTime   time.Time
	Fields    map[string]string
}

type InMemoryObserver struct {
	mu sync.Mutex

	now     func() time.Time
	metrics map[string]int64
	logs    []LogEntry
	traces  []TraceSpan
	latency []time.Duration
}

var relayTokenPattern = regexp.MustCompile(`(?i)\b(Bearer\s+[A-Za-z0-9._~+\-/=]+|access_token=[^&\s]+|refresh_token=[^&\s]+|bootstrap_token=[^&\s]+|control_token=[^&\s]+|token=[^&\s]+)`)

func NewInMemoryObserver() *InMemoryObserver {
	return &InMemoryObserver{
		now:     time.Now,
		metrics: map[string]int64{},
		logs:    []LogEntry{},
		traces:  []TraceSpan{},
		latency: []time.Duration{},
	}
}

func (o *InMemoryObserver) RecordOpen(tenantID, streamID string, routeKey controlbackend.RouteKey) {
	ctx := TenantSafeContext(tenantID, routeKey)
	ctx["stream_id"] = streamID

	o.mu.Lock()
	o.metrics[MetricOpenTotal]++
	o.logs = append(o.logs, LogEntry{Level: "info", Message: "stream opened", Fields: ctx, At: o.now().UTC()})
	o.mu.Unlock()
}

func (o *InMemoryObserver) RecordClose(tenantID, streamID string, routeKey controlbackend.RouteKey) {
	ctx := TenantSafeContext(tenantID, routeKey)
	ctx["stream_id"] = streamID

	o.mu.Lock()
	o.metrics[MetricCloseTotal]++
	o.logs = append(o.logs, LogEntry{Level: "info", Message: "stream closed", Fields: ctx, At: o.now().UTC()})
	o.mu.Unlock()
}

func (o *InMemoryObserver) RecordError(tenantID string, routeKey controlbackend.RouteKey, err error) {
	ctx := TenantSafeContext(tenantID, routeKey)
	ctx["error"] = redactRelaySensitiveText(err.Error())

	o.mu.Lock()
	o.metrics[MetricErrorTotal]++
	o.logs = append(o.logs, LogEntry{Level: "error", Message: "stream error", Fields: ctx, At: o.now().UTC()})
	o.mu.Unlock()
}

func redactRelaySensitiveText(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return relayTokenPattern.ReplaceAllString(value, "<redacted>")
}

func (o *InMemoryObserver) RecordLatency(name string, duration time.Duration, tenantID string, routeKey controlbackend.RouteKey) {
	ctx := TenantSafeContext(tenantID, routeKey)

	start := o.now().UTC().Add(-duration)
	end := start.Add(duration)

	o.mu.Lock()
	o.latency = append(o.latency, duration)
	o.traces = append(o.traces, TraceSpan{Name: name, StartTime: start, EndTime: end, Fields: ctx})
	o.mu.Unlock()
}

func (o *InMemoryObserver) Snapshot() (map[string]int64, []LogEntry, []TraceSpan, []time.Duration) {
	o.mu.Lock()
	defer o.mu.Unlock()

	metrics := map[string]int64{}
	for key, value := range o.metrics {
		metrics[key] = value
	}

	logs := make([]LogEntry, len(o.logs))
	copy(logs, o.logs)

	traces := make([]TraceSpan, len(o.traces))
	copy(traces, o.traces)

	latency := make([]time.Duration, len(o.latency))
	copy(latency, o.latency)

	return metrics, logs, traces, latency
}

func TenantSafeContext(tenantID string, routeKey controlbackend.RouteKey) map[string]string {
	return map[string]string{
		"tenant_hash": hashForContext(tenantID),
		"network_id":  routeKey.NetworkID,
		"node_id":     routeKey.ServerNodeID,
		"remote_port": uint16ToString(routeKey.RemotePort),
	}
}

func hashForContext(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:8])
}

func uint16ToString(v uint16) string {
	if v == 0 {
		return "0"
	}
	buf := [5]byte{}
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + (v % 10))
		v = v / 10
	}
	return string(buf[i:])
}
