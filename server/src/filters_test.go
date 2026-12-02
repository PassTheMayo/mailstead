package main

import (
	"net"
	"strconv"
	"strings"
	"testing"

	"main/src/database"
)

// htmlEmail only has an HTML body, with a link split over two lines
var htmlEmail = strings.Join([]string{
	"From: Alice <alice@news.example.com>",
	"Subject: =?utf-8?q?Invoice_#123_is=09ready?=",
	"Content-Type: text/html; charset=utf-8",
	"",
	`<p>Your invoice is <b>ready</b>.</p><p><a href="https://example.com/view">View`,
	"online</a></p>",
	"",
}, "\r\n")

// alternativeEmail has a quoted-printable text body, which breaks a word over two lines, and an HTML body
var alternativeEmail = strings.Join([]string{
	"From: alerts@example.org",
	"Subject: Alert",
	"MIME-Version: 1.0",
	"Content-Type: multipart/alternative; boundary=b",
	"",
	"--b",
	"Content-Type: text/plain; charset=utf-8",
	"Content-Transfer-Encoding: quoted-printable",
	"",
	"To stop these, click here to unsub=",
	"scribe.",
	"--b",
	"Content-Type: text/html; charset=utf-8",
	"",
	`<p>To stop these, click <a href="https://example.org/u">here</a>.</p>`,
	"--b--",
	"",
}, "\r\n")

func TestFilterConditions(t *testing.T) {
	email := newIncomingEmail("bounce@mail.sender.example.net", net.ParseIP("198.51.100.20"), []byte(htmlEmail))

	if email.from != "alice@news.example.com" || email.subject != "Invoice #123 is\tready" {
		t.Fatalf("the email is from %q with the subject %q", email.from, email.subject)
	}

	tests := []struct {
		name       string
		conditions database.FilterConditions
		want       bool
	}{
		{"the From domain", database.FilterConditions{Domains: []string{"news.example.com"}}, true},
		{"a parent of the From domain", database.FilterConditions{Domains: []string{"example.com"}}, true},
		{"the envelope sender's domain", database.FilterConditions{Domains: []string{"sender.example.net"}}, true},
		{"another domain", database.FilterConditions{Domains: []string{"example.org"}}, false},
		{"the end of a label", database.FilterConditions{Domains: []string{"ample.com"}}, false},
		{"a subdomain of the From domain", database.FilterConditions{Domains: []string{"eu.news.example.com"}}, false},
		{"an address", database.FilterConditions{IPs: []string{"198.51.100.20"}}, true},
		{"a range", database.FilterConditions{IPs: []string{"203.0.113.0/24", "198.51.100.0/24"}}, true},
		{"another address", database.FilterConditions{IPs: []string{"198.51.100.21", "2001:db8::/32"}}, false},
		{"subject text in another case and spacing", database.FilterConditions{Subject: []string{"INVOICE #123 is ready"}}, true},
		{"one of several subjects", database.FilterConditions{Subject: []string{"receipt", "invoice"}}, true},
		{"a missing subject", database.FilterConditions{Subject: []string{"receipt"}}, false},
		{"text of the HTML body over two lines", database.FilterConditions{Content: []string{"view online"}}, true},
		{"a link's address", database.FilterConditions{Content: []string{"example.com/view"}}, true},
		{"missing body text", database.FilterConditions{Content: []string{"unsubscribe"}}, false},
		{"every condition", database.FilterConditions{Domains: []string{"example.com"}, IPs: []string{"198.51.100.0/24"}, Subject: []string{"invoice"}, Content: []string{"ready"}}, true},
		{"all but one condition", database.FilterConditions{Domains: []string{"example.com"}, IPs: []string{"198.51.100.0/24"}, Subject: []string{"receipt"}}, false},
		{"not the From domain", database.FilterConditions{NotDomains: []string{"news.example.com"}}, false},
		{"not a parent of the From domain", database.FilterConditions{NotDomains: []string{"example.org", "example.com"}}, false},
		{"not the envelope sender's domain", database.FilterConditions{NotDomains: []string{"sender.example.net"}}, false},
		{"not other domains", database.FilterConditions{NotDomains: []string{"example.org", "eu.news.example.com"}}, true},
		{"a domain but not the subdomain it is from", database.FilterConditions{Domains: []string{"example.com"}, NotDomains: []string{"news.example.com"}}, false},
		{"a domain but not another subdomain", database.FilterConditions{Domains: []string{"example.com"}, NotDomains: []string{"shop.example.com"}}, true},
		{"not the address", database.FilterConditions{NotIPs: []string{"203.0.113.0/24", "198.51.100.20"}}, false},
		{"not other addresses", database.FilterConditions{NotIPs: []string{"198.51.100.21", "2001:db8::/32"}}, true},
		{"a range but not the address", database.FilterConditions{IPs: []string{"198.51.100.0/24"}, NotIPs: []string{"198.51.100.20"}}, false},
		{"subject text but not other text", database.FilterConditions{Subject: []string{"invoice"}, NotSubject: []string{"reminder", "overdue"}}, true},
		{"subject text but not text it has too", database.FilterConditions{Subject: []string{"invoice"}, NotSubject: []string{"reminder", "READY"}}, false},
		{"not body text", database.FilterConditions{NotContent: []string{"unsubscribe"}}, true},
		{"not text of the HTML body", database.FilterConditions{NotContent: []string{"unsubscribe", "view online"}}, false},
		{"every condition and none of their opposites", database.FilterConditions{Domains: []string{"example.com"}, NotDomains: []string{"example.org"}, NotIPs: []string{"203.0.113.0/24"}, Subject: []string{"invoice"}, NotSubject: []string{"reminder"}, NotContent: []string{"unsubscribe"}}, true},
		{"no conditions", database.FilterConditions{Domains: []string{}, NotIPs: []string{}}, false},
	}

	for _, test := range tests {
		if got := email.matches(&test.conditions); got != test.want {
			t.Errorf("%s: matches is %t, want %t", test.name, got, test.want)
		}
	}
}

