package convex

import controlbackend "github.com/un/portal/packages/control-backend"

type routeKeyDTO struct {
	OrgID        string `json:"org_id"`
	NetworkID    string `json:"network_id"`
	ServerNodeID string `json:"server_node_id"`
	RemotePort   uint16 `json:"remote_port"`
}

type subscriptionScopeDTO struct {
	OrgID     string `json:"org_id"`
	NetworkID string `json:"network_id"`
	NodeID    string `json:"node_id"`
}

type identityDTO struct {
	OrgID   string `json:"org_id"`
	NodeID  string `json:"node_id"`
	Subject string `json:"subject"`
}

type routeMappingDTO struct {
	Key       routeKeyDTO `json:"key"`
	TargetID  string      `json:"target_id"`
	LeaseID   string      `json:"lease_id"`
	IsEnabled bool        `json:"is_enabled"`
}

type policyDTO struct {
	Allow bool   `json:"allow"`
	Scope string `json:"scope"`
}

type activePortDTO struct {
	Key        routeKeyDTO `json:"key"`
	Advertiser string      `json:"advertiser"`
	LeaseID    string      `json:"lease_id"`
}

type leaseRenewalDTO struct {
	LeaseID   string `json:"lease_id"`
	NodeID    string `json:"node_id"`
	TTLSecond int64  `json:"ttl_second"`
}

type leaseDTO struct {
	LeaseID     string `json:"lease_id"`
	ExpiresAtMS int64  `json:"expires_at_ms"`
}

type eventDTO struct {
	Topic         string `json:"topic"`
	Version       string `json:"version"`
	PayloadBase64 string `json:"payload_base64"`
}

type validateSessionRequestDTO struct {
	Token string `json:"token"`
}

type mappingRequestDTO struct {
	Token string      `json:"token"`
	Key   routeKeyDTO `json:"key"`
}

type listMappingRequestDTO struct {
	Token     string `json:"token"`
	OrgID     string `json:"org_id"`
	NetworkID string `json:"network_id"`
}

type activePortUpsertRequestDTO struct {
	Token string        `json:"token"`
	Port  activePortDTO `json:"port"`
}

type activePortDeleteRequestDTO struct {
	Token      string      `json:"token"`
	Key        routeKeyDTO `json:"key"`
	Advertiser string      `json:"advertiser"`
}

type listActivePortRequestDTO struct {
	Token string               `json:"token"`
	Scope subscriptionScopeDTO `json:"scope"`
}

type leaseRenewRequestDTO struct {
	Token   string          `json:"token"`
	OrgID   string          `json:"org_id"`
	Renewal leaseRenewalDTO `json:"renewal"`
}

type tokenRevocationPublishRequestDTO struct {
	Token string               `json:"token"`
	Scope subscriptionScopeDTO `json:"scope"`
}

type subscribeRequestDTO struct {
	Token  string               `json:"token"`
	Scope  subscriptionScopeDTO `json:"scope"`
	Cursor string               `json:"cursor"`
}

func toRouteKeyDTO(key controlbackend.RouteKey) routeKeyDTO {
	return routeKeyDTO{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort}
}

func fromRouteKeyDTO(key routeKeyDTO) controlbackend.RouteKey {
	return controlbackend.RouteKey{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort}
}

func toScopeDTO(scope controlbackend.SubscriptionScope) subscriptionScopeDTO {
	return subscriptionScopeDTO{OrgID: scope.OrgID, NetworkID: scope.NetworkID, NodeID: scope.NodeID}
}

func fromIdentityDTO(identity identityDTO) controlbackend.Identity {
	return controlbackend.Identity{OrgID: identity.OrgID, NodeID: identity.NodeID, Subject: identity.Subject}
}

func fromRouteMappingDTO(mapping routeMappingDTO) controlbackend.RouteMapping {
	return controlbackend.RouteMapping{Key: fromRouteKeyDTO(mapping.Key), TargetID: mapping.TargetID, LeaseID: mapping.LeaseID, IsEnabled: mapping.IsEnabled}
}

func fromPolicyDTO(policy policyDTO) controlbackend.Policy {
	return controlbackend.Policy{Allow: policy.Allow, Scope: policy.Scope}
}

func toActivePortDTO(port controlbackend.ActivePort) activePortDTO {
	return activePortDTO{Key: toRouteKeyDTO(port.Key), Advertiser: port.Advertiser, LeaseID: port.LeaseID}
}

func fromActivePortDTO(port activePortDTO) controlbackend.ActivePort {
	return controlbackend.ActivePort{Key: fromRouteKeyDTO(port.Key), Advertiser: port.Advertiser, LeaseID: port.LeaseID}
}

func toLeaseRenewalDTO(renewal controlbackend.LeaseRenewal) leaseRenewalDTO {
	return leaseRenewalDTO{LeaseID: renewal.LeaseID, NodeID: renewal.NodeID, TTLSecond: renewal.TTLSecond}
}

func fromLeaseDTO(lease leaseDTO) controlbackend.Lease {
	return controlbackend.Lease{LeaseID: lease.LeaseID, ExpiresAtMS: lease.ExpiresAtMS}
}
