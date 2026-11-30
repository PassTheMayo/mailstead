package message

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"main/src/database"

	gomessage "github.com/emersion/go-message"
	_ "github.com/emersion/go-message/charset"
	"github.com/emersion/go-message/mail"
)

const (
	// previewLength is how many characters of an email's text lists show under its subject
	previewLength = 200

	// maxInlineImageSize is the largest inline image (one referenced by cid: from the HTML) embedded into the HTML as a
	// data: URL for webmail; larger ones are only listed as attachments
	maxInlineImageSize = 5 * 1024 * 1024
)

// cidPattern matches the cid: references to inline images in HTML attributes
var cidPattern = regexp.MustCompile(`(?i)(["'(])cid:([^"')\s]+)`)

// Summary is what lists and searches show of an email, parsed once when it is stored
type Summary struct {
	MessageID      string
	Subject        string
	From           *database.Address
	To             []database.Address
	Cc             []database.Address
	Date           *time.Time
	Preview        string
	HasAttachments bool
}

// Parsed is an email taken apart for reading in webmail
type Parsed struct {
	Summary
	ReplyTo     []database.Address
	References  []string
	Text        string
	HTML        string
	Attachments []*Attachment
}

type Attachment struct {
	Index       int    `json:"index"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
	Inline      bool   `json:"inline"`
	ContentID   string `json:"-"`
	Data        []byte `json:"-"`
}

// Summarize parses what lists show of an email. It never fails: a message that cannot be parsed has an empty summary.
func Summarize(raw []byte) Summary {
	parsed, err := Parse(raw)

	if err != nil {
		return Summary{}
	}

	return parsed.Summary
}

// Parse takes an email apart into its headers, its text and HTML bodies and its attachments. Parts in unknown
// charsets or encodings are kept as they are rather than failing the whole message.
func Parse(raw []byte) (*Parsed, error) {
	reader, err := mail.CreateReader(bytes.NewReader(raw))

	if err != nil && !gomessage.IsUnknownCharset(err) && !gomessage.IsUnknownEncoding(err) {
		return nil, err
	}

	parsed := &Parsed{}
	header := reader.Header

	parsed.MessageID, _ = header.MessageID()
	parsed.Subject, _ = header.Subject()
	parsed.References, _ = header.MsgIDList("References")

	if date, err := header.Date(); err == nil && !date.IsZero() {
		parsed.Date = &date
	}

	if from := addressList(header, "From"); len(from) > 0 {
		parsed.From = &from[0]
	}

	parsed.To = addressList(header, "To")
	parsed.Cc = addressList(header, "Cc")
	parsed.ReplyTo = addressList(header, "Reply-To")

	for {
		part, err := reader.NextPart()

		if err == io.EOF {
			break
		}

		if err != nil && !gomessage.IsUnknownCharset(err) && !gomessage.IsUnknownEncoding(err) {
			// Keep what was read before a malformed part rather than failing the whole message
			break
		}

		data, err := io.ReadAll(part.Body)

		if err != nil {
			break
		}

		var partHeader gomessage.Header

		switch h := part.Header.(type) {
		case *mail.InlineHeader:
			partHeader = h.Header
		case *mail.AttachmentHeader:
			partHeader = h.Header
		}

		contentType, params, _ := partHeader.ContentType()
		disposition, dispositionParams, _ := partHeader.ContentDisposition()
		filename := decodeWords(firstNonEmpty(dispositionParams["filename"], params["name"]))
		body := disposition != "attachment" && len(filename) < 1

		switch {
		case body && contentType == "text/plain":
			parsed.Text = appendBody(parsed.Text, string(data))
		case body && contentType == "text/html":
			parsed.HTML = appendBody(parsed.HTML, string(data))
		default:
			// A part with a Content-ID can be shown inside the HTML; whether it is decides below if it is an attachment
			contentID := strings.Trim(partHeader.Get("Content-Id"), "<> ")

			parsed.Attachments = append(parsed.Attachments, &Attachment{
				Filename:    defaultFilename(filename, contentType),
				ContentType: contentType,
				Size:        len(data),
				Inline:      len(contentID) > 0 && disposition != "attachment",
				ContentID:   contentID,
				Data:        data,
			})
		}
	}

	for index, attachment := range parsed.Attachments {
		attachment.Index = index

		if !attachment.Inline || !strings.Contains(parsed.HTML, "cid:"+attachment.ContentID) {
			attachment.Inline = false
			parsed.HasAttachments = true
		}
	}

	if len(parsed.Text) > 0 {
		parsed.Preview = preview(parsed.Text)
	} else {
		parsed.Preview = preview(HTMLToText(parsed.HTML))
	}

	return parsed, nil
}

// HTMLWithInlineImages returns the HTML body with its cid: references to inline images replaced by data: URLs, so
// webmail can show them without fetching anything
func (p *Parsed) HTMLWithInlineImages() string {
	images := make(map[string]*Attachment)

	for _, attachment := range p.Attachments {
		if attachment.Inline && len(attachment.Data) <= maxInlineImageSize {
			images[strings.ToLower(attachment.ContentID)] = attachment
		}
	}

	return cidPattern.ReplaceAllStringFunc(p.HTML, func(match string) string {
		groups := cidPattern.FindStringSubmatch(match)
		image, ok := images[strings.ToLower(groups[2])]

		if !ok {
			return match
		}

		return fmt.Sprintf("%sdata:%s;base64,%s", groups[1], image.ContentType, base64.StdEncoding.EncodeToString(image.Data))
	})
}

func addressList(header mail.Header, key string) []database.Address {
	list, err := header.AddressList(key)

	if err != nil || len(list) < 1 {
		// Fall back to the raw value for malformed headers, so at least something is shown
		if value := strings.TrimSpace(header.Get(key)); len(value) > 0 && err != nil {
			decoded, decodeErr := new(mime.WordDecoder).DecodeHeader(value)

			if decodeErr != nil {
				decoded = value
			}

			return []database.Address{{Address: decoded}}
		}

		return []database.Address{}
	}

	result := make([]database.Address, 0, len(list))

	for _, address := range list {
		result = append(result, database.Address{Name: address.Name, Address: address.Address})
	}

	return result
}

func appendBody(existing, body string) string {
	if !utf8.ValidString(body) {
		body = strings.ToValidUTF8(body, "�")
	}

	if len(existing) < 1 {
		return body
	}

	return existing + "\n\n" + body
}

// preview is the start of a text, on one line
func preview(text string) string {
	text = strings.Join(strings.Fields(text), " ")

	if utf8.RuneCountInString(text) <= previewLength {
		return text
	}

	return string([]rune(text)[:previewLength])
}

func defaultFilename(filename, contentType string) string {
	if len(filename) > 0 {
		return filename
	}

	if contentType == "message/rfc822" {
		return "message.eml"
	}

	if extensions, _ := mime.ExtensionsByType(contentType); len(extensions) > 0 {
		return "attachment" + extensions[0]
	}

	return "attachment"
}

// decodeWords decodes the MIME encoded-words some email apps use in filenames, such as =?utf-8?q?r=C3=A9sum=C3=A9.pdf?=
func decodeWords(value string) string {
	decoded, err := new(mime.WordDecoder).DecodeHeader(value)

	if err != nil {
		return value
	}

	return decoded
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if len(value) > 0 {
			return value
		}
	}

	return ""
}
