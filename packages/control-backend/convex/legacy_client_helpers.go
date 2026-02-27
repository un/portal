package convex

import (
	convexclient "github.com/portal/convex-go-client"
	controlbackend "github.com/un/portal/packages/control-backend"
)

func toClientRouteKey(key controlbackend.RouteKey) convexclient.RouteKey {
	return convexclient.RouteKey{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort}
}

func fromClientRouteKey(key convexclient.RouteKey) controlbackend.RouteKey {
	return controlbackend.RouteKey{OrgID: key.OrgID, NetworkID: key.NetworkID, ServerNodeID: key.ServerNodeID, RemotePort: key.RemotePort}
}
