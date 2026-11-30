package dnscheck

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strings"
	"time"

	"main/src/database"

	"blitiri.com.ar/go/spf"
	"github.com/emersion/go-msgauth/dmarc"
)

const (
	StatusPass    = "pass"
	StatusFail    = "fail"
	StatusMissing = "missing"

	RecordA     = "a"
	RecordAAAA  = "aaaa"
	RecordMX    = "mx"
	RecordSPF   = "spf"
	RecordDKIM  = "dkim"
	RecordDMARC = "dmarc"

	// RecordAutoconfig and RecordAutodiscover lead the names email apps look up a domain's settings at to its mail host
	RecordAutoconfig   = "autoconfig"
	RecordAutodiscover = "autodiscover"

	// publicResolvers are asked first, so records that were just added are seen without waiting for a local cache
	publicResolvers = "1.1.1.1:53,8.8.8.8:53"
)

// AutoconfigRecords are the IDs of the records that let email apps find a domain's settings by themselves, from just
// the email address. Each is also the name under the domain that the apps look the settings up at: autoconfig.<domain>
// for Thunderbird and many other apps, and autodiscover.<domain> for Outlook.
var AutoconfigRecords = []string{RecordAutoconfig, RecordAutodiscover}

// Record is a DNS record a domain needs for the server to receive and send its email
type Record struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	Priority int    `json:"priority,omitempty"`
	Required bool   `json:"required"`
	Purpose  string `json:"purpose"`
}

// Server is what records are worked out from: the server's public addresses and the selector DKIM keys are published
// under
type Server struct {
	Hostname     string
	IPv4         string
	IPv6         string
	DKIMSelector string
}

// MailHost is the name of a domain's mail server, which its MX record points to and email clients connect to
func MailHost(domain string) string {
	return "mail." + domain
}

// AutoconfigHost is the name email apps look up a domain's settings at, for one of AutoconfigRecords
func AutoconfigHost(domain, record string) string {
	return record + "." + domain
}

// sender is an address a domain's email is sent from, with the hostname mail servers are greeted as from it
type sender struct {
	description string
	address     string
	hostname    string
}

// senders are the addresses a domain's email is sent from: the server's own, and those of its zones
func senders(server Server, zones []*database.ZoneDocument) []sender {
	result := []sender{{description: "this server", address: server.IPv4, hostname: server.Hostname}}

	if len(server.IPv6) > 0 {
		result = append(result, sender{description: "this server", address: server.IPv6, hostname: server.Hostname})
	}

	for _, zone := range zones {
		for _, address := range []string{zone.IPv4, zone.IPv6} {
			if len(address) > 0 {
				result = append(result, sender{description: "the " + zone.Name + " zone", address: address, hostname: zone.Hostname})
			}
		}
	}

	return result
}

// spfValue is the SPF record a domain needs: its MX host, which covers this server's IPv4 address through the required
// A record, and each other address its email is sent from. The server's IPv6 address is listed, as its AAAA record,
// which would let the MX host cover it too, is optional.
func spfValue(server Server, zones []*database.ZoneDocument) string {
	mechanisms := []string{"v=spf1", "mx"}
	added := map[string]bool{server.IPv4: true}

	for _, sender := range senders(server, zones) {
		if added[sender.address] {
			continue
		}

		added[sender.address] = true

		if strings.Contains(sender.address, ":") {
			mechanisms = append(mechanisms, "ip6:"+sender.address)
		} else {
			mechanisms = append(mechanisms, "ip4:"+sender.address)
		}
	}

	return strings.Join(append(mechanisms, "-all"), " ")
}

