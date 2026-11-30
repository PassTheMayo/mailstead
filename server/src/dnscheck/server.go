package dnscheck

import (
	"context"
	"net"
	"slices"
	"strings"
	"time"
)

// outboundProbe is a mail server that accepts connections on port 25 from anywhere, to test that this server can send
// email at all. Many hosting providers block outgoing connections to port 25.
const outboundProbe = "gmail-smtp-in.l.google.com:25"

// ServerCheck is one check of whether the server itself is set up to send email others trust
type ServerCheck struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Status  string `json:"status"`
	Found   string `json:"found"`
	Message string `json:"message"`
}

// CheckServer checks the hostname's address record, the reverse DNS of the server's address, and that outgoing
// connections to other mail servers are not blocked
func CheckServer(ctx context.Context, resolver *net.Resolver, server Server) []ServerCheck {
	hostname := strings.ToLower(server.Hostname)

	checks := []ServerCheck{
		{ID: "hostname", Label: "Hostname points to this server"},
		{ID: "ptr", Label: "Reverse DNS matches the hostname"},
		{ID: "outbound", Label: "Outgoing email is not blocked"},
	}

	if addresses, err := resolver.LookupIP(ctx, "ip4", hostname); err != nil || len(addresses) < 1 {
		checks[0].Status = StatusMissing
		checks[0].Message = "Add an A record for " + hostname + " pointing to " + server.IPv4 + "."
	} else {
		found := make([]string, len(addresses))

		for i, address := range addresses {
			found[i] = address.String()
		}

		checks[0].Found = strings.Join(found, ", ")

		if slices.Contains(found, server.IPv4) {
			checks[0].Status = StatusPass
		} else {
			checks[0].Status = StatusFail
			checks[0].Message = "Change the A record for " + hostname + " to " + server.IPv4 + "."
		}
	}

	if names, err := resolver.LookupAddr(ctx, server.IPv4); err != nil || len(names) < 1 {
		checks[1].Status = StatusMissing
		checks[1].Message = "Ask your hosting provider to set the reverse DNS (PTR) of " + server.IPv4 + " to " + hostname + ". Without it, many providers reject your email."
	} else {
		for i, name := range names {
			names[i] = strings.ToLower(strings.TrimSuffix(name, "."))
		}

		checks[1].Found = strings.Join(names, ", ")

		if slices.Contains(names, hostname) {
			checks[1].Status = StatusPass
		} else {
			checks[1].Status = StatusFail
			checks[1].Message = "Ask your hosting provider to change the reverse DNS (PTR) of " + server.IPv4 + " to " + hostname + "."
		}
	}

	dialer := &net.Dialer{Timeout: 5 * time.Second}

	if connection, err := dialer.DialContext(ctx, "tcp4", outboundProbe); err != nil {
		checks[2].Status = StatusFail
		checks[2].Message = "This server cannot connect to other mail servers on port 25. Many hosting providers block it; ask yours to unblock it."
	} else {
		connection.Close()
		checks[2].Status = StatusPass
	}

	return checks
}
