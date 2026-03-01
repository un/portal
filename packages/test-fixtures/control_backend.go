package testfixtures

import controlbackend "github.com/un/portal/packages/control-backend"

type IdentityRecord struct {
	Token    string
	Identity controlbackend.Identity
}

type PolicyRecord struct {
	Subject string
	Key     controlbackend.RouteKey
	Policy  controlbackend.Policy
}

type EnrollmentRecord struct {
	NodeID   string
	Enrolled bool
}

type ControlBackendSeed struct {
	Name        string
	Users       []IdentityRecord
	Networks    []string
	Nodes       []string
	Routes      []controlbackend.RouteMapping
	Policies    []PolicyRecord
	ActivePorts []controlbackend.ActivePort
	Leases      []controlbackend.Lease
	Enrollments []EnrollmentRecord
	Events      []controlbackend.Event
}

func HappyPathControlBackendSeed() ControlBackendSeed {
	org := "org_01"
	network := "net_01"
	node := "node_01"
	key := controlbackend.RouteKey{
		OrgID:        org,
		NetworkID:    network,
		ServerNodeID: node,
		RemotePort:   3000,
	}

	return ControlBackendSeed{
		Name:     "happy-path",
		Networks: []string{org + "/" + network},
		Nodes:    []string{org + "/" + network + "/" + node},
		Users: []IdentityRecord{
			{Token: "token_valid", Identity: controlbackend.Identity{OrgID: org, Subject: "subject_a", NodeID: node}},
			{Token: "token_viewer", Identity: controlbackend.Identity{OrgID: org, Subject: "subject_viewer", NodeID: "node_02"}},
		},
		Routes: []controlbackend.RouteMapping{
			{Key: key, TargetID: "svc_ssh", LeaseID: "lease_01", IsEnabled: true},
		},
		Policies: []PolicyRecord{
			{Subject: "subject_a", Key: key, Policy: controlbackend.Policy{Allow: true, Scope: "network"}},
			{Subject: "subject_viewer", Key: key, Policy: controlbackend.Policy{Allow: false, Scope: "network"}},
		},
		ActivePorts: []controlbackend.ActivePort{
			{Key: key, Advertiser: node, LeaseID: "lease_01"},
		},
		Leases: []controlbackend.Lease{
			{LeaseID: "lease_01", ExpiresAtMS: 30000},
		},
		Enrollments: []EnrollmentRecord{
			{NodeID: node, Enrolled: true},
		},
		Events: []controlbackend.Event{
			{Topic: "seed.loaded", Version: "1"},
		},
	}
}

func FailureInvalidRouteControlBackendSeed() ControlBackendSeed {
	seed := HappyPathControlBackendSeed()
	seed.Name = "failure-invalid-route"
	seed.Routes = append(seed.Routes, controlbackend.RouteMapping{
		Key: controlbackend.RouteKey{OrgID: "org_01", NetworkID: "bad network", ServerNodeID: "node_09", RemotePort: 8080},
	})
	return seed
}

func FailureCrossTenantPolicyControlBackendSeed() ControlBackendSeed {
	seed := HappyPathControlBackendSeed()
	seed.Name = "failure-cross-tenant-policy"
	seed.Users = append(seed.Users, IdentityRecord{
		Token:    "token_other_org",
		Identity: controlbackend.Identity{OrgID: "org_02", Subject: "subject_intruder", NodeID: "node_77"},
	})
	seed.Networks = append(seed.Networks, "org_02/net_02")
	seed.Nodes = append(seed.Nodes, "org_02/net_02/node_77")
	return seed
}

func FailureAuthRevokedControlBackendSeed() ControlBackendSeed {
	seed := HappyPathControlBackendSeed()
	seed.Name = "failure-auth-revoked"
	seed.Users = []IdentityRecord{
		{Token: "token_rotated", Identity: controlbackend.Identity{OrgID: "org_01", Subject: "subject_a", NodeID: "node_01"}},
		{Token: "token_viewer", Identity: controlbackend.Identity{OrgID: "org_01", Subject: "subject_viewer", NodeID: "node_02"}},
	}
	seed.Events = append(seed.Events,
		controlbackend.Event{Topic: "token.revoke", Version: "2"},
	)
	return seed
}

func FailureEnrollmentMisuseControlBackendSeed() ControlBackendSeed {
	seed := HappyPathControlBackendSeed()
	seed.Name = "failure-enrollment-misuse"
	seed.Enrollments = []EnrollmentRecord{{NodeID: "node_01", Enrolled: false}}
	seed.Events = append(seed.Events,
		controlbackend.Event{Topic: "enrollment.update", Version: "2"},
	)
	return seed
}

func PolicyRevokeControlBackendSeed() ControlBackendSeed {
	seed := HappyPathControlBackendSeed()
	seed.Name = "policy-revoke"
	for i := range seed.Policies {
		if seed.Policies[i].Subject == "subject_a" {
			seed.Policies[i].Policy = controlbackend.Policy{Allow: false, Scope: "network"}
		}
	}
	seed.Events = append(seed.Events,
		controlbackend.Event{Topic: "policy.change", Version: "2"},
		controlbackend.Event{Topic: "token.revoke", Version: "3"},
	)
	return seed
}

func StatusDiagnosticsControlBackendSeed() ControlBackendSeed {
	seed := HappyPathControlBackendSeed()
	seed.Name = "status-diagnostics"
	seed.Events = append(seed.Events,
		controlbackend.Event{Topic: "audit.event.v1", Version: "2", Payload: []byte(`{"reason":"policy_denied","detail":"access_token=tok_live_123"}`)},
		controlbackend.Event{Topic: "agent.diagnostics.bundle", Version: "3", Payload: []byte(`{"schema_version":"agent.diagnostics.v1"}`)},
	)
	return seed
}
