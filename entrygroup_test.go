// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// EntryGroup tests
//
//go:build linux || freebsd

package avahi

import (
	"errors"
	"fmt"
	"math"
	"os"
	"testing"
	"time"
)

// newTestEntryGroup creates a Client and an EntryGroup, and arranges
// for both to be closed when the test finishes.
func newTestEntryGroup(t *testing.T) *EntryGroup {
	t.Helper()

	clnt := newTestClient(t)
	t.Cleanup(clnt.Close)

	egrp, err := NewEntryGroup(clnt)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(egrp.Close)

	return egrp
}

// testName returns a unique name for services and records, so
// parallel runs and leftovers cannot collide.
func testName(prefix string) string {
	return fmt.Sprintf("%s-%d-%d", prefix, os.Getpid(), time.Now().UnixNano())
}

// testService returns an EntryGroupService with unique name.
func testService() *EntryGroupService {
	return &EntryGroupService{
		IfIdx:        IfIndexUnspec,
		Proto:        ProtocolUnspec,
		InstanceName: testName("go-avahi-test"),
		SvcType:      "_go-avahi-test._tcp",
		Port:         12345,
		Txt:          []string{"key=value"},
	}
}

// TestEntryGroupIsEmptyAndReset verifies that IsEmpty tracks
// additions and that Reset empties the group again.
func TestEntryGroupIsEmptyAndReset(t *testing.T) {
	egrp := newTestEntryGroup(t)

	if !egrp.IsEmpty() {
		t.Fatal("new EntryGroup is not empty")
	}

	// Reset of an empty group must be harmless
	if err := egrp.Reset(); err != nil {
		t.Fatalf("Reset of empty group: %s", err)
	}

	if !egrp.IsEmpty() {
		t.Fatal("group not empty after Reset of empty group")
	}

	if err := egrp.AddService(testService(), 0); err != nil {
		t.Fatalf("AddService: %s", err)
	}

	if egrp.IsEmpty() {
		t.Fatal("group is empty after AddService")
	}

	if err := egrp.Reset(); err != nil {
		t.Fatalf("Reset: %s", err)
	}

	if !egrp.IsEmpty() {
		t.Fatal("group is not empty after Reset")
	}
}

// TestEntryGroupUpdateServiceTxt verifies TXT update of an
// existing service.
func TestEntryGroupUpdateServiceTxt(t *testing.T) {
	egrp := newTestEntryGroup(t)

	svc := testService()
	if err := egrp.AddService(svc, 0); err != nil {
		t.Fatalf("AddService: %s", err)
	}

	ident := svc.Ident()
	err := egrp.UpdateServiceTxt(&ident, []string{"key=new", "other=1"}, 0)
	if err != nil {
		t.Fatalf("UpdateServiceTxt: %s", err)
	}
}

// TestEntryGroupUpdateServiceTxtUnknown verifies that updating
// a service that was never added fails.
func TestEntryGroupUpdateServiceTxtUnknown(t *testing.T) {
	egrp := newTestEntryGroup(t)

	ident := testService().Ident()
	err := egrp.UpdateServiceTxt(&ident, []string{"key=value"}, 0)
	if err == nil {
		t.Fatal("UpdateServiceTxt of unknown service: expected error")
	}
}

// TestEntryGroupAddRecord verifies addition of a raw DNS record.
func TestEntryGroupAddRecord(t *testing.T) {
	egrp := newTestEntryGroup(t)

	rec := &EntryGroupRecord{
		IfIdx:  IfIndexUnspec,
		Proto:  ProtocolUnspec,
		Name:   testName("go-avahi-test") + ".local",
		RClass: DNSClass(1),  // IN
		RType:  DNSType(16),  // TXT
		TTL:    120 * time.Second,
		RData:  []byte{4, 't', 'e', 's', 't'}, // one TXT string: "test"
	}

	if err := egrp.AddRecord(rec, 0); err != nil {
		t.Fatalf("AddRecord: %s", err)
	}

	if egrp.IsEmpty() {
		t.Fatal("group is empty after AddRecord")
	}
}

// TestEntryGroupAddRecordInvalidTTL verifies TTL range checking.
func TestEntryGroupAddRecordInvalidTTL(t *testing.T) {
	egrp := newTestEntryGroup(t)

	tests := []struct {
		name string
		ttl  time.Duration
	}{
		{"negative", -time.Second},
		{"too large", time.Second*math.MaxInt32 + time.Nanosecond},
	}

	for _, tt := range tests {
		rec := &EntryGroupRecord{
			IfIdx:  IfIndexUnspec,
			Proto:  ProtocolUnspec,
			Name:   testName("go-avahi-test") + ".local",
			RClass: DNSClass(1),
			RType:  DNSType(16),
			TTL:    tt.ttl,
			RData:  []byte{0},
		}

		err := egrp.AddRecord(rec, 0)
		if !errors.Is(err, ErrInvalidTTL) {
			t.Errorf("%s TTL: got error %v, want ErrInvalidTTL",
				tt.name, err)
		}

		if !egrp.IsEmpty() {
			t.Errorf("%s TTL: group not empty after failed AddRecord",
				tt.name)
		}
	}
}
