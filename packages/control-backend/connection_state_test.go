package controlbackend

import "testing"

func TestValidateConnectionTransitionAllowsDefinedEdges(t *testing.T) {
	t.Parallel()

	valid := [][2]ConnectionState{
		{StateDisconnected, StateConnecting},
		{StateConnecting, StateActive},
		{StateConnecting, StateErrorBackoff},
		{StateErrorBackoff, StateConnecting},
		{StateActive, StateWarmIdle},
		{StateActive, StateDraining},
		{StateWarmIdle, StateActive},
		{StateWarmIdle, StateDisconnected},
		{StateWarmIdle, StateDraining},
		{StateDraining, StateDisconnected},
	}

	for _, pair := range valid {
		if err := ValidateConnectionTransition(pair[0], pair[1]); err != nil {
			t.Fatalf("expected transition %s -> %s to be valid: %v", pair[0], pair[1], err)
		}
	}
}

func TestValidateConnectionTransitionRejectsInvalidEdges(t *testing.T) {
	t.Parallel()

	invalid := [][2]ConnectionState{
		{StateDisconnected, StateActive},
		{StateActive, StateDisconnected},
		{StateDraining, StateActive},
		{StateErrorBackoff, StateActive},
	}

	for _, pair := range invalid {
		if err := ValidateConnectionTransition(pair[0], pair[1]); err == nil {
			t.Fatalf("expected transition %s -> %s to be invalid", pair[0], pair[1])
		}
	}
}
