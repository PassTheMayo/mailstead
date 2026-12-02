package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net"
	"slices"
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

const (
	// maxRecipients is how many recipients one email can have
	maxRecipients = 100

	// maxHops is how many Received headers a received email can have before it is taken to be caught in a loop, such
	// as between two servers forwarding to each other
	maxHops = 50
)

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

// inboundSession receives email for the server's addresses from other mail servers, on port 25. It is stored in the
// mailboxes its recipients lead to, as their filters say, and forwarded to the addresses on other servers they lead to;
// returns are the original senders of forwarded email that bounces were sent back for.
type inboundSession struct {
	conn       *smtp.Conn
	from       string
	recipients []string
	mailboxes  map[string]*database.MailboxDocument
	forwards   []forward
	returns    []forward
	domainIDs  map[string]bool
}

func newInboundSession(conn *smtp.Conn) (smtp.Session, error) {
	if !ready.Load() {
		return nil, errTemporary
	}

	session := &inboundSession{conn: conn}
	session.Reset()

	return session, nil
}

func (s *inboundSession) Reset() {
	s.from = ""
	s.recipients = nil
	s.mailboxes = make(map[string]*database.MailboxDocument)
	s.forwards = nil
	s.returns = nil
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

	route, err := routeRecipient(address)

	if err != nil {
		return errTemporary
	}

	if route.domain == nil {
		logEvent(database.EventDocument{Direction: database.EventDirectionInbound, Status: database.EventStatusRejected, From: s.from, To: []string{address}, Remote: remoteIP(s.conn).String(), Detail: "Relay denied: the recipient is not on one of this server's domains"})

		return errRelayDenied
	}

	// A bounce of an email this server forwarded comes to the SRS address it was sent from, and goes back to the
	// email's original sender
	if sender, ok := srsRewriter.Reverse(address, time.Now()); ok {
		s.recipients = append(s.recipients, address)
		s.returns = append(s.returns, forward{address: sender, domain: route.domain})
		s.domainIDs[route.domain.ID] = true

		return nil
	}

	if route.empty() {
		logEvent(database.EventDocument{Direction: database.EventDirectionInbound, Status: database.EventStatusRejected, From: s.from, To: []string{address}, Remote: remoteIP(s.conn).String(), Detail: "The mailbox does not exist"})
		db.IncrementStats(bson.M{"rejected": 1})
		db.IncrementDomainStats(route.domain.ID, bson.M{"rejected": 1})

		return errNoMailbox
	}

	s.recipients = append(s.recipients, address)
	s.domainIDs[route.domain.ID] = true

	for _, mailbox := range route.mailboxes {
		s.mailboxes[mailbox.ID] = mailbox
	}

	for _, f := range route.forwards {
		if !slices.ContainsFunc(s.forwards, func(existing forward) bool { return existing.address == f.address }) {
			s.forwards = append(s.forwards, f)
		}
	}

	return nil
}