func TestFilterBodyText(t *testing.T) {
	email := newIncomingEmail("alerts@example.org", nil, []byte(alternativeEmail))

	if !email.matches(&database.FilterConditions{Content: []string{"Click here to UNSUBSCRIBE"}}) {
		t.Errorf("a word broken over lines by quoted-printable is not found in %q", email.bodyText())
	}

	if email.matches(&database.FilterConditions{IPs: []string{"0.0.0.0/0", "::/0"}}) {
		t.Error("an email from no address matches addresses")
	}

	// The notices this server sends come from no address, so they cannot be told apart by address either way
	if email.matches(&database.FilterConditions{Domains: []string{"example.org"}, NotIPs: []string{"192.0.2.1"}}) {
		t.Error("an email from no address matches a filter on the addresses it does not come from")
	}

	if !email.matches(&database.FilterConditions{Domains: []string{"example.org"}}) {
		t.Error("the envelope sender's domain does not match when the From address is the same")
	}

	// Webmail shows an email whose header cannot be read as it is, so filters search it as it is too
	unparsed := &incomingEmail{raw: []byte("From: alerts@example.org\r\nA broken header line\r\n\r\nThe words are here")}

	if !unparsed.matches(&database.FilterConditions{Content: []string{"the words are here"}}) {
		t.Errorf("an email that cannot be parsed is not searched as it is: %q", unparsed.bodyText())
	}

	// Filters keep domains in their ASCII form, and so must compare international From domains in it
	international := &incomingEmail{from: "info@bücher.example", sender: ""}

	if !international.matches(&database.FilterConditions{Domains: []string{"xn--bcher-kva.example"}}) {
		t.Error("an international domain does not match its ASCII form")
	}
}

