package inbound

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"blitiri.com.ar/go/spf"
	"github.com/emersion/go-msgauth/dkim"
	"github.com/emersion/go-msgauth/dmarc"
	"golang.org/x/net/publicsuffix"
)

// maxDKIMSignatures is how many of a message's DKIM signatures are checked, each needing a DNS lookup
const maxDKIMSignatures = 5

// The results of a DKIM or DMARC check. SPF results are the spf package's: none, neutral, pass, fail, softfail,
// temperror and permerror.
const (
	ResultPass      = "pass"
	ResultFail      = "fail"
	ResultNone      = "none"
	ResultTempError = "temperror"
)

// Auth is how a received email authenticated. SPF is checked for the envelope sender's domain (SPFDomain), DKIM gives
// the domains of the valid signatures, and DMARC is the From domain's verdict under its policy (DMARCPolicy: none,
// quarantine or reject, empty without one).
type Auth struct {
	SPF         string
	SPFDomain   string
	DKIM        string
	DKIMDomains []string
	DMARC       string
	DMARCPolicy string
	FromDomain  string
}

// Resolver is what SPF checks resolve with, and looks up the TXT records of DKIM keys and DMARC policies.
// *net.Resolver is one.
type Resolver interface {
	spf.DNSResolver
}

// Authenticate checks a received email's SPF (the connecting IP address against the envelope sender's domain, or the
// HELO name for a bounce, which has no envelope sender), its DKIM signatures, and DMARC for its From domain: it passes
// when SPF or DKIM passes for a domain aligned with the From domain (sharing its registered domain, or exactly the same
// in strict mode). A From domain without a policy of its own falls back to its registered domain's, as DMARC says.
func Authenticate(ctx context.Context, resolver Resolver, ip net.IP, helo, mailFrom, fromDomain string, raw []byte) Auth {
	auth := Auth{SPFDomain: strings.ToLower(helo), DKIM: ResultNone, DMARC: ResultNone, FromDomain: strings.ToLower(fromDomain)}

	if at := strings.LastIndex(mailFrom, "@"); at >= 0 {
		auth.SPFDomain = strings.ToLower(mailFrom[at+1:])
	}

	result, _ := spf.CheckHostWithSender(ip, helo, mailFrom, spf.WithContext(ctx), spf.WithResolver(resolver))
	auth.SPF = string(result)

	lookupTXT := func(name string) ([]string, error) { return resolver.LookupTXT(ctx, name) }
	verifications, _ := dkim.VerifyWithOptions(bytes.NewReader(raw), &dkim.VerifyOptions{LookupTXT: lookupTXT, MaxVerifications: maxDKIMSignatures})

	for _, verification := range verifications {
		if verification.Err == nil {
			auth.DKIMDomains = append(auth.DKIMDomains, strings.ToLower(verification.Domain))
		}
	}

	if len(auth.DKIMDomains) > 0 {
		auth.DKIM = ResultPass
	} else if len(verifications) > 0 {
		auth.DKIM = ResultFail
	}

	if len(auth.FromDomain) < 1 {
		return auth
	}

	record, policy, err := lookupDMARC(auth.FromDomain, lookupTXT)

	if err != nil {
		if dmarc.IsTempFail(err) {
			auth.DMARC = ResultTempError
		}

		return auth
	}

	auth.DMARCPolicy = string(policy)
	auth.DMARC = ResultFail

	if auth.SPF == string(spf.Pass) && aligned(auth.SPFDomain, auth.FromDomain, record.SPFAlignment) {
		auth.DMARC = ResultPass
	}

	for _, domain := range auth.DKIMDomains {
		if aligned(domain, auth.FromDomain, record.DKIMAlignment) {
			auth.DMARC = ResultPass
		}
	}

	return auth
}

// Verdict is what to do with a received email after authenticating it: reject it when it fails DMARC under a reject
// policy, put it in Junk when it fails DMARC under a quarantine policy or fails SPF outright without passing DMARC, and
// otherwise deliver it to the inbox
func (a Auth) Verdict() (reject, junk bool) {
	if a.DMARC == ResultFail {
		switch a.DMARCPolicy {
		case string(dmarc.PolicyReject):
			return true, false
		case string(dmarc.PolicyQuarantine):
			return false, true
		}
	}

	return false, a.SPF == string(spf.Fail) && a.DMARC != ResultPass
}

// ResultsHeader is the Authentication-Results header (RFC 8601) recording the checks, added by the receiving host
func (a Auth) ResultsHeader(hostname, mailFrom string) string {
	parts := []string{hostname}

	if len(mailFrom) > 0 {
		parts = append(parts, fmt.Sprintf("spf=%s smtp.mailfrom=%s", a.SPF, mailFrom))
	} else {
		parts = append(parts, fmt.Sprintf("spf=%s smtp.helo=%s", a.SPF, a.SPFDomain))
	}

	if len(a.DKIMDomains) > 0 {
		for _, domain := range a.DKIMDomains {
			parts = append(parts, fmt.Sprintf("dkim=pass header.d=%s", domain))
		}
	} else {
		parts = append(parts, "dkim="+a.DKIM)
	}

	if len(a.FromDomain) > 0 {
		parts = append(parts, fmt.Sprintf("dmarc=%s header.from=%s", a.DMARC, a.FromDomain))
	}

	return "Authentication-Results: " + strings.Join(parts, ";\r\n\t") + "\r\n"
}

// lookupDMARC returns the DMARC record that covers a domain and the policy it sets for it: the domain's own record,
// or else its registered domain's, whose subdomain policy (sp) applies when it has one
func lookupDMARC(domain string, lookupTXT func(string) ([]string, error)) (*dmarc.Record, dmarc.Policy, error) {
	options := &dmarc.LookupOptions{LookupTXT: lookupTXT}
	record, err := dmarc.LookupWithOptions(domain, options)

	if err == nil {
		return record, record.Policy, nil
	}

	organization := registeredDomain(domain)

	if !errors.Is(err, dmarc.ErrNoPolicy) || organization == domain {
		return nil, "", err
	}

	if record, err = dmarc.LookupWithOptions(organization, options); err != nil {
		return nil, "", err
	}

	if len(record.SubdomainPolicy) > 0 {
		return record, record.SubdomainPolicy, nil
	}

	return record, record.Policy, nil
}

// aligned tells whether an authenticated domain lines up with the From domain for DMARC: exactly in strict mode, and in
// relaxed mode (the default) when both have the same registered domain
func aligned(domain, fromDomain string, mode dmarc.AlignmentMode) bool {
	if mode == dmarc.AlignmentStrict {
		return domain == fromDomain
	}

	return registeredDomain(domain) == registeredDomain(fromDomain)
}

// registeredDomain is a domain's registered domain from the public suffix list, such as example.co.uk for
// mail.example.co.uk, or the domain itself when it has none
func registeredDomain(domain string) string {
	if registered, err := publicsuffix.EffectiveTLDPlusOne(domain); err == nil {
		return registered
	}

	return domain
}
