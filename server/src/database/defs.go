package database

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	CollectionAliases     = "aliases"
	CollectionAPIKeys     = "api_keys"
	CollectionDomains     = "domains"
	CollectionDomainStats = "domain_stats"
	CollectionEvents      = "events"
	CollectionFilters     = "filters"
	CollectionFolders     = "folders"
	CollectionMailboxes   = "mailboxes"
	CollectionMessages    = "messages"
	CollectionQueue       = "queue"
	CollectionSchema      = "schema"
	CollectionSessions    = "sessions"
	CollectionStats       = "stats"
	CollectionUsers       = "users"
	CollectionZones       = "zones"

	// BucketMessageData is the GridFS bucket holding the raw RFC 5322 data of stored and queued messages
	BucketMessageData = "message_data"

	SessionKindUser    = "user"
	SessionKindMailbox = "mailbox"

	CertificateStatusNone    = "none"
	CertificateStatusPending = "pending"
	CertificateStatusIssued  = "issued"
	CertificateStatusFailed  = "failed"

	QueueStatusQueued  = "queued"
	QueueStatusSending = "sending"
	QueueStatusSent    = "sent"
	QueueStatusFailed  = "failed"

	EventDirectionInbound  = "inbound"
	EventDirectionOutbound = "outbound"

	EventStatusDelivered = "delivered"
	EventStatusJunk      = "junk"
	EventStatusRejected  = "rejected"
	EventStatusSent      = "sent"
	EventStatusDeferred  = "deferred"
	EventStatusBounced   = "bounced"
)

// UserDocument is an administrator of the web interface
type UserDocument struct {
	ID          string     `bson:"_id" json:"id"`
	FirstName   string     `bson:"firstName" json:"first_name"`
	LastName    string     `bson:"lastName" json:"last_name"`
	Username    string     `bson:"username" json:"username"`
	Password    string     `bson:"password" json:"-"`
	CreatedAt   time.Time  `bson:"createdAt" json:"created_at"`
	UpdatedAt   time.Time  `bson:"updatedAt" json:"updated_at"`
	LastLoginAt *time.Time `bson:"lastLoginAt" json:"last_login_at"`
}

// SessionDocument is a signed-in web session, of an administrator or of a mailbox using webmail. The ID is the SHA-256
// hash of the session cookie, so a leaked database does not leak usable sessions.
type SessionDocument struct {
	ID        string    `bson:"_id"`
	Kind      string    `bson:"kind"`
	SubjectID string    `bson:"subjectID"`
	CreatedAt time.Time `bson:"createdAt"`
	ExpiresAt time.Time `bson:"expiresAt"`
}

// DomainDocument is a domain name the server receives and sends email for
type DomainDocument struct {
	ID                string            `bson:"_id" json:"id"`
	Name              string            `bson:"name" json:"name"`
	CatchAllMailboxID *string           `bson:"catchAllMailboxID" json:"catch_all_mailbox_id"`
	DKIMSelector      string            `bson:"dkimSelector" json:"dkim_selector"`
	DKIMPublicKey     string            `bson:"dkimPublicKey" json:"-"`
	VerifiedAt        *time.Time        `bson:"verifiedAt" json:"verified_at"`
	DNSCheck          *DNSCheck         `bson:"dnsCheck" json:"dns_check"`
	Certificate       CertificateStatus `bson:"certificate" json:"certificate"`

	// AutoconfigCertificates are the TLS certificates of the names email apps look up the domain's settings at, by the
	// ID of their DNS record (dnscheck.AutoconfigRecords). A name gets one once its record is found and the domain is
	// verified.
	AutoconfigCertificates map[string]CertificateStatus `bson:"autoconfigCertificates,omitempty" json:"autoconfig_certificates"`

	CreatedAt time.Time `bson:"createdAt" json:"created_at"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updated_at"`
}

// DNSCheck is the outcome of the last time a domain's DNS records were checked
type DNSCheck struct {
	CheckedAt time.Time         `bson:"checkedAt" json:"checked_at"`
	Records   []DNSRecordResult `bson:"records" json:"records"`
}

