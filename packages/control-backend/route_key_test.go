package controlbackend

import "testing"

func TestCanonicalRouteKeyNormalizesValues(t *testing.T) {
	t.Parallel()

	key := RouteKey{
		OrgID:        " ORG_01 ",
		NetworkID:    "Net_Alpha",
		ServerNodeID: "Node_API_01",
		RemotePort:   3000,
	}

	canonical, err := CanonicalRouteKey(key)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if canonical != "org_01/net_alpha/node_api_01/3000" {
		t.Fatalf("unexpected canonical key: %s", canonical)
	}
}

func TestCanonicalRouteKeyRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	invalid := []RouteKey{
		{OrgID: "", NetworkID: "net_1", ServerNodeID: "node_1", RemotePort: 3000},
		{OrgID: "org_1", NetworkID: "net alpha", ServerNodeID: "node_1", RemotePort: 3000},
		{OrgID: "org_1", NetworkID: "net_1", ServerNodeID: "node/1", RemotePort: 3000},
		{OrgID: "org_1", NetworkID: "net_1", ServerNodeID: "node_1", RemotePort: 0},
	}

	for _, key := range invalid {
		_, err := CanonicalRouteKey(key)
		if err == nil {
			t.Fatalf("expected error for key: %+v", key)
		}
	}
}
