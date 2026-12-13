// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// Unit tests for BrowserEvent string formatting
//
//go:build linux || freebsd

package avahi

import "testing"

// TestBrowserEventString verifies names of known and unknown events.
func TestBrowserEventString(t *testing.T) {
	tests := []struct {
		event BrowserEvent
		want  string
	}{
		{BrowserNew, "BrowserNew"},
		{BrowserRemove, "BrowserRemove"},
		{BrowserCacheExhausted, "BrowserCacheExhausted"},
		{BrowserAllForNow, "BrowserAllForNow"},
		{BrowserFailure, "BrowserFailure"},
		{BrowserEvent(12345), "UNKNOWN 12345"},
		{BrowserEvent(-1), "UNKNOWN -1"},
	}

	for _, tt := range tests {
		if got := tt.event.String(); got != tt.want {
			t.Errorf("BrowserEvent(%d): got %q, want %q",
				int(tt.event), got, tt.want)
		}
	}
}

// TestBrowserEventNamesUnique verifies that every known event
// has its own distinct name.
func TestBrowserEventNamesUnique(t *testing.T) {
	seen := make(map[string]BrowserEvent)
	for ev, name := range browserEventNames {
		if prev, dup := seen[name]; dup {
			t.Errorf("events %d and %d share the name %q",
				int(prev), int(ev), name)
		}
		seen[name] = ev
	}
}