// Expected returns the records a domain needs, in the order to add them, with those of its zones last
func Expected(server Server, domain *database.DomainDocument, zones []*database.ZoneDocument) []Record {
	host := MailHost(domain.Name)

	records := []Record{
		{
			ID:       RecordA,
			Type:     "A",
			Name:     host,
			Value:    server.IPv4,
			Required: true,
			Purpose:  "Points the mail server name at this server, so other servers and your email apps can reach it.",
		},
	}

	if len(server.IPv6) > 0 {
		records = append(records, Record{
			ID:      RecordAAAA,
			Type:    "AAAA",
			Name:    host,
			Value:   server.IPv6,
			Purpose: "Lets other servers reach this server over IPv6.",
		})
	}

	records = append(records,
		Record{
			ID:       RecordMX,
			Type:     "MX",
			Name:     domain.Name,
			Value:    host,
			Priority: 10,
			Required: true,
			Purpose:  "Tells other mail servers to deliver email for " + domain.Name + " to this server.",
		},
		Record{
			ID:       RecordSPF,
			Type:     "TXT",
			Name:     domain.Name,
			Value:    spfValue(server, zones),
			Required: true,
			Purpose:  "SPF lists the servers allowed to send email from " + domain.Name + ", so receivers can spot forged email.",
		},
		Record{
			ID:       RecordDKIM,
			Type:     "TXT",
			Name:     domain.DKIMSelector + "._domainkey." + domain.Name,
			Value:    "v=DKIM1; k=rsa; p=" + domain.DKIMPublicKey,
			Required: true,
			Purpose:  "DKIM publishes the key this server signs outgoing email with, proving it really came from " + domain.Name + ".",
		},
		Record{
			ID:      RecordDMARC,
			Type:    "TXT",
			Name:    "_dmarc." + domain.Name,
			Value:   "v=DMARC1; p=quarantine; adkim=r; aspf=r",
			Purpose: "DMARC tells receivers to treat email from " + domain.Name + " that fails SPF and DKIM as spam.",
		},
		Record{
			ID:      RecordAutoconfig,
			Type:    "CNAME",
			Name:    AutoconfigHost(domain.Name, RecordAutoconfig),
			Value:   host,
			Purpose: "Lets Thunderbird and many other email apps fill in the server settings by themselves, from just the email address.",
		},
		Record{
			ID:      RecordAutodiscover,
			Type:    "CNAME",
			Name:    AutoconfigHost(domain.Name, RecordAutodiscover),
			Value:   host,
			Purpose: "Lets Outlook fill in the server settings by itself, from just the email address.",
		},
	)

	for _, zone := range zones {
		purpose := "Points the hostname of the " + zone.Name + " zone at its address. Its reverse DNS (PTR) should point back to " + zone.Hostname + "."

		records = append(records, Record{ID: "zone-" + zone.ID + "-a", Type: "A", Name: zone.Hostname, Value: zone.IPv4, Required: true, Purpose: purpose})

		if len(zone.IPv6) > 0 {
			records = append(records, Record{ID: "zone-" + zone.ID + "-aaaa", Type: "AAAA", Name: zone.Hostname, Value: zone.IPv6, Required: true, Purpose: purpose})
		}
	}

	return records
}

// Passed reports whether every required record was found
func Passed(records []Record, results []database.DNSRecordResult) bool {
	for _, record := range records {
		if record.Required && !Found(results, record.ID) {
			return false
		}
	}

	return true
}

// Found reports whether the record with ID id was found
func Found(results []database.DNSRecordResult, id string) bool {
	return slices.ContainsFunc(results, func(result database.DNSRecordResult) bool {
		return result.ID == id && result.Status == StatusPass
	})
}

// NewResolver returns a resolver that asks public DNS resolvers first, and the system's resolver when those cannot be
// reached
func NewResolver() *net.Resolver {
	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			dialer := &net.Dialer{Timeout: 2 * time.Second}

			for _, server := range strings.Split(publicResolvers, ",") {
				if connection, err := dialer.DialContext(ctx, network, server); err == nil {
					return connection, nil
				}
			}

			return dialer.DialContext(ctx, network, address)
		},
	}
}

