package runtime

import (
	"context"
	"reflect"
	"testing"

	"github.com/un/portal/apps/agent-cli/internal/enroll"
	controlbackend "github.com/un/portal/packages/control-backend"
)

type captureActiveWriter struct {
	upserts []uint16
	deletes []uint16
}

func (w *captureActiveWriter) UpsertActivePort(_ context.Context, activePort controlbackend.ActivePort) error {
	w.upserts = append(w.upserts, activePort.Key.RemotePort)
	return nil
}

func (w *captureActiveWriter) DeleteActivePort(_ context.Context, key controlbackend.RouteKey, _ string) error {
	w.deletes = append(w.deletes, key.RemotePort)
	return nil
}

func (w *captureActiveWriter) ListActivePorts(_ context.Context, _ controlbackend.SubscriptionScope) ([]controlbackend.ActivePort, error) {
	return nil, nil
}

func TestBackendPortPublisherUpsertsAndDeletesDiffs(t *testing.T) {
	writer := &captureActiveWriter{}
	publisher := NewBackendPortPublisher(writer, enroll.NodeIdentity{NodeID: "node-1", OrgID: "org-1", NetworkID: "net-1"})

	if err := publisher.PublishCandidatePorts(context.Background(), []uint16{443, 80}); err != nil {
		t.Fatalf("first publish failed: %v", err)
	}
	if err := publisher.PublishCandidatePorts(context.Background(), []uint16{443}); err != nil {
		t.Fatalf("second publish failed: %v", err)
	}

	if !reflect.DeepEqual(writer.upserts, []uint16{80, 443}) {
		t.Fatalf("unexpected upserts: %v", writer.upserts)
	}
	if !reflect.DeepEqual(writer.deletes, []uint16{80}) {
		t.Fatalf("unexpected deletes: %v", writer.deletes)
	}
}

func TestParsePortList(t *testing.T) {
	ports, err := ParsePortList("8080, 443,8080")
	if err != nil {
		t.Fatalf("parse port list failed: %v", err)
	}
	if !reflect.DeepEqual(ports, []uint16{443, 8080}) {
		t.Fatalf("unexpected parsed ports: %v", ports)
	}
}
