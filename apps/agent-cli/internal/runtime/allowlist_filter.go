package runtime

import "context"

type PortAllowlist struct {
	NetworkPorts []uint16
	NodePorts    []uint16
}

func (a PortAllowlist) Filter(ports []uint16) []uint16 {
	candidates := normalizePorts(ports)
	if len(candidates) == 0 {
		return candidates
	}

	networkSet := toPortSet(a.NetworkPorts)
	nodeSet := toPortSet(a.NodePorts)

	filtered := make([]uint16, 0, len(candidates))
	for _, port := range candidates {
		if len(networkSet) > 0 {
			if _, ok := networkSet[port]; !ok {
				continue
			}
		}
		if len(nodeSet) > 0 {
			if _, ok := nodeSet[port]; !ok {
				continue
			}
		}
		filtered = append(filtered, port)
	}

	return filtered
}

type AllowlistFilteringPublisher struct {
	Allowlist PortAllowlist
	Next      ServerPortPublisher
}

func (p *AllowlistFilteringPublisher) PublishCandidatePorts(ctx context.Context, ports []uint16) error {
	if p == nil || p.Next == nil {
		return nil
	}
	return p.Next.PublishCandidatePorts(ctx, p.Allowlist.Filter(ports))
}

func toPortSet(ports []uint16) map[uint16]struct{} {
	if len(ports) == 0 {
		return nil
	}
	set := map[uint16]struct{}{}
	for _, port := range ports {
		if port == 0 {
			continue
		}
		set[port] = struct{}{}
	}
	return set
}
