package controlbackend

import (
	"fmt"
	"regexp"
	"strings"
)

var routeKeyIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,62}$`)

func NormalizeRouteKey(key RouteKey) (RouteKey, error) {
	normalized := RouteKey{
		OrgID:        normalizeID(key.OrgID),
		NetworkID:    normalizeID(key.NetworkID),
		ServerNodeID: normalizeID(key.ServerNodeID),
		RemotePort:   key.RemotePort,
	}

	if !routeKeyIDPattern.MatchString(normalized.OrgID) {
		return RouteKey{}, fmt.Errorf("invalid org_id: %q", key.OrgID)
	}
	if !routeKeyIDPattern.MatchString(normalized.NetworkID) {
		return RouteKey{}, fmt.Errorf("invalid network_id: %q", key.NetworkID)
	}
	if !routeKeyIDPattern.MatchString(normalized.ServerNodeID) {
		return RouteKey{}, fmt.Errorf("invalid server_node_id: %q", key.ServerNodeID)
	}
	if normalized.RemotePort == 0 {
		return RouteKey{}, fmt.Errorf("invalid remote_port: %d", normalized.RemotePort)
	}

	return normalized, nil
}

func CanonicalRouteKey(key RouteKey) (string, error) {
	normalized, err := NormalizeRouteKey(key)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"%s/%s/%s/%d",
		normalized.OrgID,
		normalized.NetworkID,
		normalized.ServerNodeID,
		normalized.RemotePort,
	), nil
}

func normalizeID(v string) string {
	return strings.ToLower(strings.TrimSpace(v))
}
