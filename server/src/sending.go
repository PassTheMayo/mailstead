package main

import (
	"crypto"
	"log/slog"
	"net"
	"strings"
	"sync"
	"time"

	"main/src/database"
	"main/src/message"
	"main/src/store"

	"github.com/emersion/go-imap/v2"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// dkimKeys caches the DKIM signing keys of domains by name
var dkimKeys sync.Map

// outgoing is an email to send from one of the server's domains. ip is the address of the app, email app or browser it
// was sent from, which the filters of mailboxes here can match.
type outgoing struct {
	domain     *database.DomainDocument
	sender     *database.MailboxDocument
	from       string
	recipients []string
	raw        []byte
	subject    string
	saveSent   bool
	ip         net.IP
}

// sendMessage delivers an email to its recipients: straight into the mailboxes of recipients on this server, as their
// filters say, and through the queue, signed with the domain's DKIM key, to everyone else. Recipients on this server
// whose aliases or mailboxes forward to other servers get it there as it is, sent by its sender, since this server may
// send for the sender's domain. With saveSent, a copy goes to the sender's Sent folder.
func sendMessage(o *outgoing) error {
	var remote []string

	queued := make(map[string]bool)
	email := newIncomingEmail(o.from, o.ip, o.raw)

	// filtered is what the filters of each mailbox here did with the email, so each mailbox gets it once however many
	// recipients lead to it
	filtered := make(map[string]filterResult)

	addRemote := func(address string) {
		if !queued[address] {
			queued[address] = true
			remote = append(remote, address)
		}
	}

	for _, recipient := range o.recipients {
		route, err := routeRecipient(recipient)

		if err != nil {
			return err
		}

		if route.domain == nil {
			addRemote(recipient)

			continue
		}

		rejected := len(route.mailboxes) > 0

		for _, mailbox := range route.mailboxes {
			result, ok := filtered[mailbox.ID]

			if !ok {
				if result, err = deliverSent(o, email, recipient, route, mailbox); err != nil {
					return err
				}

				filtered[mailbox.ID] = result
			}

			rejected = rejected && result.rejected
		}

		// As with email from other servers, email that every mailbox the recipient leads to rejects is not forwarded
		if !rejected {
			for _, f := range route.forwards {
				addRemote(f.address)
			}
		}
	}

	if len(remote) > 0 {
		if err := queueMessage(o, remote); err != nil {
			return err
		}
	}

	if o.saveSent && o.sender != nil {
		folder, err := mailStore.FindSpecialFolder(o.sender.ID, imap.MailboxAttrSent)

		if err == nil && folder != nil {
			_, err = mailStore.Append(folder, o.raw, store.AppendOptions{Flags: []string{string(imap.FlagSeen)}})
		}

		if err != nil {
			slog.Error("Could not save a sent email", slog.String("mailbox", o.sender.Address), slog.String("error", err.Error()))
		}
	}

	return nil
}

// deliverSent stores an email sent from this server in a mailbox here that one of its recipients leads to, as the
// mailbox's filters say, and logs that it was delivered or rejected
func deliverSent(o *outgoing, email *incomingEmail, recipient string, route *recipientRoute, mailbox *database.MailboxDocument) (filterResult, error) {
	filtered, err := filterEmail(mailbox, email)

	if err != nil {
		return filtered, err
	}

	event := database.EventDocument{Direction: database.EventDirectionOutbound, From: o.from, To: []string{recipient}, Subject: o.subject, Remote: "local"}

	if filtered.rejected {
		event.Status = database.EventStatusRejected
		event.Detail = "Rejected by " + rejectionNote(mailbox, filtered)
		logEvent(event)
		db.IncrementStats(bson.M{"rejected": 1})
		db.IncrementDomainStats(route.domain.ID, bson.M{"rejected": 1})

		return filtered, nil
	}

	if err = deliverLocal(mailbox, o.raw, false, nil, filtered); err != nil {
		return filtered, err
	}

	event.Status = database.EventStatusDelivered
	event.Detail = "Delivered to a mailbox on this server"

	if mailbox.Address != recipient {
		event.Detail = "Delivered to " + mailbox.Address + " on this server"
	}

	if note := filterNote(mailbox, filtered); len(note) > 0 {
		event.Detail += "; " + note
	}

	logEvent(event)
	db.IncrementStats(map[string]any{"sent": 1, "received": 1})
	db.IncrementDomainStats(o.domain.ID, bson.M{"sent": 1})
	db.IncrementDomainStats(route.domain.ID, bson.M{"received": 1})

	return filtered, nil
}

// queueMessage signs an email and queues it for each remote recipient
func queueMessage(o *outgoing, recipients []string) error {
	signed := o.raw

	if key, err := dkimKey(o.domain); err != nil {
		slog.Error("Could not load a DKIM key; sending without a signature", slog.String("domain", o.domain.Name), slog.String("error", err.Error()))
	} else if signed, err = message.SignDKIM(o.raw, o.domain.Name, o.domain.DKIMSelector, key); err != nil {
		slog.Error("Could not sign an email with DKIM; sending without a signature", slog.String("domain", o.domain.Name), slog.String("error", err.Error()))

		signed = o.raw
	}

	zoneID, err := senderZoneID(o)

	if err != nil {
		return err
	}

	dataID, err := db.UploadData(signed)

	if err != nil {
		return err
	}

	now := time.Now()
	items := make([]any, 0, len(recipients))

	for _, recipient := range recipients {
		items = append(items, &database.QueueDocument{
			ID:            database.NewID(),
			DataID:        dataID,
			DomainID:      o.domain.ID,
			ZoneID:        zoneID,
			From:          o.from,
			To:            recipient,
			Subject:       o.subject,
			Status:        database.QueueStatusQueued,
			NextAttemptAt: now,
			CreatedAt:     now,
			UpdatedAt:     now,
		})
	}

	if err = db.InsertMany(database.CollectionQueue, items); err != nil {
		db.DeleteData(dataID)

		return err
	}

	wakeQueue()

	return nil
}

// senderZoneID is the zone an email is sent from: that of the mailbox sending it, or for email sent through the API, of
// the mailbox with its sender address. Without one it goes from the server's own addresses.
func senderZoneID(o *outgoing) (*string, error) {
	if o.sender != nil {
		return o.sender.ZoneID, nil
	}

	mailbox, err := db.FindOneMailbox(bson.M{"address": o.from})

	if err != nil || mailbox == nil {
		return nil, err
	}

	return mailbox.ZoneID, nil
}

// dkimKey returns the key a domain's email is signed with
func dkimKey(domain *database.DomainDocument) (crypto.Signer, error) {
	if key, ok := dkimKeys.Load(domain.Name); ok {
		return key.(crypto.Signer), nil
	}

	key, err := message.LoadDKIMKey(dkimKeyFile(domain.Name))

	if err != nil {
		return nil, err
	}

	dkimKeys.Store(domain.Name, key)

	return key, nil
}

// checkRecipients normalizes the recipients of an email sent from webmail or the API, and rejects addresses on this
// server's domains that lead nowhere
func checkRecipients(lists ...[]string) ([]string, error) {
	var recipients []string

	seen := make(map[string]bool)

	for _, list := range lists {
		for _, value := range list {
			if len(strings.TrimSpace(value)) < 1 {
				continue
			}

			address, err := NormalizeAddress(value)

			if err != nil {
				return nil, userError(value + " is not a valid email address")
			}

			if seen[address] {
				continue
			}

			route, err := routeRecipient(address)

			if err != nil {
				return nil, err
			}

			if route.domain != nil && route.empty() {
				return nil, userError(address + " does not exist on this server")
			}

			seen[address] = true
			recipients = append(recipients, address)
		}
	}

	if len(recipients) < 1 {
		return nil, userError("Add at least one recipient")
	}

	if len(recipients) > maxRecipients {
		return nil, userError("An email can have at most 100 recipients")
	}

	return recipients, nil
}
