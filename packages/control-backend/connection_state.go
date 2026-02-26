package controlbackend

import "fmt"

type ConnectionState string

const (
	StateDisconnected ConnectionState = "DISCONNECTED"
	StateConnecting   ConnectionState = "CONNECTING"
	StateActive       ConnectionState = "ACTIVE"
	StateWarmIdle     ConnectionState = "WARM_IDLE"
	StateDraining     ConnectionState = "DRAINING"
	StateErrorBackoff ConnectionState = "ERROR_BACKOFF"
)

var allowedStateTransitions = map[ConnectionState]map[ConnectionState]struct{}{
	StateDisconnected: {
		StateConnecting: {},
	},
	StateConnecting: {
		StateActive:       {},
		StateErrorBackoff: {},
	},
	StateErrorBackoff: {
		StateConnecting: {},
	},
	StateActive: {
		StateWarmIdle: {},
		StateDraining: {},
	},
	StateWarmIdle: {
		StateActive:       {},
		StateDisconnected: {},
		StateDraining:     {},
	},
	StateDraining: {
		StateDisconnected: {},
	},
}

func ValidateConnectionTransition(from, to ConnectionState) error {
	nextStates, ok := allowedStateTransitions[from]
	if !ok {
		return fmt.Errorf("invalid from-state: %q", from)
	}

	if _, ok := nextStates[to]; !ok {
		return fmt.Errorf("invalid transition: %s -> %s", from, to)
	}

	return nil
}
