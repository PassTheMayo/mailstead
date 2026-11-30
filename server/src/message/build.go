package message

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"main/src/database"

	"github.com/emersion/go-message/mail"
)

// Compose is an email to build: its sender and recipients, its text, HTML or both, and attachments. Bcc recipients
// are not part of the message, only of the envelope it is sent with.
type Compose struct {
	From        database.Address
	To          []database.Address
	Cc          []database.Address
	ReplyTo     []database.Address
	Subject     string
	Text        string
	HTML        string
	InReplyTo   string
	References  []string
	Attachments []ComposeAttachment
}

type ComposeAttachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

// Build turns a Compose into an RFC 5322 message. An email with only HTML also gets a plain text version made from it,
// since mail providers trust HTML-only email less.
func Build(c *Compose) ([]byte, string, error) {
	if len(c.Text) < 1 && len(c.HTML) < 1 && len(c.Attachments) < 1 {
		return nil, "", errors.New("an email needs text, HTML or an attachment")
	}

	text := c.Text

	if len(text) < 1 && len(c.HTML) > 0 {
		text = HTMLToText(c.HTML)
	}

	messageID := NewMessageID(c.From.Address)

	var header mail.Header

	header.SetDate(time.Now())
	header.SetMessageID(messageID)
	header.SetAddressList("From", toMailAddresses([]database.Address{c.From}))
	header.SetSubject(c.Subject)

	if len(c.To) > 0 {
		header.SetAddressList("To", toMailAddresses(c.To))
	}

	if len(c.Cc) > 0 {
		header.SetAddressList("Cc", toMailAddresses(c.Cc))
	}

	if len(c.ReplyTo) > 0 {
		header.SetAddressList("Reply-To", toMailAddresses(c.ReplyTo))
	}

	if len(c.InReplyTo) > 0 {
		header.SetMsgIDList("In-Reply-To", []string{strings.Trim(c.InReplyTo, "<>")})
	}

	if len(c.References) > 0 {
		references := make([]string, 0, len(c.References))

		for _, reference := range c.References {
			references = append(references, strings.Trim(reference, "<>"))
		}

		header.SetMsgIDList("References", references)
	}

	var buffer bytes.Buffer

	if len(c.Attachments) < 1 {
		if err := writeBody(&buffer, header, text, c.HTML); err != nil {
			return nil, "", err
		}

		return buffer.Bytes(), messageID, nil
	}

	writer, err := mail.CreateWriter(&buffer, header)

	if err != nil {
		return nil, "", err
	}

	if len(text) > 0 || len(c.HTML) > 0 {
		inline, err := writer.CreateInline()

		if err != nil {
			return nil, "", err
		}

		if err = writeAlternatives(inline, text, c.HTML); err != nil {
			return nil, "", err
		}

		if err = inline.Close(); err != nil {
			return nil, "", err
		}
	}

	for _, attachment := range c.Attachments {
		var attachmentHeader mail.AttachmentHeader

		attachmentHeader.SetContentType(attachmentContentType(attachment), nil)
		attachmentHeader.SetFilename(attachment.Filename)
		attachmentHeader.Set("Content-Transfer-Encoding", "base64")

		part, err := writer.CreateAttachment(attachmentHeader)

		if err != nil {
			return nil, "", err
		}

		if _, err = part.Write(attachment.Data); err != nil {
			return nil, "", err
		}

		if err = part.Close(); err != nil {
			return nil, "", err
		}
	}

	if err = writer.Close(); err != nil {
		return nil, "", err
	}

	return buffer.Bytes(), messageID, nil
}

// NewMessageID returns a new Message-ID (without angle brackets) on the domain of the sender's address
func NewMessageID(from string) string {
	domain := "localhost"

	if at := strings.LastIndex(from, "@"); at >= 0 {
		domain = from[at+1:]
	}

	data := make([]byte, 16)

	if _, err := rand.Read(data); err != nil {
		panic(err)
	}

	return hex.EncodeToString(data) + "@" + domain
}

// writeBody writes a message without attachments: a single text or HTML part, or both as alternatives
func writeBody(w io.Writer, header mail.Header, text, html string) error {
	if len(text) > 0 && len(html) > 0 {
		writer, err := mail.CreateInlineWriter(w, header)

		if err != nil {
			return err
		}

		if err = writeAlternatives(writer, text, html); err != nil {
			return err
		}

		return writer.Close()
	}

	contentType, body := "text/plain", text

	if len(html) > 0 {
		contentType, body = "text/html", html
	}

	header.SetContentType(contentType, map[string]string{"charset": "utf-8"})

	writer, err := mail.CreateSingleInlineWriter(w, header)

	if err != nil {
		return err
	}

	if _, err = io.WriteString(writer, body); err != nil {
		return err
	}

	return writer.Close()
}

// writeAlternatives writes the text and HTML parts of a multipart/alternative body, text first as RFC 2046 orders them
func writeAlternatives(writer *mail.InlineWriter, text, html string) error {
	parts := []struct {
		contentType string
		body        string
	}{
		{"text/plain", text},
		{"text/html", html},
	}

	for _, part := range parts {
		if len(part.body) < 1 {
			continue
		}

		var inlineHeader mail.InlineHeader

		inlineHeader.SetContentType(part.contentType, map[string]string{"charset": "utf-8"})
		inlineHeader.Set("Content-Transfer-Encoding", "quoted-printable")

		partWriter, err := writer.CreatePart(inlineHeader)

		if err != nil {
			return err
		}

		if _, err = io.WriteString(partWriter, part.body); err != nil {
			return err
		}

		if err = partWriter.Close(); err != nil {
			return err
		}
	}

	return nil
}

func attachmentContentType(attachment ComposeAttachment) string {
	if len(attachment.ContentType) > 0 {
		if mediaType, _, err := mime.ParseMediaType(attachment.ContentType); err == nil {
			return mediaType
		}
	}

	if byExtension := mime.TypeByExtension(filepath.Ext(attachment.Filename)); len(byExtension) > 0 {
		if mediaType, _, err := mime.ParseMediaType(byExtension); err == nil {
			return mediaType
		}
	}

	return "application/octet-stream"
}

func toMailAddresses(addresses []database.Address) []*mail.Address {
	result := make([]*mail.Address, 0, len(addresses))

	for _, address := range addresses {
		result = append(result, &mail.Address{Name: address.Name, Address: address.Address})
	}

	return result
}