// Check looks up each expected record and reports whether it was found
func Check(
	ctx context.Context,
	resolver *net.Resolver,
	server Server,
	domain *database.DomainDocument,
	zones []*database.ZoneDocument,
	records []Record,
) []database.DNSRecordResult {
	results := make([]database.DNSRecordResult, 0, len(records))

	for _, record := range records {
		var result database.DNSRecordResult

		switch {
		case record.Type == "A":
			result = checkAddress(ctx, resolver, "ip4", record)
		case record.Type == "AAAA":
			result = checkAddress(ctx, resolver, "ip6", record)
		case record.Type == "CNAME":
			result = checkAlias(ctx, resolver, server, record)
		case record.ID == RecordMX:
			result = checkMX(ctx, resolver, server, record)
		case record.ID == RecordSPF:
			result = checkSPF(ctx, resolver, senders(server, zones), domain.Name)
		case record.ID == RecordDKIM:
			result = checkDKIM(ctx, resolver, record, domain.DKIMPublicKey)
		case record.ID == RecordDMARC:
			result = checkDMARC(ctx, resolver, record)
		}

		result.ID = record.ID

		if result.Found == nil {
			result.Found = []string{}
		}

		results = append(results, result)
	}

	return results
}

func checkAddress(ctx context.Context, resolver *net.Resolver, network string, record Record) database.DNSRecordResult {
	addresses, err := resolver.LookupIP(ctx, network, record.Name)

	if err != nil || len(addresses) < 1 {
		return database.DNSRecordResult{Status: StatusMissing, Message: lookupMessage(err, record.Name+" has no "+record.Type+" record yet.")}
	}

	found := make([]string, len(addresses))

	for i, address := range addresses {
		found[i] = address.String()
	}

	if !slices.Contains(found, record.Value) {
		return database.DNSRecordResult{Status: StatusFail, Found: found, Message: record.Name + " points to another address."}
	}

	return database.DNSRecordResult{Status: StatusPass, Found: found}
}

// checkAlias passes when the name leads to this server, whether as the expected CNAME record or as an A record of the
// server's address
func checkAlias(ctx context.Context, resolver *net.Resolver, server Server, record Record) database.DNSRecordResult {
	addresses, err := resolver.LookupIP(ctx, "ip4", record.Name)

	if err != nil || len(addresses) < 1 {
		return database.DNSRecordResult{Status: StatusMissing, Message: lookupMessage(err, record.Name+" has no CNAME record yet.")}
	}

	found := make([]string, len(addresses))

	for i, address := range addresses {
		found[i] = address.String()
	}

	if !slices.Contains(found, server.IPv4) {
		return database.DNSRecordResult{Status: StatusFail, Found: found, Message: record.Name + " points to another address. Make it a CNAME record of " + record.Value + "."}
	}

	return database.DNSRecordResult{Status: StatusPass, Found: found}
}

// checkMX passes when the domain's most preferred mail server is this server, by name or by address
func checkMX(ctx context.Context, resolver *net.Resolver, server Server, record Record) database.DNSRecordResult {
	records, err := resolver.LookupMX(ctx, record.Name)

	if err != nil || len(records) < 1 {
		return database.DNSRecordResult{Status: StatusMissing, Message: lookupMessage(err, record.Name+" has no MX record yet.")}
	}

	found := make([]string, len(records))
	best := records[0]

	for i, mx := range records {
		found[i] = fmt.Sprintf("%d %s", mx.Pref, strings.TrimSuffix(mx.Host, "."))

		if mx.Pref < best.Pref {
			best = mx
		}
	}

	host := strings.ToLower(strings.TrimSuffix(best.Host, "."))

	if host == record.Value || host == strings.ToLower(server.Hostname) {
		return database.DNSRecordResult{Status: StatusPass, Found: found}
	}

	if addresses, err := resolver.LookupIP(ctx, "ip4", host); err == nil {
		for _, address := range addresses {
			if address.String() == server.IPv4 {
				return database.DNSRecordResult{Status: StatusPass, Found: found}
			}
		}
	}

	return database.DNSRecordResult{Status: StatusFail, Found: found, Message: "The preferred mail server is " + host + ", not this server. Remove other MX records or give this one the lowest priority number."}
}

