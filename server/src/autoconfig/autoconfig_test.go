package autoconfig

import (
	"encoding/xml"
	"fmt"
	"strings"
	"testing"

	"main/src/config"
)

// outlookRequest is the request Outlook posts to look up a mailbox's settings
const outlookRequest = `<?xml version="1.0" encoding="utf-8"?>
<Autodiscover xmlns="http://schemas.microsoft.com/exchange/autodiscover/outlook/requestschema/2006">
    <Request>
        <EMailAddress>jane@example.com</EMailAddress>
        <AcceptableResponseSchema>http://schemas.microsoft.com/exchange/autodiscover/outlook/responseschema/2006a</AcceptableResponseSchema>
    </Request>
</Autodiscover>`

func TestMozilla(t *testing.T) {
	ports := config.New().Ports
	ports.POP3 = 0

	data, err := Mozilla("example.com", "mail.example.com", ports)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(string(data), xml.Header) {
		t.Errorf("the document has no XML declaration: %s", data)
	}

	if strings.Index(string(data), "<incomingServer") > strings.Index(string(data), "<outgoingServer") {
		t.Errorf("Mozilla's format needs the incoming servers before the outgoing ones: %s", data)
	}

	var document clientConfig

	if err = xml.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}

	if document.Version != "1.1" || document.Provider.ID != "example.com" || document.Provider.Domain != "example.com" {
		t.Errorf("the provider is %+v, version %q", document.Provider, document.Version)
	}

	incoming := []string{"imap 993 SSL", "imap 143 STARTTLS", "pop3 995 SSL"}
	outgoing := []string{"smtp 465 SSL", "smtp 587 STARTTLS"}

	for name, test := range map[string]struct {
		servers []mozillaServer
		want    []string
	}{"incoming": {document.Provider.Incoming, incoming}, "outgoing": {document.Provider.Outgoing, outgoing}} {
		got := make([]string, len(test.servers))

		for i, s := range test.servers {
			got[i] = fmt.Sprintf("%s %d %s", s.Type, s.Port, s.SocketType)

			if s.Hostname != "mail.example.com" || s.Username != "%EMAILADDRESS%" || s.Authentication != "password-cleartext" {
				t.Errorf("the %s server %+v is not the mail host with the email address as username", name, s)
			}
		}

		if strings.Join(got, ", ") != strings.Join(test.want, ", ") {
			t.Errorf("the %s servers are %v, want %v", name, got, test.want)
		}
	}
}

func TestParseAutodiscover(t *testing.T) {
	address, err := ParseAutodiscover(strings.NewReader(outlookRequest))

	if err != nil {
		t.Fatal(err)
	}

	if address != "jane@example.com" {
		t.Errorf("the address is %q", address)
	}

	activeSync := strings.Replace(outlookRequest, outlookSchema, "http://schemas.microsoft.com/exchange/autodiscover/mobilesync/responseschema/2006", 1)

	if _, err = ParseAutodiscover(strings.NewReader(activeSync)); err == nil {
		t.Error("a request for ActiveSync's schema was accepted")
	}

	if _, err = ParseAutodiscover(strings.NewReader("not xml")); err == nil {
		t.Error("a request that is not XML was accepted")
	}
}

func TestAutodiscover(t *testing.T) {
	data, err := Autodiscover("jane@example.com", "mail.example.com", config.New().Ports)

	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		`<Autodiscover xmlns="http://schemas.microsoft.com/exchange/autodiscover/responseschema/2006">`,
		`<Response xmlns="http://schemas.microsoft.com/exchange/autodiscover/outlook/responseschema/2006a">`,
		`<LoginName>jane@example.com</LoginName>`,
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("the response has no %s: %s", want, data)
		}
	}

	if got := autodiscoverProtocols(t, data); got != "IMAP 993 SSL, SMTP 465 SSL" {
		t.Errorf("the protocols are %s", got)
	}

	// Without the ports that use TLS from the first byte, STARTTLS is next; without IMAP, POP3
	ports := config.New().Ports
	ports.IMAPS, ports.IMAP, ports.POP3S, ports.Submissions = 0, 0, 0, 0

	data, err = Autodiscover("jane@example.com", "mail.example.com", ports)

	if err != nil {
		t.Fatal(err)
	}

	if got := autodiscoverProtocols(t, data); got != "POP3 110 TLS, SMTP 587 TLS" {
		t.Errorf("the protocols with only STARTTLS ports are %s", got)
	}
}

// autodiscoverProtocols summarizes the protocols of an Autodiscover response, as "TYPE port encryption" in order
func autodiscoverProtocols(t *testing.T, data []byte) string {
	var document autodiscoverResponse

	if err := xml.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}

	if document.Response.AccountType != "email" || document.Response.Action != "settings" {
		t.Errorf("the account is %+v", document.Response)
	}

	summary := make([]string, len(document.Response.Protocols))

	for i, protocol := range document.Response.Protocols {
		summary[i] = fmt.Sprintf("%s %d %s", protocol.Type, protocol.Port, protocol.Encryption)
	}

	return strings.Join(summary, ", ")
}