// DNSRecordResult is whether one expected DNS record was found, matching by the ID of the expected record
type DNSRecordResult struct {
	ID      string   `bson:"id" json:"id"`
	Status  string   `bson:"status" json:"status"`
	Found   []string `bson:"found" json:"found"`
	Message string   `bson:"message" json:"message"`
}

// CertificateStatus is where getting a TLS certificate for a name is at
type CertificateStatus struct {
	Status    string     `bson:"status" json:"status"`
	Error     string     `bson:"error" json:"error"`
	ExpiresAt *time.Time `bson:"expiresAt" json:"expires_at"`
	UpdatedAt *time.Time `bson:"updatedAt" json:"updated_at"`
}

// MailboxDocument is an email address that can sign in to receive and send email, from webmail, IMAP, POP3 or SMTP.
// SMTPAllowedIPs are the addresses and CIDR ranges it may sign in to SMTP from, to send email; empty allows any.
type MailboxDocument struct {
	ID             string      `bson:"_id" json:"id"`
	DomainID       string      `bson:"domainID" json:"domain_id"`
	Address        string      `bson:"address" json:"address"`
	Name           string      `bson:"name" json:"name"`
	Password       string      `bson:"password" json:"-"`
	ZoneID         *string     `bson:"zoneID" json:"zone_id"`
	Forwarding     *Forwarding `bson:"forwarding" json:"forwarding"`
	SMTPAllowedIPs []string    `bson:"smtpAllowedIPs" json:"smtp_allowed_ips"`
	CreatedAt      time.Time   `bson:"createdAt" json:"created_at"`
	UpdatedAt      time.Time   `bson:"updatedAt" json:"updated_at"`
	LastLoginAt    *time.Time  `bson:"lastLoginAt" json:"last_login_at"`
}

// Forwarding sends a mailbox's incoming email on to other addresses, keeping a copy in the mailbox with KeepCopy. A
// mailbox without addresses to forward to keeps its email as usual.
type Forwarding struct {
	Addresses []string `bson:"addresses" json:"addresses"`
	KeepCopy  bool     `bson:"keepCopy" json:"keep_copy"`
}

// FilterDocument is one of a mailbox's filters, which act on the email the mailbox receives. They run on each email in
// order of Position, and each one acts on the email when it meets the filter's conditions.
type FilterDocument struct {
	ID         string           `bson:"_id" json:"id"`
	MailboxID  string           `bson:"mailboxID" json:"mailbox_id"`
	Name       string           `bson:"name" json:"name"`
	Position   int              `bson:"position" json:"-"`
	Conditions FilterConditions `bson:"conditions" json:"conditions"`
	Actions    FilterActions    `bson:"actions" json:"actions"`
	CreatedAt  time.Time        `bson:"createdAt" json:"created_at"`
	UpdatedAt  time.Time        `bson:"updatedAt" json:"updated_at"`
}

// FilterConditions are what an email must have for a filter to act on it: one entry of every list that has any, and
// none of the entries of every Not list that has any. Domains are domains it is from, counting their subdomains; IPs
// addresses and CIDR ranges of the server it comes from; Subject and Content text its subject or body contains, in any
// case.
type FilterConditions struct {
	Domains    []string `bson:"domains" json:"domains"`
	NotDomains []string `bson:"notDomains" json:"not_domains"`
	IPs        []string `bson:"ips" json:"ips"`
	NotIPs     []string `bson:"notIPs" json:"not_ips"`
	Subject    []string `bson:"subject" json:"subject"`
	NotSubject []string `bson:"notSubject" json:"not_subject"`
	Content    []string `bson:"content" json:"content"`
	NotContent []string `bson:"notContent" json:"not_content"`
}