// reject logs a received email as rejected and counts it against the recipients' domains
func (s *inboundSession) reject(event database.EventDocument, detail string) {
	event.Status = database.EventStatusRejected
	event.Detail = detail
	logEvent(event)
	db.IncrementStats(bson.M{"rejected": 1})

	for domainID := range s.domainIDs {
		db.IncrementDomainStats(domainID, bson.M{"rejected": 1})
	}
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
	event := database.EventDocument{Direction: database.EventDirectionInbound, From: firstNonEmpty(from, s.from), To: s.recipients, Subject: subject, Remote: ip.String()}

	if len(header.Values("Received")) > maxHops {
		s.reject(event, fmt.Sprintf("More than %d Received headers: the email may be caught in a forwarding loop", maxHops))

		return &smtp.SMTPError{Code: 554, EnhancedCode: smtp.EnhancedCode{5, 4, 6}, Message: "Too many hops: the email may be caught in a forwarding loop"}
	}

	auth := inbound.Authenticate(ctx, net.DefaultResolver, ip, s.conn.Hostname(), s.from, fromDomain, raw)
	reject, junk := auth.Verdict()

	if reject {
		s.reject(event, "Rejected by the DMARC policy of "+fromDomain)

		return &smtp.SMTPError{Code: 550, EnhancedCode: smtp.EnhancedCode{5, 7, 1}, Message: "Rejected by the sender domain's DMARC policy"}
	}

	// Junk is never forwarded, so email that would only be forwarded is refused instead, telling a genuine sender
	if junk && len(s.mailboxes) < 1 && len(s.returns) < 1 {
		s.reject(event, fmt.Sprintf("SPF %s, DKIM %s, DMARC %s; refused rather than forwarding junk", auth.SPF, auth.DKIM, auth.DMARC))

		return &smtp.SMTPError{Code: 550, EnhancedCode: smtp.EnhancedCode{5, 7, 1}, Message: "The email failed the sender domain's authentication checks"}
	}

	// Each mailbox's filters run before anything is stored, so an email they all reject can still be refused
	email := &incomingEmail{sender: s.from, from: from, ip: ip, subject: subject, raw: raw}
	mailboxes := slices.SortedFunc(maps.Values(s.mailboxes), func(a, b *database.MailboxDocument) int { return strings.Compare(a.Address, b.Address) })
	filtered := make([]filterResult, len(mailboxes))
	accepted := 0

	var filterNotes, rejections []string

	for i, mailbox := range mailboxes {
		if filtered[i], err = filterEmail(mailbox, email); err != nil {
			slog.Error("Could not run a mailbox's filters", slog.String("mailbox", mailbox.Address), slog.String("error", err.Error()))

			return errTemporary
		}

		if filtered[i].rejected {
			rejections = append(rejections, rejectionNote(mailbox, filtered[i]))

			continue
		}

		accepted++

		if note := filterNote(mailbox, filtered[i]); len(note) > 0 {
			filterNotes = append(filterNotes, note)
		}
	}

	// An email the filters of every mailbox it would be stored in reject is refused, so it is not forwarded anywhere
	// either and its sender learns it was not delivered
	if len(mailboxes) > 0 && accepted < 1 {
		s.reject(event, "Rejected by "+strings.Join(rejections, ", "))

		return &smtp.SMTPError{Code: 550, EnhancedCode: smtp.EnhancedCode{5, 7, 1}, Message: "Rejected by the recipient's filters"}
	}

	recipient := ""

	if len(s.recipients) == 1 {
		recipient = s.recipients[0]
	}

	received := receivedHeader(s.conn, "ESMTP", recipient)

	var prefix bytes.Buffer

	prefix.WriteString("Return-Path: <" + s.from + ">\r\n")
	prefix.WriteString(received)
	prefix.WriteString(auth.ResultsHeader(currentConfig().Hostname, s.from))

	stored := append(prefix.Bytes(), raw...)
	results := &database.MessageAuth{SPF: auth.SPF, DKIM: auth.DKIM, DMARC: auth.DMARC}

	for i, mailbox := range mailboxes {
		if filtered[i].rejected {
			continue
		}

		if err = deliverLocal(mailbox, stored, junk, results, filtered[i]); err != nil {
			slog.Error("Could not store a received email", slog.String("mailbox", mailbox.Address), slog.String("error", err.Error()))

			return errTemporary
		}
	}

	// Forwarded copies carry this server's Received header, but not the Return-Path and Authentication-Results headers
	// only meant for its own mailboxes
	forwarded := append([]byte(received), raw...)

	event.Status = database.EventStatusDelivered
	event.Detail = fmt.Sprintf("SPF %s, DKIM %s, DMARC %s", auth.SPF, auth.DKIM, auth.DMARC)

	if junk {
		event.Status = database.EventStatusJunk
		event.Detail += "; delivered to Junk"
	}

	for _, note := range filterNotes {
		event.Detail += "; " + note
	}

	for _, rejection := range rejections {
		event.Detail += "; rejected by " + rejection
	}

	if len(s.forwards) > 0 {
		addresses := make([]string, len(s.forwards))

		for i, f := range s.forwards {
			addresses[i] = f.address
		}

		if junk {
			event.Detail += "; not forwarded to " + strings.Join(addresses, ", ") + " as it is junk"
		} else if err = forwardMessage(s.from, forwarded, subject, s.forwards); err != nil {
			slog.Error("Could not forward a received email", slog.String("error", err.Error()))

			return errTemporary
		} else {
			event.Detail += "; forwarded to " + strings.Join(addresses, ", ")
		}
	}

	for _, r := range s.returns {
		if err = returnBounce(r.domain, r.address, forwarded, subject); err != nil {
			slog.Error("Could not return a bounce to its sender", slog.String("error", err.Error()))

			return errTemporary
		}

		event.Detail += "; a bounce of a forwarded email, returned to " + r.address
	}

	logEvent(event)
	db.IncrementStats(bson.M{"received": 1})

	for domainID := range s.domainIDs {
		db.IncrementDomainStats(domainID, bson.M{"received": 1})
	}

	return nil
}

