package delivery

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

const (
	// maxAddresses is how many mail server addresses one attempt tries, across all of a domain's MX records
	maxAddresses = 5

	connectTimeout = 30 * time.Second
	smtpPort       = "25"
)

// Resolver looks up the DNS records delivery needs. *net.Resolver is one.
type Resolver interface {
	LookupMX(ctx context.Context, name string) ([]*net.MX, error)
	LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error)
}

// Source is where a client sends email from: the hostname it greets mail servers as, and the local addresses it
// connects from (nil lets the system choose). Mail servers check that the reverse DNS of the address an email comes
// from matches the hostname, so servers' IPv6 addresses are only tried with AllowIPv6, when the source has a public IPv6
// address set up for it.
type Source struct {
	Hostname  string
	IPv4      net.IP
	IPv6      net.IP
	AllowIPv6 bool
}

// Client delivers emails straight to recipients' mail servers, from its source
type Client struct {
	source   Source
	resolver Resolver
}

func NewClient(source Source, resolver Resolver) *Client {
	return &Client{source: source, resolver: resolver}
}

// Deliver sends a message to one recipient through its domain's mail servers, trying them in order of preference
// until one gives a final answer. Servers that cannot be reached, or turn the connection away before the transaction
// starts, are skipped; once a server answers the transaction, its reply is final for this attempt.
func (c *Client) Deliver(ctx context.Context, from, to string, message []byte) error {
	domain := strings.ToLower(to[strings.LastIndex(to, "@")+1:])
	hosts, err := c.route(ctx, domain)

	if err != nil {
		return err
	}

	var lastErr error

	tried, rejected := 0, 0

	for _, host := range hosts {
		addresses, err := c.addresses(ctx, host)

		if err != nil {
			lastErr = err

			continue
		}

		for _, address := range addresses {
			if tried >= maxAddresses {
				break
			}

			tried++

			final, err := c.deliverTo(ctx, host, address, from, to, message, true)

			if final || err == nil {
				return err
			}

			if IsPermanent(err) {
				rejected++
			}

			lastErr = err
		}
	}

	if tried < 1 {
		if lastErr != nil {
			return lastErr
		}

		return Temporaryf("%s has no mail servers that can be reached", domain)
	}

	// A permanent rejection only stands when every server tried gave one; otherwise another server may accept it later
	if rejected < tried {
		return Temporaryf("%s", lastErr.Error())
	}

	return lastErr
}

// route returns a domain's mail servers: its MX records, or the domain itself when it has none (RFC 5321 section
// 5.1). A domain that does not exist, or publishes a null MX record (RFC 7505), cannot receive email.
func (c *Client) route(ctx context.Context, domain string) ([]string, error) {
	records, err := c.resolver.LookupMX(ctx, domain)

	if err != nil && !isNotFound(err) {
		return nil, Temporaryf("could not look up the mail servers of %s: %s", domain, dnsErrorText(err))
	}

	hosts := make([]string, 0, len(records))

	for _, record := range records {
		if host := strings.TrimSuffix(strings.ToLower(record.Host), "."); len(host) > 0 {
			hosts = append(hosts, host)
		}
	}

	if len(records) > 0 && len(hosts) < 1 {
		return nil, Permanentf("%s does not accept email (null MX record)", domain)
	}

	if len(hosts) < 1 {
		if _, err = c.resolver.LookupIPAddr(ctx, domain); err != nil {
			if isNotFound(err) {
				return nil, Permanentf("%s does not exist or has no mail servers", domain)
			}

			return nil, Temporaryf("could not look up %s: %s", domain, dnsErrorText(err))
		}

		hosts = []string{domain}
	}

	return hosts, nil
}

// addresses are a mail server's IP addresses, IPv4 first, and IPv6 only when the server sends over IPv6
func (c *Client) addresses(ctx context.Context, host string) ([]string, error) {
	records, err := c.resolver.LookupIPAddr(ctx, host)

	if err != nil {
		if isNotFound(err) {
			return nil, Permanentf("the mail server %s does not exist", host)
		}

		return nil, Temporaryf("could not look up the mail server %s: %s", host, dnsErrorText(err))
	}

	var ipv4, ipv6 []string

	for _, record := range records {
		if record.IP.To4() != nil {
			ipv4 = append(ipv4, record.IP.String())
		} else if c.source.AllowIPv6 {
			ipv6 = append(ipv6, record.IP.String())
		}
	}

	return append(ipv4, ipv6...), nil
}

