// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// Unit tests for ClientState string formatting
//
//go:build linux || freebsd

package avahi

import "testing"

// TestClientStateString verifies names of known and unknown states.
func TestClientStateString(t *testing.T) {
	tests := []struct {
		state ClientState
		want  string
	}{
		{ClientStateRegistering, "registering"},
		{ClientStateRunning, "running"},
		{ClientStateCollision, "collision"},
		{ClientStateFailure, "failure"},
		{ClientStateConnecting, "connecting"},
		{ClientState(12345), "UNKNOWN 12345"},
		{ClientState(-1), "UNKNOWN -1"},
	}

	for _, tt := range tests {
		if got := tt.state.String(); got != tt.want {
			t.Errorf("ClientState(%d): got %q, want %q",
				int(tt.state), got, tt.want)
		}
	}
}
