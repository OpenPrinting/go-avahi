// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// Get method tests for browsers and resolvers
//
//go:build linux || freebsd

package avahi

import (
	"context"
	"net/netip"
	"testing"
	"time"
)

// getTestObject describes a browser or resolver under test. Its make
// function returns the object's Get method (reduced to "event is nil"
// and error) and its Close method.
type getTestObject struct {
	name string
	make func(t *testing.T, clnt *Client) (
		get func(ctx context.Context) (bool, error), cls func())
}

// getTestObjects returns browsers and resolvers, watching for things
// that don't exist, so tests don't depend on what the network contains.
func getTestObjects() []getTestObject {
	return []getTestObject{
		{"ServiceBrowser", func(t *testing.T, clnt *Client) (
			func(context.Context) (bool, error), func()) {
			b, err := NewServiceBrowser(clnt, IfIndexUnspec,
				ProtocolUnspec, "_go-avahi-none._tcp", "", 0)
			if err != nil {
				t.Fatal(err)
			}
			return func(ctx context.Context) (bool, error) {
				e, err := b.Get(ctx)
				return e == nil, err
			}, b.Close
		}},

		{"ServiceTypeBrowser", func(t *testing.T, clnt *Client) (
			func(context.Context) (bool, error), func()) {
			b, err := NewServiceTypeBrowser(clnt, IfIndexUnspec,
				ProtocolUnspec, "", 0)
			if err != nil {
				t.Fatal(err)
			}
			return func(ctx context.Context) (bool, error) {
				e, err := b.Get(ctx)
				return e == nil, err
			}, b.Close
		}},

		{"ServiceResolver", func(t *testing.T, clnt *Client) (
			func(context.Context) (bool, error), func()) {
			r, err := NewServiceResolver(clnt, IfIndexUnspec,
				ProtocolUnspec, "go-avahi-none", "_go-avahi-none._tcp",
				"local", ProtocolUnspec, 0)
			if err != nil {
				t.Fatal(err)
			}
			return func(ctx context.Context) (bool, error) {
				e, err := r.Get(ctx)
				return e == nil, err
			}, r.Close
		}},

		{"AddressResolver", func(t *testing.T, clnt *Client) (
			func(context.Context) (bool, error), func()) {
			r, err := NewAddressResolver(clnt, IfIndexUnspec,
				ProtocolUnspec, netip.MustParseAddr("192.0.2.1"), 0)
			if err != nil {
				t.Fatal(err)
			}
			return func(ctx context.Context) (bool, error) {
				e, err := r.Get(ctx)
				return e == nil, err
			}, r.Close
		}},

		{"HostNameResolver", func(t *testing.T, clnt *Client) (
			func(context.Context) (bool, error), func()) {
			r, err := NewHostNameResolver(clnt, IfIndexUnspec,
				ProtocolUnspec, "go-avahi-none.local",
				ProtocolUnspec, 0)
			if err != nil {
				t.Fatal(err)
			}
			return func(ctx context.Context) (bool, error) {
				e, err := r.Get(ctx)
				return e == nil, err
			}, r.Close
		}},

		{"RecordBrowser", func(t *testing.T, clnt *Client) (
			func(context.Context) (bool, error), func()) {
			b, err := NewRecordBrowser(clnt, IfIndexUnspec,
				ProtocolUnspec, "go-avahi-none.local",
				DNSClassIN, DNSTypeTXT, 0)
			if err != nil {
				t.Fatal(err)
			}
			return func(ctx context.Context) (bool, error) {
				e, err := b.Get(ctx)
				return e == nil, err
			}, b.Close
		}},
	}
}

// TestGetCanceled verifies that Get returns the context error when
// the context is canceled.
func TestGetCanceled(t *testing.T) {
	for _, obj := range getTestObjects() {
		t.Run(obj.name, func(t *testing.T) {
			clnt := newTestClient(t)
			t.Cleanup(clnt.Close)

			get, cls := obj.make(t, clnt)
			defer cls()

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			// An already queued event may win the select against
			// the canceled context, so consume those and retry.
			for i := 0; i < 50; i++ {
				isNil, err := get(ctx)
				if err == nil {
					time.Sleep(20 * time.Millisecond)
					continue
				}

				if err != context.Canceled || !isNil {
					t.Fatalf("got (nil=%v, %v), want (true, %v)",
						isNil, err, context.Canceled)
				}
				return
			}

			t.Fatal("Get never returned the context error")
		})
	}
}

// TestGetClosed verifies that double Close is safe, and that Get
// reports (nil, nil) once the object is closed and drained.
func TestGetClosed(t *testing.T) {
	for _, obj := range getTestObjects() {
		t.Run(obj.name, func(t *testing.T) {
			clnt := newTestClient(t)
			t.Cleanup(clnt.Close)

			get, cls := obj.make(t, clnt)
			cls()
			cls()

			ctx, cancel := context.WithTimeout(
				context.Background(), 5*time.Second)
			defer cancel()

			for {
				isNil, err := get(ctx)
				if err != nil {
					t.Fatalf("Get after Close: %s", err)
				}

				if isNil {
					return
				}
			}
		})
	}
}
