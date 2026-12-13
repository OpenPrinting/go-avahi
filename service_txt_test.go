// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// Unit tests for Service.TXTGet and Service.TXTLookup
//
//go:build linux || freebsd

package avahi

import "testing"

// TestServiceTXTLookup verifies TXT record lookup by key.
func TestServiceTXTLookup(t *testing.T) {
	svc := &Service{
		Txt: []string{
			"txtvers=1",
			"ty=Kyocera ECOSYS M2040dn",
			"note=a=b=c", // value contains '='
			"empty=",     // key with empty value
			"flag",       // key without '='
			"Color=T",    // mixed-case key
		},
	}

	tests := []struct {
		key    string
		want   string
		wantOK bool
	}{
		{"txtvers", "1", true},
		{"ty", "Kyocera ECOSYS M2040dn", true},
		{"note", "a=b=c", true},
		{"empty", "", true},
		{"flag", "", true},
		{"Color", "T", true},
		{"color", "T", true}, // key match is case-insensitive
		{"COLOR", "T", true},
		{"missing", "", false},
		{"", "", false},
	}

	for _, tt := range tests {
		got, ok := svc.TXTLookup(tt.key)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("TXTLookup(%q): got (%q, %v), want (%q, %v)",
				tt.key, got, ok, tt.want, tt.wantOK)
		}

		if got := svc.TXTGet(tt.key); got != tt.want {
			t.Errorf("TXTGet(%q): got %q, want %q",
				tt.key, got, tt.want)
		}
	}
}

// TestServiceTXTLookupEmpty verifies lookup in a Service without TXT.
func TestServiceTXTLookupEmpty(t *testing.T) {
	for _, svc := range []*Service{{}, {Txt: []string{}}} {
		if v, ok := svc.TXTLookup("any"); v != "" || ok {
			t.Errorf("TXTLookup on empty TXT: got (%q, %v)", v, ok)
		}

		if v := svc.TXTGet("any"); v != "" {
			t.Errorf("TXTGet on empty TXT: got %q", v)
		}
	}
}
