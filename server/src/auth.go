package main

import (
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie   = "mailstead_session"
	sessionLifetime = 30 * 24 * time.Hour

	// maxSignInFailures failed sign-ins from one address within signInWindow block it for the rest of the window, across
	// the web interface, SMTP, IMAP and POP3, which stops passwords being guessed
	maxSignInFailures = 10
	signInWindow      = 15 * time.Minute

	minPasswordLength = 8

	// maxNameLength is the most characters an administrator's first or last name can have
	maxNameLength = 50
)

var (
	errTooManyAttempts   = errors.New("too many failed sign-ins, try again later")
	errInvalidCredential = errors.New("invalid credentials")
	errAddressNotAllowed = errors.New("the API key cannot be used from this address")

	limiter = &signInLimiter{failures: make(map[string]*signInFailures)}
)

type signInLimiter struct {
	mutex    sync.Mutex
	failures map[string]*signInFailures
}

type signInFailures struct {
	count   int
	resetAt time.Time
}

// key groups IPv6 addresses by their /64, since one client usually has a whole /64
func (l *signInLimiter) key(ip net.IP) string {
	if ip == nil {
		return ""
	}

	if ip.To4() == nil {
		return ip.Mask(net.CIDRMask(64, 128)).String()
	}

	return ip.String()
}

func (l *signInLimiter) blocked(ip net.IP) bool {
	l.mutex.Lock()

	defer l.mutex.Unlock()

	entry, ok := l.failures[l.key(ip)]

	return ok && time.Now().Before(entry.resetAt) && entry.count >= maxSignInFailures
}

func (l *signInLimiter) fail(ip net.IP) {
	l.mutex.Lock()

	defer l.mutex.Unlock()

	now := time.Now()

	for key, entry := range l.failures {
		if now.After(entry.resetAt) {
			delete(l.failures, key)
		}
	}

	key := l.key(ip)
	entry, ok := l.failures[key]

	if !ok {
		entry = &signInFailures{resetAt: now.Add(signInWindow)}
		l.failures[key] = entry
	}

	entry.count++
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	return string(hash), err
}

func validatePassword(password string) error {
	if len(password) < minPasswordLength {
		return userError("The password must be at least 8 characters long")
	}

	if len(password) > 72 {
		return userError("The password must be at most 72 characters long")
	}

	return nil
}

// validateName checks an administrator's first and last name, which are already trimmed
func validateName(firstName, lastName string) error {
	if len(firstName) < 1 {
		return userError("Enter a first name")
	}

	if len(lastName) < 1 {
		return userError("Enter a last name")
	}

	if utf8.RuneCountInString(firstName) > maxNameLength || utf8.RuneCountInString(lastName) > maxNameLength {
		return userError("First and last names must be at most 50 characters long")
	}

	return nil
}

// authenticateMailbox checks a mailbox's address and password, for webmail, IMAP and POP3
func authenticateMailbox(ip net.IP, address, password string) (*database.MailboxDocument, error) {
	return signInMailbox(ip, address, password, false)
}

// authenticateSMTPMailbox checks a mailbox's address and password for sending email over SMTP, which the mailbox may
// only allow from some addresses. Signing in from any other address fails just like a wrong password, so it cannot be
// used to find out whether a password is right.
func authenticateSMTPMailbox(ip net.IP, address, password string) (*database.MailboxDocument, error) {
	return signInMailbox(ip, address, password, true)
}

func signInMailbox(ip net.IP, address, password string, smtp bool) (*database.MailboxDocument, error) {
	if limiter.blocked(ip) {
		return nil, errTooManyAttempts
	}

	mailbox, err := db.FindOneMailbox(bson.M{"address": strings.ToLower(strings.TrimSpace(address))})

	if err != nil {
		return nil, err
	}

	if mailbox == nil || bcrypt.CompareHashAndPassword([]byte(mailbox.Password), []byte(password)) != nil {
		limiter.fail(ip)

		return nil, errInvalidCredential
	}

	if smtp && !allowsIP(mailbox.SMTPAllowedIPs, ip) {
		slog.Warn("Refused an SMTP sign-in from an address the mailbox does not allow", slog.String("mailbox", mailbox.Address), slog.String("ip", ip.String()))
		limiter.fail(ip)

		return nil, errInvalidCredential
	}

	now := time.Now()

	if mailbox.LastLoginAt == nil || now.Sub(*mailbox.LastLoginAt) > time.Minute {
		db.UpdateOne(database.CollectionMailboxes, bson.M{"_id": mailbox.ID}, bson.M{"$set": bson.M{"lastLoginAt": now}})
	}

	return mailbox, nil
}

