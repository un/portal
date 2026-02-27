package convex

import (
	"errors"

	convexclient "github.com/remcode/convex-go-client"
	controlbackend "github.com/remcode/l4-tunnel/packages/control-backend"
)

func toClientErr(err error) error {
	if err == nil {
		return nil
	}

	var backendErr *controlbackend.BackendError
	if errors.As(err, &backendErr) {
		return convexclient.NewError(mapBackendCode(backendErr.Code), backendErr.Message, backendErr)
	}

	return convexclient.NewError(convexclient.ErrorUnknown, "backend failure", err)
}

func mapBackendCode(code controlbackend.ErrorCode) convexclient.ErrorCode {
	switch code {
	case controlbackend.ErrorAuthInvalidToken:
		return convexclient.ErrorAuthInvalidToken
	case controlbackend.ErrorPolicyDenied:
		return convexclient.ErrorPolicyDenied
	case controlbackend.ErrorRouteNotFound:
		return convexclient.ErrorRouteNotFound
	case controlbackend.ErrorLeaseExpired:
		return convexclient.ErrorLeaseExpired
	case controlbackend.ErrorUnavailable:
		return convexclient.ErrorUnavailable
	default:
		return convexclient.ErrorUnknown
	}
}

func toBackendScope(scope convexclient.SubscriptionScope) controlbackend.SubscriptionScope {
	return controlbackend.SubscriptionScope{OrgID: scope.OrgID, NetworkID: scope.NetworkID, NodeID: scope.NodeID}
}

func toBackendActivePort(port convexclient.ActivePort) controlbackend.ActivePort {
	return controlbackend.ActivePort{Key: fromClientRouteKey(port.Key), Advertiser: port.Advertiser, LeaseID: port.LeaseID}
}

func toBackendLeaseRenewal(renewal convexclient.LeaseRenewal) controlbackend.LeaseRenewal {
	return controlbackend.LeaseRenewal{LeaseID: renewal.LeaseID, NodeID: renewal.NodeID, TTLSecond: renewal.TTLSecond}
}
