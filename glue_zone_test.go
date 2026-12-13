// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// Unit tests for zoneName
//
//go:build linux || freebsd

package avahi

import (
	"net"
	"strconv"
	"testing"
)

// TestZoneName verifies that zoneName returns real interface names
// for existing interfaces.
func TestZoneName(t *testing.T) {
	ifaces, err := net.Interfaces()
	if err != nil {
		t.Skipf("net.Interfaces: %v", err)
	}

	if len(ifaces) == 0 {
		t.Skip("no network interfaces")
	}

	for _, iface := range ifaces {
		got := zoneName(IfIndex(iface.Index))
		if got != iface.Name {
			t.Errorf("zoneName(%d): got %q, want %q",
				iface.Index, got, iface.Name)
		}
	}
}

// TestZoneNameFallback verifies that zoneName falls back to the
// numeric name when the interface index doesn't exist.
func TestZoneNameFallback(t *testing.T) {
	const idx = 1 << 30 // far above any real interface index

	got := zoneName(IfIndex(idx))
	want := strconv.Itoa(idx)
	if got != want {
		t.Errorf("zoneName(%d): got %q, want %q", idx, got, want)
	}
}
