// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// AddressResolver and HostNameResolver tests
//
//go:build linux || freebsd

package avahi

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"testing"
	"time"
)

// publishTestAddress publishes a hostname/address pair and keeps it
// published until the test ends.
func publishTestAddress(t *testing.T, clnt *Client,
	hostname string, addr netip.Addr, flags PublishFlags) {

	t.Helper()

	egrp, err := NewEntryGroup(clnt)
	if err != nil {
		t.Fatalf("NewEntryGroup: %s", err)
	}
	t.Cleanup(egrp.Close)

	rec := &EntryGroupAddress{
		IfIdx:    IfIndexUnspec,
		Proto:    ProtocolUnspec,
		Hostname: hostname,
		Addr:     addr,
	}

	if err := egrp.AddAddress(rec, flags); err != nil {
		t.Fatalf("AddAddress: %s", err)
	}

	if err := egrp.Commit(); err != nil {
		t.Fatalf("Commit: %s", err)
	}
}

// TestAddressResolverFindsPublishedAddress verifies reverse resolving
// of a published address (192.0.2.0/24 is reserved for documentation).
func TestAddressResolverFindsPublishedAddress(t *testing.T) {
	clnt := newTestClient(t)
	t.Cleanup(clnt.Close)

	addr := netip.MustParseAddr("192.0.2.78")
	name := testName("go-avahi-addr") + ".local"
	publishTestAddress(t, clnt, name, addr, 0)

	resolver, err := NewAddressResolver(clnt, IfIndexUnspec,
		ProtocolUnspec, addr, 0)
	if err != nil {
		t.Fatalf("NewAddressResolver: %s", err)
	}
	defer resolver.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for {
		evnt, err := resolver.Get(ctx)
		if err != nil {
			t.Fatalf("address %s was not resolved: %s", addr, err)
		}

		if evnt == nil {
			t.Fatal("resolver closed unexpectedly")
		}

		if evnt.Event != ResolverFound {
			continue // Failure may precede a successful result
		}

		if evnt.Addr != addr {
			t.Errorf("Addr: got %s, want %s", evnt.Addr, addr)
		}

		if !strings.EqualFold(evnt.Hostname, name) {
			t.Errorf("Hostname: got %q, want %q", evnt.Hostname, name)
		}

		return
	}
}

// TestAddressResolverInvalidAddress verifies rejection of the
// zero netip.Addr.
func TestAddressResolverInvalidAddress(t *testing.T) {
	clnt := newTestClient(t)
	t.Cleanup(clnt.Close)

	resolver, err := NewAddressResolver(clnt, IfIndexUnspec,
		ProtocolUnspec, netip.Addr{}, 0)
	if err == nil {
		resolver.Close()
		t.Fatal("expected error")
	}

	if !errors.Is(err, ErrInvalidAddress) {
		t.Errorf("got error %v, want ErrInvalidAddress", err)
	}
}

// TestHostNameResolverFindsPublishedHost verifies resolving of a
// published hostname/address pair.
func TestHostNameResolverFindsPublishedHost(t *testing.T) {
	clnt := newTestClient(t)
	t.Cleanup(clnt.Close)

	addr := netip.MustParseAddr("192.0.2.77")
	name := testName("go-avahi-host") + ".local"
	publishTestAddress(t, clnt, name, addr, PublishNoReverse)

	resolver, err := NewHostNameResolver(clnt, IfIndexUnspec,
		ProtocolUnspec, name, ProtocolIP4, 0)
	if err != nil {
		t.Fatalf("NewHostNameResolver: %s", err)
	}
	defer resolver.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for {
		evnt, err := resolver.Get(ctx)
		if err != nil {
			t.Fatalf("host %q was not resolved: %s", name, err)
		}

		if evnt == nil {
			t.Fatal("resolver closed unexpectedly")
		}

		if evnt.Event != ResolverFound {
			continue // Failure may precede a successful result
		}

		if evnt.Addr != addr {
			t.Errorf("Addr: got %s, want %s", evnt.Addr, addr)
		}

		if !strings.EqualFold(evnt.Hostname, name) {
			t.Errorf("Hostname: got %q, want %q", evnt.Hostname, name)
		}

		return
	}
}

// TestHostNameResolverLoopbackShortcut verifies the built-in resolving
// of "localhost", which doesn't involve the Avahi daemon.
func TestHostNameResolverLoopbackShortcut(t *testing.T) {
	loopback, err := Loopback()
	if err != nil {
		t.Skipf("no loopback interface: %s", err)
	}

	clnt := newTestClient(t)
	t.Cleanup(clnt.Close)

	tests := []struct {
		name  string
		proto Protocol
		want  netip.Addr
	}{
		{"IP4", ProtocolIP4, loopbackIP4},
		{"IP6", ProtocolIP6, loopbackIP6},
		{"Unspec", ProtocolUnspec, loopbackIP6}, // Avahi treats it as IP6
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolver, err := NewHostNameResolver(clnt, loopback, tt.proto,
				"localhost", ProtocolUnspec, LookupUseMulticast)
			if err != nil {
				t.Fatalf("NewHostNameResolver: %s", err)
			}
			defer resolver.Close()

			ctx, cancel := context.WithTimeout(
				context.Background(), 5*time.Second)
			defer cancel()

			evnt, err := resolver.Get(ctx)
			if err != nil || evnt == nil {
				t.Fatalf("Get: got (%v, %v)", evnt, err)
			}

			if evnt.Event != ResolverFound {
				t.Errorf("Event: got %s, want %s",
					evnt.Event, ResolverFound)
			}

			if evnt.Addr != tt.want {
				t.Errorf("Addr: got %s, want %s", evnt.Addr, tt.want)
			}

			if evnt.Hostname != "localhost" {
				t.Errorf("Hostname: got %q", evnt.Hostname)
			}

			if evnt.IfIdx != loopback {
				t.Errorf("IfIdx: got %d, want %d", evnt.IfIdx, loopback)
			}
		})
	}
}

// TestHostNameResolverLoopbackInvalidProtocol verifies that the
// "localhost" shortcut rejects an invalid protocol.
func TestHostNameResolverLoopbackInvalidProtocol(t *testing.T) {
	loopback, err := Loopback()
	if err != nil {
		t.Skipf("no loopback interface: %s", err)
	}

	clnt := newTestClient(t)
	t.Cleanup(clnt.Close)

	resolver, err := NewHostNameResolver(clnt, loopback, Protocol(99),
		"localhost", ProtocolUnspec, LookupUseMulticast)
	if err == nil {
		resolver.Close()
		t.Fatal("expected error")
	}

	if !errors.Is(err, ErrInvalidProtocol) {
		t.Errorf("got error %v, want ErrInvalidProtocol", err)
	}
}