// deliverTo runs one SMTP session with a mail server. final is whether the server answered the transaction, so its
// reply settles this attempt; otherwise the next server can be tried. When starting TLS fails, it connects again
// without TLS, since most mail servers accept plain connections and a broken TLS setup should not stop delivery.
func (c *Client) deliverTo(ctx context.Context, host, address, from, to string, message []byte, useTLS bool) (bool, error) {
	dialer := &net.Dialer{Timeout: connectTimeout, LocalAddr: c.localAddr(address)}
	connection, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(address, smtpPort))

	if err != nil {
		return false, Temporaryf("could not connect to %s (%s): %s", host, address, connectErrorText(err))
	}

	stop := context.AfterFunc(ctx, func() { connection.SetDeadline(time.Now()) })

	defer stop()

	if deadline, ok := ctx.Deadline(); ok {
		connection.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(connection, host)

	if err != nil {
		connection.Close()

		return false, replyError(host, "greeting", err)
	}

	defer client.Close()

	if err = client.Hello(c.source.Hostname); err != nil {
		return false, replyError(host, "EHLO", err)
	}

	if ok, _ := client.Extension("STARTTLS"); ok && useTLS {
		// Mail servers rarely have certificates that verify for their MX name, so like other mail servers this
		// encrypts without verifying, which still protects against anyone only listening in (opportunistic TLS)
		if err = client.StartTLS(&tls.Config{ServerName: host, InsecureSkipVerify: true}); err != nil {
			client.Close()

			return c.deliverTo(ctx, host, address, from, to, message, false)
		}
	}

	if err = client.Mail(from); err != nil {
		return true, replyError(host, "sender", err)
	}

	if err = client.Rcpt(to); err != nil {
		return true, replyError(host, "recipient", err)
	}

	writer, err := client.Data()

	if err != nil {
		return true, replyError(host, "message", err)
	}

	if _, err = writer.Write(message); err != nil {
		return true, replyError(host, "message", err)
	}

	if err = writer.Close(); err != nil {
		return true, replyError(host, "message", err)
	}

	// The message was accepted once the server answered its end, so a failed QUIT does not matter
	client.Quit()

	return true, nil
}

// localAddr is the local address to connect to a mail server's address from, of the same family, or nil to let the
// system choose
func (c *Client) localAddr(address string) net.Addr {
	local := c.source.IPv4

	if ip := net.ParseIP(address); ip != nil && ip.To4() == nil {
		local = c.source.IPv6
	}

	if local == nil {
		return nil
	}

	return &net.TCPAddr{IP: local}
}

// replyError describes a failed SMTP step. A 5xx reply is permanent; a 4xx reply, a dropped connection or a timeout is
// temporary.
func replyError(host, step string, err error) error {
	var reply *textproto.Error

	if errors.As(err, &reply) {
		message := strings.Join(strings.Fields(reply.Msg), " ")
		text := fmt.Sprintf("%s refused the %s: %d %s", host, step, reply.Code, message)

		return &Error{Message: text, Permanent: reply.Code >= 500}
	}

	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || errors.Is(err, net.ErrClosed) {
		return Temporaryf("%s did not answer the %s in time", host, step)
	}

	var netError net.Error

	if errors.As(err, &netError) && netError.Timeout() {
		return Temporaryf("%s did not answer the %s in time", host, step)
	}

	return Temporaryf("the connection to %s failed during the %s: %s", host, step, err)
}

func connectErrorText(err error) string {
	var netError net.Error

	if errors.As(err, &netError) && netError.Timeout() {
		return "timed out"
	}

	var opError *net.OpError

	if errors.As(err, &opError) && opError.Err != nil {
		return opError.Err.Error()
	}

	return err.Error()
}

func isNotFound(err error) bool {
	var dnsError *net.DNSError

	return errors.As(err, &dnsError) && dnsError.IsNotFound
}

// dnsErrorText is a DNS error without the resolver's address
func dnsErrorText(err error) string {
	var dnsError *net.DNSError

	if errors.As(err, &dnsError) {
		if dnsError.IsTimeout {
			return "the DNS lookup timed out"
		}

		return dnsError.Err
	}

	return err.Error()
}
