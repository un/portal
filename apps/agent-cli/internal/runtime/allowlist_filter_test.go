package runtime

import (
	"context"
	"reflect"
	"testing"
)

func TestPortAllowlistFilterDeniesNonAllowlistedPorts(t *testing.T) {
	allowlist := PortAllowlist{NetworkPorts: []uint16{80, 443}, NodePorts: []uint16{80}}
	filtered := allowlist.Filter([]uint16{22, 80, 443})
	expected := []uint16{80}
	if !reflect.DeepEqual(filtered, expected) {
		t.Fatalf("unexpected filtered ports: got=%v want=%v", filtered, expected)
	}
}

func TestAllowlistFilteringPublisherPublishesOnlyAllowed(t *testing.T) {
	publisher := &fakePortPublisher{}
	filtering := &AllowlistFilteringPublisher{
		Allowlist: PortAllowlist{NetworkPorts: []uint16{8080, 8443}, NodePorts: []uint16{8080}},
		Next:      publisher,
	}

	if err := filtering.PublishCandidatePorts(context.Background(), []uint16{22, 8080, 8443}); err != nil {
		t.Fatalf("publish failed: %v", err)
	}

	expected := [][]uint16{{8080}}
	if !reflect.DeepEqual(publisher.published, expected) {
		t.Fatalf("unexpected published ports: got=%v want=%v", publisher.published, expected)
	}
}

func TestPortAllowlistFilterAllowsAllWhenPolicyEmpty(t *testing.T) {
	allowlist := PortAllowlist{}
	filtered := allowlist.Filter([]uint16{8080, 22})
	expected := []uint16{22, 8080}
	if !reflect.DeepEqual(filtered, expected) {
		t.Fatalf("unexpected filtered ports: got=%v want=%v", filtered, expected)
	}
}