// submissionSession accepts email to send, on ports 587 and 465. It signs in as a mailbox (its address and password),
// which sends from its own address, or as a domain (its name and one of its API keys), which sends from any address of
// the domain, whether or not it has a mailbox. Domain is set once signed in either way.
type submissionSession struct {
	conn       *smtp.Conn
	mailbox    *database.MailboxDocument
	key        *database.APIKeyDocument
	domain     *database.DomainDocument
	from       string
	recipients []string
}

// canSendFrom tells whether the signed-in mailbox or domain may send from an address
func (s *submissionSession) canSendFrom(address string) bool {
	if s.mailbox != nil {
		return address == s.mailbox.Address
	}

	return strings.Contains(address, "@") && DomainOf(address) == s.domain.Name
}

// senders describes the addresses the session may send from, for error messages
func (s *submissionSession) senders() string {
	if s.mailbox != nil {
		return s.mailbox.Address
	}

	return "an address at " + s.domain.Name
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
		// A username without an @ is a domain's name, signing in with one of its API keys
		if !strings.Contains(username, "@") {
			domain, key, err := authenticateDomain(remoteIP(s.conn), username, password)

			if errors.Is(err, errAddressNotAllowed) {
				return &smtp.SMTPError{Code: 535, EnhancedCode: smtp.EnhancedCode{5, 7, 1}, Message: "This API key cannot be used from " + remoteIP(s.conn).String()}
			}

			if err != nil {
				return &smtp.SMTPError{Code: 535, EnhancedCode: smtp.EnhancedCode{5, 7, 8}, Message: "Invalid credentials"}
			}

			s.domain = domain
			s.key = key

			return nil
		}

		mailbox, err := authenticateSMTPMailbox(remoteIP(s.conn), username, password)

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
	if s.domain == nil {
		return errAuthRequired
	}

	address, err := NormalizeAddress(from)

	if err != nil || !s.canSendFrom(address) {
		return &smtp.SMTPError{Code: 553, EnhancedCode: smtp.EnhancedCode{5, 7, 1}, Message: "You can only send from " + s.senders()}
	}

	s.from = address

	return nil
}

func (s *submissionSession) Rcpt(to string, opts *smtp.RcptOptions) error {
	if s.domain == nil {
		return errAuthRequired
	}

	address, err := NormalizeAddress(to)

	if err != nil {
		return errBadAddress
	}

	route, err := routeRecipient(address)

	if err != nil {
		return errTemporary
	}

	if route.domain != nil && route.empty() {
		return errNoMailbox
	}

	s.recipients = append(s.recipients, address)

	return nil
}

func (s *submissionSession) Data(r io.Reader) error {
	if s.domain == nil {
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

	if !s.canSendFrom(fromAddress(header)) {
		return &smtp.SMTPError{Code: 553, EnhancedCode: smtp.EnhancedCode{5, 7, 1}, Message: "The From address must be " + s.senders()}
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
		ip:         remoteIP(s.conn),
	})

	if err != nil {
		slog.Error("Could not send a submitted email", slog.String("from", s.from), slog.String("error", err.Error()))

		return errTemporary
	}

	if s.key != nil {
		markAPIKeyUsed(s.key)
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
