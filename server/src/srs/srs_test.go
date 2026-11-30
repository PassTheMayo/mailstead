package srs

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestForwardAndReverse(t *testing.T) {
	rewriter := New([]byte("a secret of at least sixteen bytes"))
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

	address, ok := rewriter.Forward("Alice=Smith@Example.org", "example.com", now)

	if !ok {
		t.Fatal("a plain address could not be rewritten")
	}

	if !strings.HasPrefix(address, "SRS0=") || !strings.HasSuffix(address, "=Example.org=Alice=Smith@example.com") {
		t.Fatalf("the rewritten address is %q", address)
	}

	// Servers on the way may lowercase the address, which the hash and timestamp must survive
	for _, candidate := range []string{address, strings.ToLower(address)} {
		original, ok := rewriter.Reverse(candidate, now.Add(20*24*time.Hour))

		if !ok || !strings.EqualFold(original, "Alice=Smith@Example.org") {
			t.Errorf("%q reversed to %q, %v", candidate, original, ok)
		}
	}
}

func TestReverseRejects(t *testing.T) {
	rewriter := New([]byte("a secret of at least sixteen bytes"))
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	address, _ := rewriter.Forward("alice@example.org", "example.com", now)
	hash := address[len(prefix) : len(prefix)+hashLength]

	cases := map[string]string{
		"expired":        address,
		"tampered":       strings.Replace(address, "alice@", "mallory@", 1),
		"another secret": address,
		"bad hash":       strings.Replace(address, hash, "aaaaa", 1),
		"not rewritten":  "alice@example.com",
		"too few parts":  "SRS0=abcde=xx=example.org@example.com",
	}

	for name, candidate := range cases {
		checker, at := rewriter, now

		switch name {
		case "expired":
			at = now.Add(22 * 24 * time.Hour)
		case "another secret":
			checker = New([]byte("a different secret of sixteen bytes"))
		}

		if original, ok := checker.Reverse(candidate, at); ok {
			t.Errorf("%s: %q reversed to %q", name, candidate, original)
		}
	}
}

func TestForwardRejectsOddSenders(t *testing.T) {
	rewriter := New([]byte("a secret of at least sixteen bytes"))

	for _, sender := range []string{"", "nobody", "@example.org", "alice@", "\"a b\"@example.org"} {
		if address, ok := rewriter.Forward(sender, "example.com", time.Now()); ok {
			t.Errorf("%q was rewritten to %q", sender, address)
		}
	}
}

func TestTimestampWrapsAround(t *testing.T) {
	// Day 1023 of one cycle to day 2 of the next is three days
	start := time.Unix(1023*86400, 0)

	age, ok := timestampAge(encodeTimestamp(start), start.Add(3*24*time.Hour))

	if !ok || age != 3 {
		t.Errorf("the age across the wrap is %d, %v", age, ok)
	}
}

func TestLoadKeepsItsSecret(t *testing.T) {
	file := filepath.Join(t.TempDir(), "srs.key")

	first, err := Load(file)

	if err != nil {
		t.Fatal(err)
	}

	second, err := Load(file)

	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	address, _ := first.Forward("alice@example.org", "example.com", now)

	if _, ok := second.Reverse(address, now); !ok {
		t.Error("an address made before loading the secret again was not accepted")
	}
}
