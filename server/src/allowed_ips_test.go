package main

import (
	"net"
	"strings"
	"testing"
)

func TestNormalizeAllowedIPs(t *testing.T) {
	got, err := normalizeAllowedIPs([]string{" 203.0.113.5 ", "", "198.51.100.77/24", "2001:DB8::1", "203.0.113.5/32", "::ffff:192.0.2.1", "203.0.113.5"})

	if err != nil {
		t.Fatal(err)
	}

	want := "203.0.113.5, 198.51.100.0/24, 2001:db8::1, 192.0.2.1"

	if strings.Join(got, ", ") != want {
		t.Errorf("normalized to %v, want %s", got, want)
	}

	if got, err = normalizeAllowedIPs(nil); err != nil || got == nil || len(got) > 0 {
		t.Errorf("an empty list normalized to %#v (%v), want an empty list", got, err)
	}

	for _, value := range []string{"203.0.113", "example.com", "203.0.113.0/33", "fe80::1%eth0", "*"} {
		if _, err = normalizeAllowedIPs([]string{value}); err == nil || !strings.Contains(err.Error(), value) {
			t.Errorf("%q was accepted, or the error does not name it: %v", value, err)
		}
	}

	tooMany := make([]string, maxAllowedIPs+1)

	for i := range tooMany {
		tooMany[i] = net.IPv4(10, 0, byte(i/256), byte(i%256)).String()
	}

	if _, err = normalizeAllowedIPs(tooMany); err == nil {
		t.Errorf("%d addresses were accepted", len(tooMany))
	}
}

func TestAllowsIP(t *testing.T) {
	allowed := []string{"203.0.113.5", "198.51.100.0/24", "2001:db8::/32"}

	tests := []struct {
		ip   string
		want bool
	}{
		{"203.0.113.5", true},
		{"203.0.113.6", false},
		{"198.51.100.200", true},
		{"198.51.101.1", false},
		{"2001:db8:1::5", true},
		{"2001:db9::5", false},
	}

	for _, test := range tests {
		if got := allowsIP(allowed, net.ParseIP(test.ip)); got != test.want {
			t.Errorf("allowsIP(%s) = %t, want %t", test.ip, got, test.want)
		}
	}

	// net.ParseIP keeps IPv4 addresses in their 16-byte form, as connections to a listener on every address have them
	if mapped := net.ParseIP("203.0.113.5"); len(mapped) != net.IPv6len || !allowsIP(allowed, mapped) {
		t.Error("an IPv4 address in its 16-byte form is not matched")
	}

	if !allowsIP(nil, net.ParseIP("192.0.2.1")) || !allowsIP([]string{}, nil) {
		t.Error("an empty list does not allow every address")
	}

	if allowsIP(allowed, nil) {
		t.Error("an unknown address is allowed by a list")
	}
}