// checkSPF passes when the domain's SPF record allows every address its email is sent from, whatever else it allows
func checkSPF(ctx context.Context, resolver *net.Resolver, senders []sender, domain string) database.DNSRecordResult {
	txt, err := resolver.LookupTXT(ctx, domain)

	var found []string

	for _, value := range txt {
		if strings.HasPrefix(strings.ToLower(value), "v=spf1") {
			found = append(found, value)
		}
	}

	if len(found) < 1 {
		return database.DNSRecordResult{Status: StatusMissing, Message: lookupMessage(err, domain+" has no SPF record yet.")}
	}

	if len(found) > 1 {
		return database.DNSRecordResult{Status: StatusFail, Found: found, Message: "A domain must have only one SPF record. Merge them into one."}
	}

	lookups := spfResolver{Resolver: resolver, domain: domain, txt: txt}

	for _, sender := range senders {
		result, _ := spf.CheckHostWithSender(net.ParseIP(sender.address), sender.hostname, "postmaster@"+domain, spf.WithContext(ctx), spf.WithResolver(lookups))

		if result != spf.Pass {
			return database.DNSRecordResult{Status: StatusFail, Found: found, Message: fmt.Sprintf("The SPF record does not allow %s (%s) to send email (result: %s).", sender.description, sender.address, result)}
		}
	}

	return database.DNSRecordResult{Status: StatusPass, Found: found}
}

// checkDKIM passes when the published key is the domain's key
func checkDKIM(ctx context.Context, resolver *net.Resolver, record Record, publicKey string) database.DNSRecordResult {
	txt, err := resolver.LookupTXT(ctx, record.Name)

	if err != nil || len(txt) < 1 {
		return database.DNSRecordResult{Status: StatusMissing, Message: lookupMessage(err, record.Name+" has no TXT record yet.")}
	}

	for _, value := range txt {
		for _, tag := range strings.Split(value, ";") {
			key, tagValue, ok := strings.Cut(strings.TrimSpace(tag), "=")

			if ok && strings.TrimSpace(key) == "p" && strings.Join(strings.Fields(tagValue), "") == publicKey {
				return database.DNSRecordResult{Status: StatusPass, Found: txt}
			}
		}
	}

	return database.DNSRecordResult{Status: StatusFail, Found: txt, Message: "The published key does not match. Copy the value again, in full."}
}

// checkDMARC passes when the domain publishes any valid DMARC policy
func checkDMARC(ctx context.Context, resolver *net.Resolver, record Record) database.DNSRecordResult {
	txt, err := resolver.LookupTXT(ctx, record.Name)

	var found []string

	for _, value := range txt {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(value)), "v=dmarc1") {
			found = append(found, value)
		}
	}

	if len(found) < 1 {
		return database.DNSRecordResult{Status: StatusMissing, Message: lookupMessage(err, record.Name+" has no DMARC record yet.")}
	}

	if _, err = dmarc.Parse(found[0]); err != nil {
		return database.DNSRecordResult{Status: StatusFail, Found: found, Message: "The DMARC record is not valid: " + err.Error()}
	}

	return database.DNSRecordResult{Status: StatusPass, Found: found}
}

// lookupMessage explains a failed lookup: fallback when the name simply has no such record, or the lookup's problem
func lookupMessage(err error, fallback string) string {
	if dnsError, ok := err.(*net.DNSError); ok && !dnsError.IsNotFound {
		if dnsError.IsTimeout {
			return "The DNS lookup timed out. Try again in a moment."
		}

		return "The DNS lookup failed: " + dnsError.Err
	}

	return fallback + " DNS changes can take a few minutes to show up."
}
