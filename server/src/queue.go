package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"

	"main/src/database"
	"main/src/delivery"
	"main/src/message"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	queueWorkers = 4

	// queueLease is how long a claimed item is left alone before another worker may try it, should sending it stall
	queueLease = 10 * time.Minute

	deliveryTimeout = 5 * time.Minute

	// queueGiveUpAfter is how long an email that keeps failing temporarily is tried before it bounces
	queueGiveUpAfter = 3 * 24 * time.Hour

	// queueHistory is how long sent and failed emails stay listed in the queue
	queueHistory = 7 * 24 * time.Hour
)

// retryDelays are the waits after each failed attempt; the last one repeats until the email is given up on
var retryDelays = []time.Duration{
	time.Minute, 5 * time.Minute, 15 * time.Minute, 30 * time.Minute, time.Hour, 2 * time.Hour, 4 * time.Hour,
}

// queueWake makes the workers look for due emails at once, after new ones are queued
var queueWake = make(chan struct{}, queueWorkers)

func wakeQueue() {
	for i := 0; i < queueWorkers; i++ {
		select {
		case queueWake <- struct{}{}:
		default:
		}
	}
}

// runQueue delivers queued emails to remote mail servers
func runQueue() {
	for i := 0; i < queueWorkers; i++ {
		go queueWorker()
	}

	for {
		purgeQueue()

		time.Sleep(time.Hour)
	}
}

func queueWorker() {
	for {
		item, err := db.ClaimQueueItem(time.Now(), queueLease)

		if err != nil {
			slog.Error("Could not read the queue", slog.String("error", err.Error()))
		}

		if item == nil {
			select {
			case <-queueWake:
			case <-time.After(5 * time.Second):
			}

			continue
		}

		deliverQueueItem(item)
	}
}

// sendingSource is where a queued email is sent from: its zone's addresses and hostname, or the server's own when it has
// no zone or its zone was deleted
func sendingSource(item *database.QueueDocument) (delivery.Source, *database.ZoneDocument, error) {
	c := currentConfig()
	source := delivery.Source{Hostname: c.Hostname, AllowIPv6: len(c.PublicIPv6) > 0}

	if item.ZoneID == nil {
		return source, nil, nil
	}

	zone, err := db.FindOneZone(bson.M{"_id": *item.ZoneID})

	if err != nil || zone == nil {
		return source, nil, err
	}

	return delivery.Source{Hostname: zone.Hostname, IPv4: net.ParseIP(zone.IPv4), IPv6: net.ParseIP(zone.IPv6), AllowIPv6: len(zone.IPv6) > 0}, zone, nil
}

func deliverQueueItem(item *database.QueueDocument) {
	data, err := db.ReadData(item.DataID)

	var zone *database.ZoneDocument

	if err == nil {
		var source delivery.Source

		if source, zone, err = sendingSource(item); err == nil {
			client := delivery.NewClient(source, net.DefaultResolver)

			ctx, cancel := context.WithTimeout(context.Background(), deliveryTimeout)
			err = client.Deliver(ctx, item.From, item.To, data)
			cancel()
		}
	}

	// The mail log tells which zone an email left from, as the zone decides the address other servers see
	zoneNote := ""

	if zone != nil {
		zoneNote = " (sent from the " + zone.Name + " zone)"
	}

	now := time.Now()
	event := database.EventDocument{Direction: database.EventDirectionOutbound, From: item.From, To: []string{item.To}, Subject: item.Subject, Remote: DomainOf(item.To)}

	if err == nil {
		db.UpdateOne(database.CollectionQueue, bson.M{"_id": item.ID}, bson.M{"$set": bson.M{"status": database.QueueStatusSent, "lastError": "", "updatedAt": now}})

		event.Status = database.EventStatusSent
		event.Detail = fmt.Sprintf("Delivered on attempt %d%s", item.Attempts, zoneNote)
		logEvent(event)
		db.IncrementStats(bson.M{"sent": 1})
		db.IncrementDomainStats(item.DomainID, bson.M{"sent": 1})

		return
	}

	if !delivery.IsPermanent(err) && now.Sub(item.CreatedAt) < queueGiveUpAfter {
		delay := retryDelays[min(item.Attempts-1, len(retryDelays)-1)]

		db.UpdateOne(database.CollectionQueue, bson.M{"_id": item.ID}, bson.M{"$set": bson.M{
			"status":        database.QueueStatusQueued,
			"lastError":     err.Error(),
			"nextAttemptAt": now.Add(delay),
			"updatedAt":     now,
		}})

		event.Status = database.EventStatusDeferred
		event.Detail = err.Error() + zoneNote
		logEvent(event)

		return
	}

	db.UpdateOne(database.CollectionQueue, bson.M{"_id": item.ID}, bson.M{"$set": bson.M{"status": database.QueueStatusFailed, "lastError": err.Error(), "updatedAt": now}})

	event.Status = database.EventStatusBounced
	event.Detail = err.Error() + zoneNote
	logEvent(event)
	db.IncrementStats(bson.M{"bounced": 1})
	db.IncrementDomainStats(item.DomainID, bson.M{"bounced": 1})

	bounce(item, err.Error())
}

