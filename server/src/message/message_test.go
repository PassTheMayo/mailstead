package message

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"main/src/database"

	"github.com/emersion/go-msgauth/dkim"
)

func TestBuildAndParse(t *testing.T) {
	raw, messageID, err := Build(&Compose{
		From:        database.Address{Name: "Zoë Example", Address: "zoe@example.com"},
		To:          []database.Address{{Address: "bob@example.org"}},
		Subject:     "Grüße",
		HTML:        "<p>Hello <b>there</b></p><p><a href=\"https://example.com\">a link</a></p>",
		Attachments: []ComposeAttachment{{Filename: "report.pdf", Data: []byte("%PDF-1.4")}},
	})

	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasSuffix(messageID, "@example.com") {
		t.Errorf("message ID %q is not on the sender's domain", messageID)
	}

	parsed, err := Parse(raw)

	if err != nil {
		t.Fatal(err)
	}

	if parsed.Subject != "Grüße" || parsed.From.Name != "Zoë Example" {
		t.Errorf("headers did not round-trip: %q from %q", parsed.Subject, parsed.From.Name)
	}

	if !strings.Contains(parsed.Text, "Hello there") || !strings.Contains(parsed.Text, "(https://example.com)") {
		t.Errorf("the plain text version made from the HTML is %q", parsed.Text)
	}

	if len(parsed.Attachments) != 1 || parsed.Attachments[0].ContentType != "application/pdf" || !parsed.HasAttachments {
		t.Errorf("the attachment did not round-trip: %+v", parsed.Attachments)
	}
}

func TestInlineImages(t *testing.T) {
	raw := strings.Join([]string{
		"From: a@example.com",
		"Content-Type: multipart/related; boundary=b",
		"",
		"--b",
		"Content-Type: text/html",
		"",
		`<img src="cid:logo@x">`,
		"--b",
		"Content-Type: image/png",
		"Content-Id: <logo@x>",
		"Content-Transfer-Encoding: base64",
		"",
		"iVBORw0KGgo=",
		"--b--",
		"",
	}, "\r\n")

	parsed, err := Parse([]byte(raw))

	if err != nil {
		t.Fatal(err)
	}

	if parsed.HasAttachments {
		t.Error("an image the HTML shows inline counts as an attachment")
	}

	if html := parsed.HTMLWithInlineImages(); !strings.Contains(html, `src="data:image/png;base64,`) {
		t.Errorf("the inline image was not embedded: %s", html)
	}
}

func TestDKIMSignature(t *testing.T) {
	file := filepath.Join(t.TempDir(), "example.com.pem")
	publicKey, err := GenerateDKIMKey(file)

	if err != nil {
		t.Fatal(err)
	}

	key, err := LoadDKIMKey(file)

	if err != nil {
		t.Fatal(err)
	}

	raw, _, err := Build(&Compose{From: database.Address{Address: "a@example.com"}, To: []database.Address{{Address: "b@example.org"}}, Subject: "Signed", Text: "Body"})

	if err != nil {
		t.Fatal(err)
	}

	signed, err := SignDKIM(raw, "example.com", "mailstead", key)

	if err != nil {
		t.Fatal(err)
	}

	verifications, err := dkim.VerifyWithOptions(bytes.NewReader(signed), &dkim.VerifyOptions{
		LookupTXT: func(name string) ([]string, error) {
			if name != "mailstead._domainkey.example.com" {
				t.Errorf("looked up %s", name)
			}

			return []string{"v=DKIM1; k=rsa; p=" + publicKey}, nil
		},
	})

	if err != nil || len(verifications) != 1 || verifications[0].Err != nil {
		t.Fatalf("the signature does not verify: %v %+v", err, verifications)
	}
}

func TestHTMLToText(t *testing.T) {
	cases := map[string]string{
		`<p>Numbers are up <b>12%</b>.</p><p>Next</p>`:             "Numbers are up 12%.\nNext",
		`<div>Hello <a href="https://example.com">there</a></div>`: "Hello there (https://example.com)",
		`<style>p{color:red}</style><p>Visible</p>`:                "Visible",
		`Line one<br>Line two`:                                     "Line one\nLine two",
	}

	for source, want := range cases {
		if got := HTMLToText(source); got != want {
			t.Errorf("HTMLToText(%q) = %q, want %q", source, got, want)
		}
	}
}
