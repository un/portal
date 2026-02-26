package enroll

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

type NodeIdentity struct {
	NodeID    string `json:"node_id"`
	OrgID     string `json:"org_id"`
	NetworkID string `json:"network_id"`
}

type Provider interface {
	ExchangeBootstrap(ctx context.Context, bootstrapToken string) (NodeIdentity, error)
}

type DemoProvider struct {
	mu       sync.Mutex
	consumed map[string]bool
}

func NewDemoProvider() *DemoProvider {
	return &DemoProvider{consumed: map[string]bool{}}
}

func (p *DemoProvider) ExchangeBootstrap(_ context.Context, bootstrapToken string) (NodeIdentity, error) {
	bootstrapToken = strings.TrimSpace(bootstrapToken)
	if bootstrapToken == "" {
		return NodeIdentity{}, fmt.Errorf("bootstrap token is required")
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.consumed[bootstrapToken] {
		return NodeIdentity{}, fmt.Errorf("bootstrap token already consumed")
	}
	if bootstrapToken != "demo-bootstrap" {
		return NodeIdentity{}, fmt.Errorf("bootstrap token invalid")
	}

	p.consumed[bootstrapToken] = true
	return NodeIdentity{NodeID: "node-demo", OrgID: "org-demo", NetworkID: "network-demo"}, nil
}