func TestRunFilters(t *testing.T) {
	email := &incomingEmail{from: "news@shop.example.com", ip: net.ParseIP("203.0.113.7"), subject: "Your weekly deals", raw: []byte("Subject: Your weekly deals\r\n\r\nClick to unsubscribe.\r\n")}
	archive, deals := "archive", "deals"

	unmatched := &database.FilterDocument{Name: "Unmatched", Conditions: database.FilterConditions{Domains: []string{"example.org"}}, Actions: database.FilterActions{Reject: true}}
	shop := &database.FilterDocument{Name: "Shop", Conditions: database.FilterConditions{Domains: []string{"example.com"}}, Actions: database.FilterActions{FolderID: &archive, MarkRead: true}}
	weekly := &database.FilterDocument{Name: "Weekly", Conditions: database.FilterConditions{Subject: []string{"weekly"}}, Actions: database.FilterActions{FolderID: &deals, Stop: true}}
	block := &database.FilterDocument{Name: "Block", Conditions: database.FilterConditions{IPs: []string{"203.0.113.0/24"}}, Actions: database.FilterActions{Reject: true}}
	allow := &database.FilterDocument{Name: "Allow", Conditions: database.FilterConditions{NotIPs: []string{"198.51.100.0/24"}}, Actions: database.FilterActions{Reject: true}}

	tests := []struct {
		name     string
		filters  []*database.FilterDocument
		matched  string
		rejected bool
		folderID string
		markRead bool
	}{
		{"no filters", nil, "", false, "", false},
		{"filters it does not match", []*database.FilterDocument{unmatched}, "", false, "", false},
		{"a later folder", []*database.FilterDocument{unmatched, shop, weekly}, "Shop, Weekly", false, "deals", true},
		{"a filter that stops the rest", []*database.FilterDocument{weekly, block, shop}, "Weekly", false, "deals", false},
		{"a filter that rejects", []*database.FilterDocument{shop, block, weekly}, "Shop, Block", true, "archive", true},
		{"a filter on where email does not come from", []*database.FilterDocument{shop, allow, weekly}, "Shop, Allow", true, "archive", true},
	}

	for _, test := range tests {
		result := runFilters(test.filters, email)
		folderID := ""

		if result.folderID != nil {
			folderID = *result.folderID
		}

		if matched := strings.Join(result.matched, ", "); matched != test.matched || result.rejected != test.rejected || folderID != test.folderID || result.markRead != test.markRead {
			t.Errorf("%s: matched %q, rejected %t, folder %q and read %t; want %q, %t, %q and %t", test.name, matched, result.rejected, folderID, result.markRead, test.matched, test.rejected, test.folderID, test.markRead)
		}
	}
}