// FilterActions are what a filter does with an email it matches: reject it, or else store it in the folder FolderID (nil
// to leave it where it goes) and mark it read with MarkRead. Stop keeps the filters after it from running on the email.
type FilterActions struct {
	Reject   bool    `bson:"reject" json:"reject"`
	FolderID *string `bson:"folderID" json:"folder_id"`
	MarkRead bool    `bson:"markRead" json:"mark_read"`
	Stop     bool    `bson:"stop" json:"stop"`
}

// AliasDocument is an address of a domain without a mailbox of its own, whose email goes on to its destinations:
// mailboxes and aliases on this server, and addresses on other servers, which it is forwarded to
type AliasDocument struct {
	ID           string    `bson:"_id" json:"id"`
	DomainID     string    `bson:"domainID" json:"domain_id"`
	Address      string    `bson:"address" json:"address"`
	Destinations []string  `bson:"destinations" json:"destinations"`
	CreatedAt    time.Time `bson:"createdAt" json:"created_at"`
	UpdatedAt    time.Time `bson:"updatedAt" json:"updated_at"`
}

// ZoneDocument is a set of addresses a domain's email can be sent from, such as one kept for marketing email so that a
// blocklisting of it cannot affect the rest. Mailboxes in a zone send from its addresses, greeting other mail servers
// as its hostname; the others send from the server's own.
type ZoneDocument struct {
	ID        string    `bson:"_id" json:"id"`
	DomainID  string    `bson:"domainID" json:"domain_id"`
	Name      string    `bson:"name" json:"name"`
	Hostname  string    `bson:"hostname" json:"hostname"`
	IPv4      string    `bson:"ipv4" json:"ipv4"`
	IPv6      string    `bson:"ipv6" json:"ipv6"`
	CreatedAt time.Time `bson:"createdAt" json:"created_at"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updated_at"`
}

// FolderDocument is a folder of a mailbox (an IMAP mailbox), such as INBOX or Sent. Name is the full path with "/"
// between levels.
type FolderDocument struct {
	ID          string    `bson:"_id" json:"id"`
	MailboxID   string    `bson:"mailboxID" json:"mailbox_id"`
	Name        string    `bson:"name" json:"name"`
	SpecialUse  string    `bson:"specialUse" json:"special_use"`
	UIDValidity uint32    `bson:"uidValidity" json:"-"`
	UIDNext     uint32    `bson:"uidNext" json:"-"`
	Subscribed  bool      `bson:"subscribed" json:"-"`
	CreatedAt   time.Time `bson:"createdAt" json:"created_at"`
}

// MessageDocument is a stored email. The raw message is in GridFS (DataID), which messages copied between folders
// share; the other fields are parsed from it once so lists and searches don't need to read it.
type MessageDocument struct {
	ID             string        `bson:"_id" json:"id"`
	MailboxID      string        `bson:"mailboxID" json:"-"`
	FolderID       string        `bson:"folderID" json:"folder_id"`
	UID            uint32        `bson:"uid" json:"-"`
	Flags          []string      `bson:"flags" json:"flags"`
	DataID         bson.ObjectID `bson:"dataID" json:"-"`
	Size           int64         `bson:"size" json:"size"`
	InternalDate   time.Time     `bson:"internalDate" json:"received_at"`
	Date           *time.Time    `bson:"date" json:"date"`
	MessageID      string        `bson:"messageID" json:"message_id"`
	Subject        string        `bson:"subject" json:"subject"`
	From           *Address      `bson:"from" json:"from"`
	To             []Address     `bson:"to" json:"to"`
	Cc             []Address     `bson:"cc" json:"cc"`
	Preview        string        `bson:"preview" json:"preview"`
	HasAttachments bool          `bson:"hasAttachments" json:"has_attachments"`
	Auth           *MessageAuth  `bson:"auth" json:"auth"`
}

type Address struct {
	Name    string `bson:"name" json:"name"`
	Address string `bson:"address" json:"address"`
}

// MessageAuth is how a received email authenticated: SPF, DKIM and DMARC results
type MessageAuth struct {
	SPF   string `bson:"spf" json:"spf"`
	DKIM  string `bson:"dkim" json:"dkim"`
	DMARC string `bson:"dmarc" json:"dmarc"`
}

