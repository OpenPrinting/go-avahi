// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// ServiceTypeBrowser, ServiceBrowser and ServiceResolver tests
//
//go:build linux || freebsd

package avahi

import (
	"context"
	"testing"
	"time"
)

// publishTestService publishes a uniquely named test service and keeps
// it published until the test ends.
func publishTestService(t *testing.T, clnt *Client) *EntryGroupService {
	t.Helper()

	egrp, err := NewEntryGroup(clnt)
	if err != nil {
		t.Fatalf("NewEntryGroup: %s", err)
	}
	t.Cleanup(egrp.Close)

	svc := testService()
	if err := egrp.AddService(svc, 0); err != nil {
		t.Fatalf("AddService: %s", err)
	}

	if err := egrp.Commit(); err != nil {
		t.Fatalf("Commit: %s", err)
	}

	return svc
}

// TestServiceTypeBrowserFindsPublishedType verifies that
// ServiceTypeBrowser reports the type of a published service.
func TestServiceTypeBrowserFindsPublishedType(t *testing.T) {
	clnt := newTestClient(t)
	t.Cleanup(clnt.Close)

	svc := publishTestService(t, clnt)

	browser, err := NewServiceTypeBrowser(clnt, IfIndexUnspec,
		ProtocolUnspec, "", 0)
	if err != nil {
		t.Fatalf("NewServiceTypeBrowser: %s", err)
	}
	defer browser.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for {
		evnt, err := browser.Get(ctx)
		if err != nil {
			t.Fatalf("type %q was not discovered: %s", svc.SvcType, err)
		}

		if evnt == nil {
			t.Fatal("browser closed unexpectedly")
		}

		if evnt.Event == BrowserNew && evnt.SvcType == svc.SvcType {
			if evnt.Domain == "" {
				t.Error("event with empty domain")
			}
			return
		}
	}
}

// TestServiceBrowserAndResolver publishes a service, finds it with
// ServiceBrowser and resolves it with ServiceResolver.
func TestServiceBrowserAndResolver(t *testing.T) {
	clnt := newTestClient(t)
	t.Cleanup(clnt.Close)

	svc := publishTestService(t, clnt)

	browser, err := NewServiceBrowser(clnt, IfIndexUnspec, ProtocolUnspec,
		svc.SvcType, "", 0)
	if err != nil {
		t.Fatalf("NewServiceBrowser: %s", err)
	}
	defer browser.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Find the service
	var found *ServiceBrowserEvent
	for found == nil {
		evnt, err := browser.Get(ctx)
		if err != nil {
			t.Fatalf("service %q was not discovered: %s",
				svc.InstanceName, err)
		}

		if evnt == nil {
			t.Fatal("browser closed unexpectedly")
		}

		if evnt.Event == BrowserNew &&
			evnt.InstanceName == svc.InstanceName {
			found = evnt
		}
	}

	if found.SvcType != svc.SvcType {
		t.Errorf("SvcType: got %q, want %q", found.SvcType, svc.SvcType)
	}

	// Resolve it. LookupNoAddress makes the test independent of the
	// host's address configuration.
	resolver, err := NewServiceResolver(clnt, found.IfIdx, found.Proto,
		found.InstanceName, found.SvcType, found.Domain,
		ProtocolUnspec, LookupNoAddress)
	if err != nil {
		t.Fatalf("NewServiceResolver: %s", err)
	}
	defer resolver.Close()

	for {
		evnt, err := resolver.Get(ctx)
		if err != nil {
			t.Fatalf("service was not resolved: %s", err)
		}

		if evnt == nil {
			t.Fatal("resolver closed unexpectedly")
		}

		if evnt.Event != ResolverFound {
			continue // Failure may precede a successful result
		}

		if evnt.InstanceName != svc.InstanceName {
			t.Errorf("InstanceName: got %q, want %q",
				evnt.InstanceName, svc.InstanceName)
		}

		if int(evnt.Port) != svc.Port {
			t.Errorf("Port: got %d, want %d", evnt.Port, svc.Port)
		}

		if evnt.Hostname == "" {
			t.Error("empty Hostname")
		}

		if evnt.FQDN() == "" {
			t.Error("empty FQDN")
		}

		hasTxt := false
		for _, txt := range evnt.Txt {
			if txt == "key=value" {
				hasTxt = true
			}
		}

		if !hasTxt {
			t.Errorf("TXT: got %q, want it to contain %q",
				evnt.Txt, "key=value")
		}

		return
	}
}
