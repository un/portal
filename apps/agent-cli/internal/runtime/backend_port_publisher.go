package runtime

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/un/portal/apps/agent-cli/internal/enroll"
	controlbackend "github.com/un/portal/packages/control-backend"
)

type BackendPortPublisher struct {
	Backend  controlbackend.ActivePortWriter
	Identity enroll.NodeIdentity

	mu   sync.Mutex
	last map[uint16]struct{}
}

func NewBackendPortPublisher(backend controlbackend.ActivePortWriter, identity enroll.NodeIdentity) *BackendPortPublisher {
	return &BackendPortPublisher{Backend: backend, Identity: identity, last: map[uint16]struct{}{}}
}

func (p *BackendPortPublisher) PublishCandidatePorts(ctx context.Context, ports []uint16) error {
	if p == nil || p.Backend == nil {
		return fmt.Errorf("backend publisher is not configured")
	}
	identity := normalizeIdentity(p.Identity)
	if identity.OrgID == "" || identity.NetworkID == "" || identity.NodeID == "" {
		return fmt.Errorf("backend publisher identity requires org, network, and node")
	}

	next := map[uint16]struct{}{}
	for _, port := range normalizePorts(ports) {
		next[port] = struct{}{}
	}

	p.mu.Lock()
	deletes := diffPorts(p.last, next)
	upserts := diffPorts(next, p.last)
	p.last = next
	p.mu.Unlock()

	for _, port := range upserts {
		err := p.Backend.UpsertActivePort(ctx, controlbackend.ActivePort{
			Key: controlbackend.RouteKey{
				OrgID:        identity.OrgID,
				NetworkID:    identity.NetworkID,
				ServerNodeID: identity.NodeID,
				RemotePort:   port,
			},
			Advertiser: identity.NodeID,
			LeaseID:    fmt.Sprintf("lease-%s-%d", identity.NodeID, port),
		})
		if err != nil {
			return fmt.Errorf("publish active port %d: %w", port, err)
		}
	}

	for _, port := range deletes {
		err := p.Backend.DeleteActivePort(ctx, controlbackend.RouteKey{
			OrgID:        identity.OrgID,
			NetworkID:    identity.NetworkID,
			ServerNodeID: identity.NodeID,
			RemotePort:   port,
		}, identity.NodeID)
		if err != nil {
			return fmt.Errorf("delete active port %d: %w", port, err)
		}
	}

	return nil
}

func (p *BackendPortPublisher) LeaseRenewals(ttlSeconds int64) []controlbackend.LeaseRenewal {
	if ttlSeconds <= 0 {
		ttlSeconds = 30
	}
	identity := normalizeIdentity(p.Identity)

	p.mu.Lock()
	defer p.mu.Unlock()

	renewals := make([]controlbackend.LeaseRenewal, 0, len(p.last))
	for port := range p.last {
		renewals = append(renewals, controlbackend.LeaseRenewal{
			LeaseID:   fmt.Sprintf("lease-%s-%d", identity.NodeID, port),
			NodeID:    identity.NodeID,
			TTLSecond: ttlSeconds,
		})
	}
	sort.Slice(renewals, func(i, j int) bool { return renewals[i].LeaseID < renewals[j].LeaseID })
	return renewals
}

func normalizeIdentity(identity enroll.NodeIdentity) enroll.NodeIdentity {
	return enroll.NodeIdentity{
		OrgID:     strings.ToLower(strings.TrimSpace(identity.OrgID)),
		NetworkID: strings.ToLower(strings.TrimSpace(identity.NetworkID)),
		NodeID:    strings.ToLower(strings.TrimSpace(identity.NodeID)),
	}
}

func diffPorts(a, b map[uint16]struct{}) []uint16 {
	out := make([]uint16, 0)
	for port := range a {
		if _, ok := b[port]; ok {
			continue
		}
		out = append(out, port)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
