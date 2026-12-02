package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"main/src/database"
	"main/src/message"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/net/idna"
)

// incomingEmail is what a mailbox's filters look at in an email arriving in it: its envelope sender, the address of its
// From header, the address of the server or app it comes from, its subject, and its raw data, whose text is only read
// once a filter looks for text in it
type incomingEmail struct {
	sender  string
	from    string
	ip      net.IP
	subject string
	raw     []byte

	text     string
	textRead bool
}

// filterResult is what a mailbox's filters do with an email. matched names the filters it matched, in order, and
// rejected tells whether the last of them rejected it. Otherwise folderID is the folder to store it in (nil to leave it
// where it goes) and markRead whether to mark it read.
type filterResult struct {
	matched  []string
	rejected bool
	folderID *string
	markRead bool
}

// newIncomingEmail is what filters look at in an email: sender is its envelope sender and ip the address of the server
// or app it comes from, if any
func newIncomingEmail(sender string, ip net.IP, raw []byte) *incomingEmail {
	header, _ := headerOf(raw)
	subject, _ := header.Subject()

	return &incomingEmail{sender: sender, from: fromAddress(header), ip: ip, subject: subject, raw: raw}
}

// findFilters returns a mailbox's filters in the order they run
func findFilters(mailboxID string) ([]*database.FilterDocument, error) {
	return db.FindManyFilters(bson.M{"mailboxID": mailboxID}, options.Find().SetSort(bson.D{{Key: "position", Value: 1}}))
}

// filterEmail runs a mailbox's filters on an email arriving in it
func filterEmail(mailbox *database.MailboxDocument, email *incomingEmail) (filterResult, error) {
	filters, err := findFilters(mailbox.ID)

	if err != nil {
		return filterResult{}, err
	}

	return runFilters(filters, email), nil
}

// runFilters runs filters on an email in order. Each one the email matches acts on it, a later filter's folder taking
// the place of an earlier one's, until a filter rejects the email or stops the rest.
func runFilters(filters []*database.FilterDocument, email *incomingEmail) filterResult {
	var result filterResult

	for _, filter := range filters {
		if !email.matches(&filter.Conditions) {
			continue
		}

		result.matched = append(result.matched, filter.Name)

		if filter.Actions.Reject {
			result.rejected = true

			return result
		}

		if filter.Actions.FolderID != nil {
			result.folderID = filter.Actions.FolderID
		}

		result.markRead = result.markRead || filter.Actions.MarkRead

		if filter.Actions.Stop {
			return result
		}
	}

	return result
}

// matches tells whether the email meets a filter's conditions: one entry of every list that has any, and none of the
// entries of every Not list that has any. Conditions without any entries match no email, rather than every one, and
// ones on the source IP address, either way, match no email that comes from none, as the notices this server sends do.
func (e *incomingEmail) matches(conditions *database.FilterConditions) bool {
	if !hasConditions(conditions) || (e.ip == nil && len(conditions.IPs)+len(conditions.NotIPs) > 0) {
		return false
	}

	return meets(conditions.Domains, conditions.NotDomains, e.isFrom) &&
		meets(conditions.IPs, conditions.NotIPs, e.isFromIP) &&
		meets(conditions.Subject, conditions.NotSubject, e.subjectContains) &&
		meets(conditions.Content, conditions.NotContent, e.bodyContains)
}

// hasConditions tells whether a filter's conditions have any entries
func hasConditions(conditions *database.FilterConditions) bool {
	return len(conditions.Domains)+len(conditions.NotDomains)+len(conditions.IPs)+len(conditions.NotIPs)+
		len(conditions.Subject)+len(conditions.NotSubject)+len(conditions.Content)+len(conditions.NotContent) > 0
}

// meets tells whether an email meets one kind of condition, which match tests: matching one of entries, when there are
// any, and none of notEntries
func meets(entries, notEntries []string, match func([]string) bool) bool {
	return (len(entries) < 1 || match(entries)) && (len(notEntries) < 1 || !match(notEntries))
}

// isFrom tells whether the email is from one of domains or a subdomain of one, going by the address of its From header
// and its envelope sender
func (e *incomingEmail) isFrom(domains []string) bool {
	for _, address := range []string{e.from, e.sender} {
		if !strings.Contains(address, "@") {
			continue
		}

		domain := asciiDomain(DomainOf(address))

		for _, candidate := range domains {
			if domain == candidate || strings.HasSuffix(domain, "."+candidate) {
				return true
			}
		}
	}

	return false
}

// isFromIP tells whether the email comes from one of the addresses of ips, or from one of its ranges
func (e *incomingEmail) isFromIP(ips []string) bool {
	return listsIP(ips, e.ip)
}

// subjectContains tells whether the email's subject contains one of texts, in any case
func (e *incomingEmail) subjectContains(texts []string) bool {
	return containsAny(normalizeText(e.subject), texts)
}

// bodyContains tells whether the email's text, or the text of its HTML, contains one of texts, in any case
func (e *incomingEmail) bodyContains(texts []string) bool {
	return containsAny(e.bodyText(), texts)
}

// bodyText is the email's plain text and the text of its HTML, as normalizeText leaves them, read the first time a
// filter looks for text in them. An email that cannot be parsed is searched as it is.
func (e *incomingEmail) bodyText() string {
	if !e.textRead {
		e.textRead = true

		if parsed, err := message.Parse(e.raw); err == nil {
			e.text = normalizeText(parsed.Text + "\n" + message.HTMLToText(parsed.HTML))
		} else {
			e.text = normalizeText(string(e.raw))
		}
	}

	return e.text
}

// containsAny tells whether text, as normalizeText leaves it, contains one of phrases, in any case
func containsAny(text string, phrases []string) bool {
	for _, phrase := range phrases {
		if phrase = normalizeText(phrase); len(phrase) > 0 && strings.Contains(text, phrase) {
			return true
		}
	}

	return false
}

// normalizeText lowercases text and puts single spaces between its words, so the text a filter looks for is found
// however an email wraps or capitalizes it
func normalizeText(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

// asciiDomain is a domain in the ASCII form filters keep domains in, or as it is when it has none
func asciiDomain(domain string) string {
	if ascii, err := idna.Lookup.ToASCII(domain); err == nil {
		return ascii
	}

	return domain
}

// filterNote names the filters an email delivered to a mailbox matched, for the mail log, or is empty when it matched
// none
func filterNote(mailbox *database.MailboxDocument, result filterResult) string {
	if len(result.matched) < 1 {
		return ""
	}

	noun := "filter"

	if len(result.matched) > 1 {
		noun = "filters"
	}

	return fmt.Sprintf("matched the %s %s of %s", noun, quotedList(result.matched), mailbox.Address)
}

// rejectionNote names the filter that rejected an email for a mailbox, for the mail log
func rejectionNote(mailbox *database.MailboxDocument, result filterResult) string {
	return fmt.Sprintf("the filter %q of %s", result.matched[len(result.matched)-1], mailbox.Address)
}

// quotedList lists names in quotes, as in "News", "Alerts" and "Spam"
func quotedList(names []string) string {
	quoted := make([]string, len(names))

	for i, name := range names {
		quoted[i] = strconv.Quote(name)
	}

	if len(quoted) < 2 {
		return strings.Join(quoted, "")
	}

	return strings.Join(quoted[:len(quoted)-1], ", ") + " and " + quoted[len(quoted)-1]
}