// QueueDocument is an email waiting to be delivered to one recipient on another server. Emails to several remote
// recipients have one item each, sharing the signed message data.
type QueueDocument struct {
	ID            string        `bson:"_id" json:"id"`
	DataID        bson.ObjectID `bson:"dataID" json:"-"`
	DomainID      string        `bson:"domainID" json:"domain_id"`
	ZoneID        *string       `bson:"zoneID" json:"zone_id"`
	From          string        `bson:"from" json:"from"`
	To            string        `bson:"to" json:"to"`
	Subject       string        `bson:"subject" json:"subject"`
	Status        string        `bson:"status" json:"status"`
	Attempts      int           `bson:"attempts" json:"attempts"`
	LastError     string        `bson:"lastError" json:"last_error"`
	NextAttemptAt time.Time     `bson:"nextAttemptAt" json:"next_attempt_at"`
	CreatedAt     time.Time     `bson:"createdAt" json:"created_at"`
	UpdatedAt     time.Time     `bson:"updatedAt" json:"updated_at"`
}

// EventDocument is an entry in the mail log: an email received, rejected, sent, deferred or bounced
type EventDocument struct {
	ID        string    `bson:"_id" json:"id"`
	Timestamp time.Time `bson:"timestamp" json:"timestamp"`
	Direction string    `bson:"direction" json:"direction"`
	Status    string    `bson:"status" json:"status"`
	From      string    `bson:"from" json:"from"`
	To        []string  `bson:"to" json:"to"`
	Subject   string    `bson:"subject" json:"subject"`
	Remote    string    `bson:"remote" json:"remote"`
	Detail    string    `bson:"detail" json:"detail"`
}

// StatsDocument counts the emails of one day (the ID, as YYYY-MM-DD in UTC)
type StatsDocument struct {
	ID       string `bson:"_id" json:"date"`
	Received int64  `bson:"received" json:"received"`
	Sent     int64  `bson:"sent" json:"sent"`
	Rejected int64  `bson:"rejected" json:"rejected"`
	Bounced  int64  `bson:"bounced" json:"bounced"`
}

// DomainStatsDocument counts the emails of one domain on one day (Date, as YYYY-MM-DD in UTC): received for its
// addresses, sent from them, rejected on the way to them and bounced on the way from them
type DomainStatsDocument struct {
	ID       string `bson:"_id" json:"-"`
	DomainID string `bson:"domainID" json:"-"`
	Date     string `bson:"date" json:"date"`
	Received int64  `bson:"received" json:"received"`
	Sent     int64  `bson:"sent" json:"sent"`
	Rejected int64  `bson:"rejected" json:"rejected"`
	Bounced  int64  `bson:"bounced" json:"bounced"`
}

// APIKeyDocument is a key for sending email through the REST API or SMTP from any address of its domain. Only the
// SHA-256 hash of the key is kept. AllowedIPs are the addresses and CIDR ranges it may be used from; empty allows any.
type APIKeyDocument struct {
	ID         string     `bson:"_id" json:"id"`
	DomainID   string     `bson:"domainID" json:"domain_id"`
	Name       string     `bson:"name" json:"name"`
	KeyHash    string     `bson:"keyHash" json:"-"`
	Prefix     string     `bson:"prefix" json:"prefix"`
	AllowedIPs []string   `bson:"allowedIPs" json:"allowed_ips"`
	CreatedAt  time.Time  `bson:"createdAt" json:"created_at"`
	LastUsedAt *time.Time `bson:"lastUsedAt" json:"last_used_at"`
}

// SchemaDocument is the only document of the schema collection: the version of the database's layout, which is how
// many of Migrations it has had, and the version of Mailstead that last changed it
type SchemaDocument struct {
	ID         string    `bson:"_id"`
	Version    int       `bson:"version"`
	AppVersion string    `bson:"appVersion"`
	UpdatedAt  time.Time `bson:"updatedAt"`
}
