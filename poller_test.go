// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// Poller tests
//
//go:build linux || freebsd

package avahi

import (
	"context"
	"testing"
	"time"
)

// TestPollerDomainAndRecordBrowsers verifies that a Poller delivers
// events from DomainBrowser and RecordBrowser, and keeps working after
// one of its sources is closed and removed.
func TestPollerDomainAndRecordBrowsers(t *testing.T) {
	clnt := newTestClient(t)
	t.Cleanup(clnt.Close)

	dbrowser, err := NewDomainBrowser(clnt, IfIndexUnspec, ProtocolUnspec,
		"", DomainBrowserBrowse, 0)
	if err != nil {
		t.Fatalf("NewDomainBrowser: %s", err)
	}
	defer dbrowser.Close()

	rbrowser, err := NewRecordBrowser(clnt, IfIndexUnspec, ProtocolUnspec,
		testName("go-avahi-poll")+".local", DNSClassIN, DNSTypeTXT, 0)
	if err != nil {
		t.Fatalf("NewRecordBrowser: %s", err)
	}
	defer rbrowser.Close()

	poller := NewPoller()
	poller.AddDomainBrowser(dbrowser)
	poller.AddRecordBrowser(rbrowser)

	// Closing a source closes its channel; the Poller must drop it and
	// continue with the remaining sources.
	rbrowser.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for {
		evnt, err := poller.Poll(ctx)
		if err != nil {
			t.Fatalf("no DomainBrowserEvent was polled: %s", err)
		}

		switch evnt.(type) {
		case *DomainBrowserEvent:
			return
		case *RecordBrowserEvent:
			// Queued before Close, may still be delivered
		default:
			t.Fatalf("unexpected event type %T", evnt)
		}
	}
}
