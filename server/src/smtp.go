package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"time"

	"main/src/database"
	"main/src/inbound"

	gomessage "github.com/emersion/go-message"
	"github.com/emersion/go-message/mail"
	"github.com/emersion/go-message/textproto"
	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// maxRecipients is how many recipients one email can have
const maxRecipients = 100

var (
	errAuthRequired = &smtp.SMTPError{Code: 530, EnhancedCode: smtp.EnhancedCode{5, 7, 0}, Message: "Authentication required"}
	errRelayDenied  = &smtp.SMTPError{Code: 554, EnhancedCode: smtp.EnhancedCode{5, 7, 1}, Message: "Relay access denied: this server only accepts email for its own domains"}
	errNoMailbox    = &smtp.SMTPError{Code: 550, EnhancedCode: smtp.EnhancedCode{5, 1, 1}, Message: "No such mailbox here"}
	errTemporary    = &smtp.SMTPError{Code: 451, EnhancedCode: smtp.EnhancedCode{4, 3, 0}, Message: "Temporary server error, try again later"}
	errBadAddress   = &smtp.SMTPError{Code: 501, EnhancedCode: smtp.EnhancedCode{5, 1, 3}, Message: "Invalid address"}
)

// remoteIP is the address an SMTP client connects from
func remoteIP(conn *smtp.Conn) net.IP {
	if address, ok := conn.Conn().RemoteAddr().(*net.TCPAddr); ok {
		return address.IP
	}

	return nil
}

// receivedHeader is the Received header a server adds to every email it accepts
func receivedHeader(conn *smtp.Conn, protocol, recipient string) string {
	if _, ok := conn.TLSConnectionState(); ok {
		protocol += "S"
	}

	header := fmt.Sprintf("Received: from %s ([%s])\r\n\tby %s (Mailstead) with %s id %s", conn.Hostname(), remoteIP(conn), currentConfig().Hostname, protocol, RandomHexString(8))

	if len(recipient) > 0 {
		header += "\r\n\tfor <" + recipient + ">"
	}

	return header + ";\r\n\t" + time.Now().Format(time.RFC1123Z) + "\r\n"
}

// readMessage reads the data of an email from an SMTP client
func readMessage(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(r)

	if err != nil {
		if errors.Is(err, smtp.ErrDataTooLarge) {
			return nil, err
		}

		return nil, errTemporary
	}

	return data, nil
}

// headerOf parses the header of a raw message
func headerOf(raw []byte) (mail.Header, error) {
	header, err := textproto.ReadHeader(bufio.NewReader(bytes.NewReader(raw)))

	return mail.Header{Header: gomessage.Header{Header: header}}, err
}

// fromAddress is the address of a message's From header, lowercased, or "" when it has none
func fromAddress(header mail.Header) string {
	addresses, err := header.AddressList("From")

	if err != nil || len(addresses) < 1 {
		return ""
	}

	return strings.ToLower(addresses[0].Address)
}

// inboundSession receives email for the server's mailboxes from other mail servers, on port 25
type inboundSession struct {
	conn       *smtp.Conn
	from       string
	recipients []string
	mailboxes  map[string]*database.MailboxDocument
	domainIDs  map[string]bool
}

func newInboundSession(conn *smtp.Conn) (smtp.Session, error) {
	if !ready.Load() {
		return nil, errTemporary
	}

	return &inboundSession{conn: conn, mailboxes: make(map[string]*database.MailboxDocument), domainIDs: make(map[string]bool)}, nil
}

func (s *inboundSession) Reset() {
	s.from = ""
	s.recipients = nil
	s.mailboxes = make(map[string]*database.MailboxDocument)
	s.domainIDs = make(map[string]bool)
}

func (s *inboundSession) Logout() error {
	return nil
}

func (s *inboundSession) Mail(from string, opts *smtp.MailOptions) error {
	s.from = from

	return nil
}

