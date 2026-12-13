// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// Unit tests for EntryGroupState string formatting
//
//go:build linux || freebsd

package avahi

import "testing"

// TestEntryGroupStateString verifies names of known and unknown states.
func TestEntryGroupStateString(t *testing.T) {
	tests := []struct {
		state EntryGroupState
		want  string
	}{
		{EntryGroupStateUncommited, "uncommitted"},
		{EntryGroupStateRegistering, "registering"},
		{EntryGroupStateEstablished, "established"},
		{EntryGroupStateCollision, "collision"},
		{EntryGroupStateFailure, "failure"},
		{EntryGroupState(12345), "UNKNOWN 12345"},
		{EntryGroupState(-1), "UNKNOWN -1"},
	}

	for _, tt := range tests {
		if got := tt.state.String(); got != tt.want {
			t.Errorf("EntryGroupState(%d): got %q, want %q",
				int(tt.state), got, tt.want)
		}
	}
}
