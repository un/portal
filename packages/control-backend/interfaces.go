package controlbackend

import "context"

type RouteKey struct {
	OrgID        string
	NetworkID    string
	ServerNodeID string
	RemotePort   uint16
}

type Identity struct {
	OrgID   string
	NodeID  string
	Subject string
}

type RouteMapping struct {
	Key       RouteKey
	TargetID  string
	LeaseID   string
	IsEnabled bool
}

type Policy struct {
	Allow bool
	Scope string
}

type ActivePort struct {
	Key        RouteKey
	Advertiser string
	LeaseID    string
}

type LeaseRenewal struct {
	LeaseID   string
	NodeID    string
	TTLSecond int64
}

type Lease struct {
	LeaseID     string
	ExpiresAtMS int64
}

type SubscriptionScope struct {
	OrgID     string
	NetworkID string
	NodeID    string
}

type Event struct {
	Topic   string
	Version string
	Payload []byte
}

type AuthValidator interface {
	ValidateSession(ctx context.Context, token string) (Identity, error)
}

type MappingReader interface {
	GetRoute(ctx context.Context, key RouteKey) (RouteMapping, error)
	ListRoutesByNetwork(ctx context.Context, orgID, networkID string) ([]RouteMapping, error)
}

type PolicyReader interface {
	GetPolicy(ctx context.Context, identity Identity, key RouteKey) (Policy, error)
}

type ActivePortWriter interface {
	UpsertActivePort(ctx context.Context, activePort ActivePort) error
	DeleteActivePort(ctx context.Context, key RouteKey, advertiser string) error
	ListActivePorts(ctx context.Context, scope SubscriptionScope) ([]ActivePort, error)
}

type LeaseManager interface {
	RenewLease(ctx context.Context, renewal LeaseRenewal) (Lease, error)
	RevokeLease(ctx context.Context, leaseID string) error
}

type RealtimeSubscriber interface {
	Subscribe(ctx context.Context, scope SubscriptionScope) (<-chan Event, error)
}

type ControlBackend interface {
	AuthValidator
	MappingReader
	PolicyReader
	ActivePortWriter
	LeaseManager
	RealtimeSubscriber
}
