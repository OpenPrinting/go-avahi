// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// RecordBrowser tests
//
//go:build linux || freebsd

package avahi

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// browserTestName returns a unique name, so parallel runs and
// leftovers cannot collide.
func browserTestName(prefix string) string {
	return fmt.Sprintf("%s-%d-%d", prefix, os.Getpid(), time.Now().UnixNano())
}

// TestRecordBrowserFindsPublishedRecord publishes a TXT record via
// EntryGroup and verifies that RecordBrowser discovers it.
func TestRecordBrowserFindsPublishedRecord(t *testing.T) {
	clnt := newTestClient(t)
	defer clnt.Close()

	const (
		classIN = DNSClass(1)
		typeTXT = DNSType(16)
	)

	name := browserTestName("go-avahi-rb") + ".local"
	rdata := []byte{4, 't', 'e', 's', 't'} // single TXT string "test"

	// Start browsing first, then publish; the browser must report
	// the new record.
	browser, err := NewRecordBrowser(clnt, IfIndexUnspec, ProtocolUnspec,
		name, classIN, typeTXT, 0)
	if err != nil {
		t.Fatalf("NewRecordBrowser: %s", err)
	}
	defer browser.Close()

	egrp, err := NewEntryGroup(clnt)
	if err != nil {
		t.Fatalf("NewEntryGroup: %s", err)
	}
	defer egrp.Close()

	rec := &EntryGroupRecord{
		IfIdx:  IfIndexUnspec,
		Proto:  ProtocolUnspec,
		Name:   name,
		RClass: classIN,
		RType:  typeTXT,
		TTL:    120 * time.Second,
		RData:  rdata,
	}

	if err := egrp.AddRecord(rec, 0); err != nil {
		t.Fatalf("AddRecord: %s", err)
	}

	if err := egrp.Commit(); err != nil {
		t.Fatalf("Commit: %s", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for {
		evnt, err := browser.Get(ctx)
		if err != nil {
			t.Fatalf("record %q was not discovered: %s", name, err)
		}

		if evnt == nil {
			t.Fatal("browser closed unexpectedly")
		}

		if evnt.Event != BrowserNew ||
			!strings.EqualFold(evnt.Name, name) {
			continue // Not the event we are waiting for
		}

		if evnt.RClass != classIN || evnt.RType != typeTXT {
			t.Errorf("class/type: got %d/%d, want %d/%d",
				evnt.RClass, evnt.RType, classIN, typeTXT)
		}

		if !bytes.Equal(evnt.RData, rdata) {
			t.Errorf("RData: got %v, want %v", evnt.RData, rdata)
		}

		return
	}
}

// TestRecordBrowserInvalidName verifies that NewRecordBrowser
// rejects an invalid record name.
func TestRecordBrowserInvalidName(t *testing.T) {
	clnt := newTestClient(t)
	defer clnt.Close()

	browser, err := NewRecordBrowser(clnt, IfIndexUnspec, ProtocolUnspec,
		"..", DNSClass(1), DNSType(16), 0)
	if err == nil {
		browser.Close()
		t.Fatal("NewRecordBrowser with invalid name: expected error")
	}
}

// TestRecordBrowserClose verifies Close semantics: double Close
// is safe, and Get returns (nil, nil) once the browser is closed.
func TestRecordBrowserClose(t *testing.T) {
	clnt := newTestClient(t)
	defer clnt.Close()

	browser, err := NewRecordBrowser(clnt, IfIndexUnspec, ProtocolUnspec,
		browserTestName("go-avahi-rb")+".local", DNSClass(1), DNSType(16), 0)
	if err != nil {
		t.Fatal(err)
	}

	browser.Close()
	browser.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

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

// TestRecordBrowserGetCanceled verifies that Get returns the context
// error when the context is canceled.
func TestRecordBrowserGetCanceled(t *testing.T) {
	clnt := newTestClient(t)
	defer clnt.Close()

	browser, err := NewRecordBrowser(clnt, IfIndexUnspec, ProtocolUnspec,
		browserTestName("go-avahi-rb")+".local", DNSClass(1), DNSType(16), 0)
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