func TestValidateFilter(t *testing.T) {
	mailbox := &database.MailboxDocument{ID: "mailbox", Address: "you@example.com"}
	tooMany := make([]string, maxFilterEntries+1)

	for i := range tooMany {
		tooMany[i] = "text " + strconv.Itoa(i)
	}

	fields := &filterFields{
		Name: "  Shop  ",
		Conditions: database.FilterConditions{
			Domains:    []string{" Example.COM. ", "", "example.com", "bücher.example"},
			NotDomains: []string{"News.Example.com"},
			IPs:        []string{"203.0.113.5/24"},
			NotIPs:     []string{" ::ffff:203.0.113.7 "},
			Subject:    []string{"  Weekly \t deals ", "WEEKLY DEALS", " "},
			NotSubject: []string{" Last   chance "},
		},
		Actions: database.FilterActions{Reject: true, MarkRead: true, Stop: true},
	}

	if err := validateFilter(mailbox, fields); err != nil {
		t.Fatal(err)
	}

	conditions := fields.Conditions

	if fields.Name != "Shop" || strings.Join(conditions.Domains, ",") != "example.com,xn--bcher-kva.example" || strings.Join(conditions.IPs, ",") != "203.0.113.0/24" || strings.Join(conditions.Subject, ",") != "Weekly deals" {
		t.Errorf("the filter was normalized to %q, %+v", fields.Name, conditions)
	}

	if strings.Join(conditions.NotDomains, ",") != "news.example.com" || strings.Join(conditions.NotIPs, ",") != "203.0.113.7" || strings.Join(conditions.NotSubject, ",") != "Last chance" {
		t.Errorf("the opposite conditions were normalized to %+v", conditions)
	}

	if conditions.Content == nil || len(conditions.Content) > 0 || conditions.NotContent == nil || len(conditions.NotContent) > 0 {
		t.Errorf("no body text normalized to %#v and %#v, want empty lists", conditions.Content, conditions.NotContent)
	}

	if fields.Actions != (database.FilterActions{Reject: true}) {
		t.Errorf("a filter that rejects kept other actions: %+v", fields.Actions)
	}

	// A filter can act on all email but what it matches, such as everything from servers other than some
	allow := &filterFields{Name: "Allow", Conditions: database.FilterConditions{NotIPs: []string{"203.0.113.0/24"}}, Actions: database.FilterActions{Reject: true}}

	if err := validateFilter(mailbox, allow); err != nil {
		t.Errorf("a filter with only an opposite condition is refused: %v", err)
	}

	invalid := map[string]filterFields{
		"no name":                    {Conditions: database.FilterConditions{Domains: []string{"example.com"}}, Actions: database.FilterActions{Stop: true}},
		"no condition":               {Name: "Empty", Conditions: database.FilterConditions{Subject: []string{" "}, NotSubject: []string{""}}, Actions: database.FilterActions{Stop: true}},
		"no action":                  {Name: "Idle", Conditions: database.FilterConditions{Domains: []string{"example.com"}}, Actions: database.FilterActions{FolderID: new(string)}},
		"a bad domain":               {Name: "Bad", Conditions: database.FilterConditions{Domains: []string{"*.example.com"}}, Actions: database.FilterActions{Stop: true}},
		"a bad address":              {Name: "Bad", Conditions: database.FilterConditions{IPs: []string{"203.0.113"}}, Actions: database.FilterActions{Stop: true}},
		"text too long":              {Name: "Long", Conditions: database.FilterConditions{Content: []string{strings.Repeat("a", maxFilterTextLength+1)}}, Actions: database.FilterActions{Stop: true}},
		"too much text":              {Name: "Many", Conditions: database.FilterConditions{Subject: tooMany}, Actions: database.FilterActions{Stop: true}},
		"a name too long":            {Name: strings.Repeat("n", 51), Conditions: database.FilterConditions{Domains: []string{"example.com"}}, Actions: database.FilterActions{Stop: true}},
		"a bad domain not to match":  {Name: "Bad", Conditions: database.FilterConditions{NotDomains: []string{"*.example.com"}}, Actions: database.FilterActions{Stop: true}},
		"a bad address not to match": {Name: "Bad", Conditions: database.FilterConditions{NotIPs: []string{"203.0.113"}}, Actions: database.FilterActions{Stop: true}},
		"too much text not to match": {Name: "Many", Conditions: database.FilterConditions{NotContent: tooMany}, Actions: database.FilterActions{Stop: true}},
		"text too long not to match": {Name: "Long", Conditions: database.FilterConditions{NotSubject: []string{strings.Repeat("a", maxFilterTextLength+1)}}, Actions: database.FilterActions{Stop: true}},
	}

	for name, fields := range invalid {
		err := validateFilter(mailbox, &fields)

		if _, ok := err.(userError); !ok {
			t.Errorf("%s: got %v, want an error for the user", name, err)
		}
	}
}

func TestFilterNotes(t *testing.T) {
	mailbox := &database.MailboxDocument{Address: "you@example.com"}

	if note := filterNote(mailbox, filterResult{}); note != "" {
		t.Errorf("an email that matched no filter has the note %q", note)
	}

	if note := filterNote(mailbox, filterResult{matched: []string{"News"}}); note != `matched the filter "News" of you@example.com` {
		t.Errorf("the note for one filter is %q", note)
	}

	if note := filterNote(mailbox, filterResult{matched: []string{"News", "Read", "Stop"}}); note != `matched the filters "News", "Read" and "Stop" of you@example.com` {
		t.Errorf("the note for several filters is %q", note)
	}

	if note := rejectionNote(mailbox, filterResult{matched: []string{"News", "Block"}, rejected: true}); note != `the filter "Block" of you@example.com` {
		t.Errorf("the rejection note is %q", note)
	}
}