// authenticateDomain checks a domain's name and one of its API keys, which apps sign in to SMTP with to send from any
// address of the domain. A key used from an address it does not allow returns errAddressNotAllowed; keys cannot be
// guessed, so saying so gives nothing away.
func authenticateDomain(ip net.IP, name, secret string) (*database.DomainDocument, *database.APIKeyDocument, error) {
	if limiter.blocked(ip) {
		return nil, nil, errTooManyAttempts
	}

	domain, err := db.FindOneDomain(bson.M{"name": strings.ToLower(strings.TrimSpace(name))})

	if err != nil {
		return nil, nil, err
	}

	var key *database.APIKeyDocument

	if domain != nil {
		if key, err = db.FindOneAPIKey(bson.M{"keyHash": hashToken(secret), "domainID": domain.ID}); err != nil {
			return nil, nil, err
		}
	}

	if key == nil {
		limiter.fail(ip)

		return nil, nil, errInvalidCredential
	}

	if !allowsIP(key.AllowedIPs, ip) {
		return nil, nil, errAddressNotAllowed
	}

	return domain, key, nil
}

// authenticateUser checks an administrator's username and password
func authenticateUser(ip net.IP, username, password string) (*database.UserDocument, error) {
	if limiter.blocked(ip) {
		return nil, errTooManyAttempts
	}

	user, err := db.FindOneUser(bson.M{"username": strings.ToLower(strings.TrimSpace(username))})

	if err != nil {
		return nil, err
	}

	if user == nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		limiter.fail(ip)

		return nil, errInvalidCredential
	}

	db.UpdateOne(database.CollectionUsers, bson.M{"_id": user.ID}, bson.M{"$set": bson.M{"lastLoginAt": time.Now()}})

	return user, nil
}

// Session is who a web request is signed in as: an administrator, or a mailbox using webmail
type Session struct {
	User    *database.UserDocument
	Mailbox *database.MailboxDocument
}

// CanAccessMailbox reports whether a session may read and send a mailbox's email. Administrators can use every mailbox.
func (s *Session) CanAccessMailbox(mailboxID string) bool {
	return s.User != nil || (s.Mailbox != nil && s.Mailbox.ID == mailboxID)
}

// startSession signs a browser in and sets its session cookie
func startSession(w http.ResponseWriter, r *http.Request, kind, subjectID string) error {
	token := RandomHexString(32)
	now := time.Now()

	err := db.InsertOne(database.CollectionSessions, &database.SessionDocument{
		ID:        hashToken(token),
		Kind:      kind,
		SubjectID: subjectID,
		CreatedAt: now,
		ExpiresAt: now.Add(sessionLifetime),
	})

	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  now.Add(sessionLifetime),
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})

	return nil
}

// endSession signs a browser out
func endSession(w http.ResponseWriter, r *http.Request) error {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if _, err = db.DeleteOne(database.CollectionSessions, bson.M{"_id": hashToken(cookie.Value)}); err != nil {
			return err
		}
	}

	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})

	return nil
}

// getSession returns who a request is signed in as, or nil
func getSession(r *http.Request) (*Session, error) {
	cookie, err := r.Cookie(sessionCookie)

	if err != nil || len(cookie.Value) < 1 {
		return nil, nil
	}

	session, err := db.FindOneSession(bson.M{"_id": hashToken(cookie.Value), "expiresAt": bson.M{"$gt": time.Now()}})

	if err != nil || session == nil {
		return nil, err
	}

	switch session.Kind {
	case database.SessionKindUser:
		user, err := db.FindOneUser(bson.M{"_id": session.SubjectID})

		if err != nil || user == nil {
			return nil, err
		}

		return &Session{User: user}, nil
	case database.SessionKindMailbox:
		mailbox, err := db.FindOneMailbox(bson.M{"_id": session.SubjectID})

		if err != nil || mailbox == nil {
			return nil, err
		}

		return &Session{Mailbox: mailbox}, nil
	}

	return nil, nil
}

// sameOrigin rejects state-changing requests sent from other websites. Browsers always send Origin on those, and the
// session cookie's SameSite setting already keeps it off most of them; this covers the rest. A reverse proxy (or the
// website's development server) in front passes the host the browser used as X-Forwarded-Host, which a page on
// another website cannot set without the server allowing it.
func sameOrigin(r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}

	origin := r.Header.Get("Origin")

	if len(origin) < 1 {
		return true
	}

	parsed, err := url.Parse(origin)

	if err != nil {
		return false
	}

	return strings.EqualFold(parsed.Host, r.Host) || strings.EqualFold(parsed.Host, r.Header.Get("X-Forwarded-Host"))
}

// withSession runs a handler for any signed-in request
func withSession(handler func(w http.ResponseWriter, r *http.Request, session *Session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !ready.Load() {
			writeError(w, http.StatusServiceUnavailable, "Mailstead has not been set up yet")

			return
		}

		if !sameOrigin(r) {
			writeError(w, http.StatusForbidden, "Requests from other websites are not allowed")

			return
		}

		session, err := getSession(r)

		if err != nil {
			writeInternalServerError(w, err)

			return
		}

		if session == nil {
			writeError(w, http.StatusUnauthorized, "Sign in to continue")

			return
		}

		handler(w, r, session)
	}
}

// withAdmin runs a handler for requests signed in as an administrator
func withAdmin(handler func(w http.ResponseWriter, r *http.Request, user *database.UserDocument)) http.HandlerFunc {
	return withSession(func(w http.ResponseWriter, r *http.Request, session *Session) {
		if session.User == nil {
			writeError(w, http.StatusForbidden, "Only administrators can do this")

			return
		}

		handler(w, r, session.User)
	})
}
