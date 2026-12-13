// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// Unit tests for ResolverEvent string formatting
//
//go:build linux || freebsd

package avahi

import "testing"

// TestResolverEventString verifies names of known and unknown events.
func TestResolverEventString(t *testing.T) {
	tests := []struct {
		event ResolverEvent
		want  string
	}{
		{ResolverFound, "ResolverFound"},
		{ResolverFailure, "ResolverFailure"},
		{ResolverEvent(12345), "UNKNOWN 12345"},
		{ResolverEvent(-1), "UNKNOWN -1"},
	}

	for _, tt := range tests {
		if got := tt.event.String(); got != tt.want {
			t.Errorf("ResolverEvent(%d): got %q, want %q",
				int(tt.event), got, tt.want)
		}
	}
}