func (s *inboundSession) Rcpt(to string, opts *smtp.RcptOptions) error {
	address, err := NormalizeAddress(to)

	if err != nil {
		return errBadAddress
	}

	domain, mailbox, err := recipientMailbox(address)

	if err != nil {
		return errTemporary
	}

	if domain == nil {
		logEvent(database.EventDocument{Direction: database.EventDirectionInbound, Status: database.EventStatusRejected, From: s.from, To: []string{address}, Remote: remoteIP(s.conn).String(), Detail: "Relay denied: the recipient is not on one of this server's domains"})

		return errRelayDenied
	}

	if mailbox == nil {
		logEvent(database.EventDocument{Direction: database.EventDirectionInbound, Status: database.EventStatusRejected, From: s.from, To: []string{address}, Remote: remoteIP(s.conn).String(), Detail: "The mailbox does not exist"})
		db.IncrementStats(bson.M{"rejected": 1})
		db.IncrementDomainStats(domain.ID, bson.M{"rejected": 1})

		return errNoMailbox
	}

	s.recipients = append(s.recipients, address)
	s.mailboxes[mailbox.ID] = mailbox
	s.domainIDs[domain.ID] = true

	return nil
}

func (s *inboundSession) Data(r io.Reader) error {
	raw, err := readMessage(r)

	if err != nil {
		return err
	}

	header, _ := headerOf(raw)
	from := fromAddress(header)
	subject, _ := header.Subject()

	fromDomain := ""

	if len(from) > 0 {
		fromDomain = DomainOf(from)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	defer cancel()

	ip := remoteIP(s.conn)
	auth := inbound.Authenticate(ctx, net.DefaultResolver, ip, s.conn.Hostname(), s.from, fromDomain, raw)
	reject, junk := auth.Verdict()

	event := database.EventDocument{Direction: database.EventDirectionInbound, From: firstNonEmpty(from, s.from), To: s.recipients, Subject: subject, Remote: ip.String()}

	if reject {
		event.Status = database.EventStatusRejected
		event.Detail = "Rejected by the DMARC policy of " + fromDomain
		logEvent(event)
		db.IncrementStats(bson.M{"rejected": 1})

		for domainID := range s.domainIDs {
			db.IncrementDomainStats(domainID, bson.M{"rejected": 1})
		}

		return &smtp.SMTPError{Code: 550, EnhancedCode: smtp.EnhancedCode{5, 7, 1}, Message: "Rejected by the sender domain's DMARC policy"}
	}

	recipient := ""

	if len(s.recipients) == 1 {
		recipient = s.recipients[0]
	}

	var prefix bytes.Buffer

	prefix.WriteString("Return-Path: <" + s.from + ">\r\n")
	prefix.WriteString(receivedHeader(s.conn, "ESMTP", recipient))
	prefix.WriteString(auth.ResultsHeader(currentConfig().Hostname, s.from))

	stored := append(prefix.Bytes(), raw...)
	results := &database.MessageAuth{SPF: auth.SPF, DKIM: auth.DKIM, DMARC: auth.DMARC}

	for _, mailbox := range s.mailboxes {
		if err = deliverLocal(mailbox, stored, junk, results); err != nil {
			slog.Error("Could not store a received email", slog.String("mailbox", mailbox.Address), slog.String("error", err.Error()))

			return errTemporary
		}
	}

	event.Status = database.EventStatusDelivered
	event.Detail = fmt.Sprintf("SPF %s, DKIM %s, DMARC %s", auth.SPF, auth.DKIM, auth.DMARC)

	if junk {
		event.Status = database.EventStatusJunk
		event.Detail += "; delivered to Junk"
	}

	logEvent(event)
	db.IncrementStats(bson.M{"received": 1})

	for domainID := range s.domainIDs {
		db.IncrementDomainStats(domainID, bson.M{"received": 1})
	}

	return nil
}

// submissionSession accepts email from signed-in mailboxes to send, on ports 587 and 465
type submissionSession struct {
	conn       *smtp.Conn
	mailbox    *database.MailboxDocument
	domain     *database.DomainDocument
	from       string
	recipients []string
}

func newSubmissionSession(conn *smtp.Conn) (smtp.Session, error) {
	if !ready.Load() {
		return nil, errTemporary
	}

	return &submissionSession{conn: conn}, nil
}

func (s *submissionSession) AuthMechanisms() []string {
	return []string{sasl.Plain, sasl.Login}
}

func (s *submissionSession) Auth(mechanism string) (sasl.Server, error) {
	authenticate := func(username, password string) error {
		mailbox, err := authenticateMailbox(remoteIP(s.conn), username, password)

		if err != nil {
			return &smtp.SMTPError{Code: 535, EnhancedCode: smtp.EnhancedCode{5, 7, 8}, Message: "Invalid credentials"}
		}

		domain, err := db.FindOneDomain(bson.M{"_id": mailbox.DomainID})

		if err != nil || domain == nil {
			return errTemporary
		}

		s.mailbox = mailbox
		s.domain = domain

		return nil
	}

	switch mechanism {
	case sasl.Plain:
		return sasl.NewPlainServer(func(identity, username, password string) error {
			if len(identity) > 0 && !strings.EqualFold(identity, username) {
				return &smtp.SMTPError{Code: 535, EnhancedCode: smtp.EnhancedCode{5, 7, 8}, Message: "Invalid credentials"}
			}

			return authenticate(username, password)
		}), nil
	case sasl.Login:
		return &loginServer{authenticate: authenticate}, nil
	}

	return nil, smtp.ErrAuthUnknownMechanism
}

func (s *submissionSession) Reset() {
	s.from = ""
	s.recipients = nil
}

func (s *submissionSession) Logout() error {
	return nil
}

func (s *submissionSession) Mail(from string, opts *smtp.MailOptions) error {
	if s.mailbox == nil {
		return errAuthRequired
	}

	if !strings.EqualFold(from, s.mailbox.Address) {
		return &smtp.SMTPError{Code: 553, EnhancedCode: smtp.EnhancedCode{5, 7, 1}, Message: "You can only send from " + s.mailbox.Address}
	}

	s.from = s.mailbox.Address

	return nil
}

func (s *submissionSession) Rcpt(to string, opts *smtp.RcptOptions) error {
	if s.mailbox == nil {
		return errAuthRequired
	}

	address, err := NormalizeAddress(to)

	if err != nil {
		return errBadAddress
	}

	domain, mailbox, err := recipientMailbox(address)

	if err != nil {
		return errTemporary
	}

	if domain != nil && mailbox == nil {
		return errNoMailbox
	}

	s.recipients = append(s.recipients, address)

	return nil
}

func (s *submissionSession) Data(r io.Reader) error {
	if s.mailbox == nil {
		return errAuthRequired
	}

	raw, err := readMessage(r)

	if err != nil {
		return err
	}

	header, err := headerOf(raw)

	if err != nil {
		return &smtp.SMTPError{Code: 554, EnhancedCode: smtp.EnhancedCode{5, 6, 0}, Message: "The message header is malformed"}
	}

	if from := fromAddress(header); from != s.mailbox.Address {
		return &smtp.SMTPError{Code: 553, EnhancedCode: smtp.EnhancedCode{5, 7, 1}, Message: "The From address must be " + s.mailbox.Address}
	}

	var prefix bytes.Buffer

	prefix.WriteString(receivedHeader(s.conn, "ESMTPA", ""))

	if !header.Has("Date") {
		prefix.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	}

	if !header.Has("Message-Id") {
		prefix.WriteString("Message-ID: <" + RandomHexString(16) + "@" + s.domain.Name + ">\r\n")
	}

	subject, _ := header.Subject()

	err = sendMessage(&outgoing{
		domain:     s.domain,
		sender:     s.mailbox,
		from:       s.from,
		recipients: s.recipients,
		raw:        append(prefix.Bytes(), raw...),
		subject:    subject,
	})

	if err != nil {
		slog.Error("Could not send a submitted email", slog.String("mailbox", s.mailbox.Address), slog.String("error", err.Error()))

		return errTemporary
	}

	return nil
}

// loginServer is the server side of the LOGIN mechanism, which some older email apps still use
type loginServer struct {
	authenticate func(username, password string) error
	username     string
	step         int
}

func (l *loginServer) Next(response []byte) ([]byte, bool, error) {
	switch l.step {
	case 0:
		l.step++

		if response == nil {
			return []byte("Username:"), false, nil
		}

		l.username = string(response)
		l.step++

		return []byte("Password:"), false, nil
	case 1:
		l.username = string(response)
		l.step++

		return []byte("Password:"), false, nil
	default:
		return nil, true, l.authenticate(l.username, string(response))
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if len(value) > 0 {
			return value
		}
	}

	return ""
}
