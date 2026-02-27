package convexclient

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
