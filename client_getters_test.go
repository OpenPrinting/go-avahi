// CGo binding for Avahi
//
// Copyright (C) 2026 by Abhishrestha
// See LICENSE for license terms and conditions
//
// Tests for Client host/domain name getters
//
//go:build linux || freebsd

package avahi

import (
	"strings"
	"testing"
)

// TestClientGetNames verifies Client.GetHostName, GetDomainName
// and GetHostFQDN against each other.
func TestClientGetNames(t *testing.T) {
	clnt := newTestClient(t)
	defer clnt.Close()

	host := clnt.GetHostName()
	domain := clnt.GetDomainName()
	fqdn := clnt.GetHostFQDN()

	if host == "" {
		t.Error("GetHostName returned empty string")
	}

	if domain == "" {
		t.Error("GetDomainName returned empty string")
	}

	if fqdn == "" {
		t.Error("GetHostFQDN returned empty string")
	}

	if !strings.HasPrefix(fqdn, host) {
		t.Errorf("FQDN %q doesn't start with host name %q", fqdn, host)
	}

	if !strings.HasSuffix(strings.TrimSuffix(fqdn, "."), domain) {
		t.Errorf("FQDN %q doesn't end with domain %q", fqdn, domain)
	}
}

// TestClientGetNamesAfterClose verifies that the getters panic
// after Client.Close.
func TestClientGetNamesAfterClose(t *testing.T) {
	clnt := newTestClient(t)
	clnt.Close()

	const msg = "Client used after Client.Close()"

	mustPanicWith(t, msg, func() { clnt.GetHostName() })
	mustPanicWith(t, msg, func() { clnt.GetDomainName() })
	mustPanicWith(t, msg, func() { clnt.GetHostFQDN() })
}