// bounce tells the sender that an email could not be delivered: a sender with a mailbox here, or the original sender
// of a forwarded email, whose address its SRS sender stands for
func bounce(item *database.QueueDocument, reason string) {
	if len(item.From) < 1 {
		return
	}

	if sender, ok := srsRewriter.Reverse(item.From, time.Now()); ok {
		domain, err := db.FindOneDomain(bson.M{"_id": item.DomainID})

		if err != nil || domain == nil {
			return
		}

		raw, err := bounceMessage(item, sender, reason)

		if err == nil {
			err = returnBounce(domain, sender, raw, "Undelivered: "+item.Subject)
		}

		if err != nil {
			slog.Error("Could not return a bounce to its sender", slog.String("sender", sender), slog.String("error", err.Error()))
		}

		return
	}

	mailbox, err := db.FindOneMailbox(bson.M{"address": strings.ToLower(item.From)})

	if err != nil || mailbox == nil {
		return
	}

	raw, err := bounceMessage(item, mailbox.Address, reason)

	// The bounce goes through the mailbox's filters like any email arriving in it. It has no envelope sender, as bounces
	// do, and comes from this server rather than one at an address.
	var filtered filterResult

	if err == nil {
		filtered, err = filterEmail(mailbox, newIncomingEmail("", nil, raw))
	}

	if err == nil && !filtered.rejected {
		err = deliverLocal(mailbox, raw, false, nil, filtered)
	}

	if err != nil {
		slog.Error("Could not deliver a bounce", slog.String("mailbox", mailbox.Address), slog.String("error", err.Error()))
	}
}

// bounceMessage is the email telling a sender why a queued email could not be delivered, with its headers attached
func bounceMessage(item *database.QueueDocument, to, reason string) ([]byte, error) {
	hostname := currentConfig().Hostname

	text := fmt.Sprintf(
		"This is the mail system at %s.\n\nYour email to %s could not be delivered.\n\nSubject: %s\nReason: %s\n\nThe headers of your email are attached.\n",
		hostname, item.To, item.Subject, reason,
	)

	compose := &message.Compose{
		From:    database.Address{Name: "Mail Delivery System", Address: "mailer-daemon@" + hostname},
		To:      []database.Address{{Address: to}},
		Subject: "Undelivered: " + item.Subject,
		Text:    text,
	}

	if data, err := db.ReadData(item.DataID); err == nil {
		headers := data

		if end := strings.Index(string(data), "\r\n\r\n"); end >= 0 {
			headers = data[:end+2]
		}

		compose.Attachments = []message.ComposeAttachment{{Filename: "headers.txt", ContentType: "text/plain", Data: headers}}
	}

	raw, _, err := message.Build(compose)

	return raw, err
}

// purgeQueue removes sent and failed emails from the queue once they are old, with their data
func purgeQueue() {
	filter := bson.M{
		"status":    bson.M{"$in": bson.A{database.QueueStatusSent, database.QueueStatusFailed}},
		"updatedAt": bson.M{"$lt": time.Now().Add(-queueHistory)},
	}

	items, err := db.FindManyQueueItems(filter)

	if err != nil || len(items) < 1 {
		return
	}

	if err = db.DeleteMany(database.CollectionQueue, filter); err != nil {
		slog.Error("Could not purge the queue", slog.String("error", err.Error()))

		return
	}

	released := make(map[bson.ObjectID]bool)

	for _, item := range items {
		if released[item.DataID] {
			continue
		}

		released[item.DataID] = true

		if remaining, err := db.Count(database.CollectionQueue, bson.M{"dataID": item.DataID}); err == nil && remaining < 1 {
			db.DeleteData(item.DataID)
		}
	}
}
