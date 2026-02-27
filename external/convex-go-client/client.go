package convexclient

import "context"

type Transport interface {
	Query(ctx context.Context, name string, req any, resp any) error
	Mutation(ctx context.Context, name string, req any, resp any) error
	Subscribe(ctx context.Context, name string, req any) (<-chan Event, error)
}

type Client struct {
	transport Transport
}

type ValidateSessionRequest struct {
	Token string `json:"token"`
}

type MappingRequest struct {
	Token string   `json:"token"`
	Key   RouteKey `json:"key"`
}

type ListMappingRequest struct {
	Token     string `json:"token"`
	OrgID     string `json:"org_id"`
	NetworkID string `json:"network_id"`
}

type ActivePortUpsertRequest struct {
	Token string     `json:"token"`
	Port  ActivePort `json:"port"`
}

type ActivePortDeleteRequest struct {
	Token      string   `json:"token"`
	Key        RouteKey `json:"key"`
	Advertiser string   `json:"advertiser"`
}

type ListActivePortRequest struct {
	Token string            `json:"token"`
	Scope SubscriptionScope `json:"scope"`
}

type LeaseRenewRequest struct {
	Token   string       `json:"token"`
	OrgID   string       `json:"org_id"`
	Renewal LeaseRenewal `json:"renewal"`
}

type PolicyPublishRequest struct {
	Token string   `json:"token"`
	Key   RouteKey `json:"key"`
}

type TokenRevocationPublishRequest struct {
	Token string            `json:"token"`
	Scope SubscriptionScope `json:"scope"`
}

type SubscribeRequest struct {
	Token  string            `json:"token"`
	Scope  SubscriptionScope `json:"scope"`
	Cursor string            `json:"cursor"`
}

func NewClient(transport Transport) *Client {
	return &Client{transport: transport}
}

func (c *Client) ValidateSession(ctx context.Context, token string) (Identity, error) {
	resp := Identity{}
	err := c.transport.Query(ctx, "auth.validateSession", ValidateSessionRequest{Token: token}, &resp)
	if err != nil {
		return Identity{}, mapErr(err)
	}
	return resp, nil
}

func (c *Client) QueryMapping(ctx context.Context, token string, key RouteKey) (RouteMapping, error) {
	resp := RouteMapping{}
	err := c.transport.Query(ctx, "mapping.get", MappingRequest{Token: token, Key: key}, &resp)
	if err != nil {
		return RouteMapping{}, mapErr(err)
	}
	return resp, nil
}

func (c *Client) ListMappingsByNetwork(ctx context.Context, token, orgID, networkID string) ([]RouteMapping, error) {
	resp := []RouteMapping{}
	err := c.transport.Query(ctx, "mapping.listByNetwork", ListMappingRequest{Token: token, OrgID: orgID, NetworkID: networkID}, &resp)
	if err != nil {
		return nil, mapErr(err)
	}
	return resp, nil
}

func (c *Client) QueryPolicy(ctx context.Context, token string, key RouteKey) (Policy, error) {
	resp := Policy{}
	err := c.transport.Query(ctx, "policy.get", MappingRequest{Token: token, Key: key}, &resp)
	if err != nil {
		return Policy{}, mapErr(err)
	}
	return resp, nil
}

func (c *Client) UpsertActivePort(ctx context.Context, token string, port ActivePort) error {
	return mapErr(c.transport.Mutation(ctx, "activePort.upsert", ActivePortUpsertRequest{Token: token, Port: port}, nil))
}

func (c *Client) DeleteActivePort(ctx context.Context, token string, key RouteKey, advertiser string) error {
	return mapErr(c.transport.Mutation(ctx, "activePort.delete", ActivePortDeleteRequest{Token: token, Key: key, Advertiser: advertiser}, nil))
}

func (c *Client) ListActivePorts(ctx context.Context, token string, scope SubscriptionScope) ([]ActivePort, error) {
	resp := []ActivePort{}
	err := c.transport.Query(ctx, "activePort.list", ListActivePortRequest{Token: token, Scope: scope}, &resp)
	if err != nil {
		return nil, mapErr(err)
	}
	return resp, nil
}

func (c *Client) RenewLease(ctx context.Context, token, orgID string, renewal LeaseRenewal) (Lease, error) {
	resp := Lease{}
	err := c.transport.Mutation(ctx, "lease.renew", LeaseRenewRequest{Token: token, OrgID: orgID, Renewal: renewal}, &resp)
	if err != nil {
		return Lease{}, mapErr(err)
	}
	return resp, nil
}

func (c *Client) PublishPolicyChange(ctx context.Context, token string, key RouteKey) error {
	return mapErr(c.transport.Mutation(ctx, "policy.publishChange", PolicyPublishRequest{Token: token, Key: key}, nil))
}

func (c *Client) PublishTokenRevocation(ctx context.Context, token string, scope SubscriptionScope) error {
	return mapErr(c.transport.Mutation(ctx, "auth.publishTokenRevocation", TokenRevocationPublishRequest{Token: token, Scope: scope}, nil))
}

func (c *Client) Subscribe(ctx context.Context, token string, scope SubscriptionScope, cursor string) (<-chan Event, error) {
	stream, err := c.transport.Subscribe(ctx, "events.subscribe", SubscribeRequest{Token: token, Scope: scope, Cursor: cursor})
	if err != nil {
		return nil, mapErr(err)
	}
	return stream, nil
}
