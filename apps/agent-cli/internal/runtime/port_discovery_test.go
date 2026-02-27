package runtime

import (
	"context"
	"reflect"
	"testing"
	"time"
)

type fakePortPublisher struct {
	published [][]uint16
}

func (p *fakePortPublisher) PublishCandidatePorts(_ context.Context, ports []uint16) error {
	p.published = append(p.published, append([]uint16{}, ports...))
	return nil
}

func TestServerPortDiscoveryPublishesOpenAndClosedChanges(t *testing.T) {
	now := time.Date(2026, 2, 26, 0, 0, 0, 0, time.UTC)
	publisher := &fakePortPublisher{}
	discovery := &ServerPortDiscovery{Publisher: publisher, DebounceWindow: 0, now: func() time.Time { return now }}

	if err := discovery.Observe(context.Background(), []uint16{8080, 22, 22}); err != nil {
		t.Fatalf("observe initial failed: %v", err)
	}
	now = now.Add(1 * time.Second)
	if err := discovery.Observe(context.Background(), []uint16{22}); err != nil {
		t.Fatalf("observe removal failed: %v", err)
	}

	expected := [][]uint16{{22, 8080}, {22}}
	if !reflect.DeepEqual(publisher.published, expected) {
		t.Fatalf("unexpected published snapshots: got=%v want=%v", publisher.published, expected)
	}
}

func TestServerPortDiscoveryDebouncesRapidChurn(t *testing.T) {
	now := time.Date(2026, 2, 26, 0, 0, 0, 0, time.UTC)
	publisher := &fakePortPublisher{}
	discovery := &ServerPortDiscovery{Publisher: publisher, DebounceWindow: 10 * time.Second, now: func() time.Time { return now }}

	if err := discovery.Observe(context.Background(), []uint16{80}); err != nil {
		t.Fatalf("observe initial failed: %v", err)
	}
	now = now.Add(1 * time.Second)
	if err := discovery.Observe(context.Background(), []uint16{81}); err != nil {
		t.Fatalf("observe churn 1 failed: %v", err)
	}
	now = now.Add(1 * time.Second)
	if err := discovery.Observe(context.Background(), []uint16{82}); err != nil {
		t.Fatalf("observe churn 2 failed: %v", err)
	}
	if len(publisher.published) != 1 {
		t.Fatalf("expected only initial publish before debounce window, got %d", len(publisher.published))
	}

	now = now.Add(10 * time.Second)
	if err := discovery.Observe(context.Background(), []uint16{82}); err != nil {
		t.Fatalf("observe flush failed: %v", err)
	}

	expected := [][]uint16{{80}, {82}}
	if !reflect.DeepEqual(publisher.published, expected) {
		t.Fatalf("unexpected published snapshots: got=%v want=%v", publisher.published, expected)
	}
}
