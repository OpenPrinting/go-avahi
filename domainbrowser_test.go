// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// DomainBrowser tests
//
//go:build linux || freebsd

package avahi

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestDomainBrowserTypes creates a DomainBrowser of each type and
// verifies that any event it delivers is well-formed.
//
// Whether the daemon reports domains at all depends on its configuration,
// so having no event within the timeout is not a failure.
func TestDomainBrowserTypes(t *testing.T) {
	clnt := newTestClient(t)
	defer clnt.Close()

	tests := []struct {
		name  string
		btype DomainBrowserType
	}{
		{"Browse", DomainBrowserBrowse},
		{"BrowseDefault", DomainBrowserBrowseDefault},
		{"Register", DomainBrowserRegister},
		{"RegisterDefault", DomainBrowserRegisterDefault},
		{"Legacy", DomainBrowserLegacy},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			browser, err := NewDomainBrowser(clnt,
				IfIndexUnspec, ProtocolUnspec, "", tt.btype, 0)
			if err != nil {
				t.Fatalf("NewDomainBrowser: %s", err)
			}
			defer browser.Close()

			ctx, cancel := context.WithTimeout(
				context.Background(), 2*time.Second)
			defer cancel()

			evnt, err := browser.Get(ctx)
			if err != nil {
				t.Logf("no events within timeout: %s", err)
				return
			}

			if evnt == nil {
				t.Fatal("browser closed unexpectedly")
			}

			if strings.HasPrefix(evnt.Event.String(), "UNKNOWN") {
				t.Errorf("unknown event code %d", int(evnt.Event))
			}

			if evnt.Event == BrowserNew && evnt.Domain == "" {
				t.Error("BrowserNew event with empty domain")
			}
		})
	}
}

// TestDomainBrowserInvalidDomain verifies that NewDomainBrowser
// rejects an invalid domain name.
func TestDomainBrowserInvalidDomain(t *testing.T) {
	clnt := newTestClient(t)
	defer clnt.Close()

	browser, err := NewDomainBrowser(clnt, IfIndexUnspec, ProtocolUnspec,
		"..", DomainBrowserBrowse, 0)
	if err == nil {
		browser.Close()
		t.Fatal("NewDomainBrowser with invalid domain: expected error")
	}
}

// TestDomainBrowserClose verifies Close semantics: double Close
// is safe, and Get returns (nil, nil) once the browser is closed.
func TestDomainBrowserClose(t *testing.T) {
	clnt := newTestClient(t)
	defer clnt.Close()

	browser, err := NewDomainBrowser(clnt, IfIndexUnspec, ProtocolUnspec,
		"", DomainBrowserBrowse, 0)
	if err != nil {
		t.Fatal(err)
	}

	browser.Close()
	browser.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Drain events that were queued before Close, until the
	// channel reports closure.
	for {
		evnt, err := browser.Get(ctx)
		if err != nil {
			t.Fatalf("Get after Close: %s", err)
		}
		if evnt == nil {
			return
		}
	}
}

// TestDomainBrowserGetCanceled verifies that Get returns the context
// error when the context is canceled.
func TestDomainBrowserGetCanceled(t *testing.T) {
	clnt := newTestClient(t)
	defer clnt.Close()

	// Browse a domain type that normally has no entries, so Get has to
	// wait and the canceled context wins.
	browser, err := NewDomainBrowser(clnt, IfIndexUnspec, ProtocolUnspec,
		"", DomainBrowserLegacy, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()

	// Consume events, if any
	for drained := false; !drained; {
		select {
		case <-browser.Chan():
		case <-time.After(300 * time.Millisecond):
			drained = true
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	evnt, err := browser.Get(ctx)
	if err != context.Canceled || evnt != nil {
		t.Errorf("Get with canceled context: got (%v, %v), want (nil, %v)",
			evnt, err, context.Canceled)
	}
}
