package main

import (
	"time"

	"main/src/database"
)

// forwardMessage queues a received email to the addresses on other servers it is forwarded to, signed with each
// forwarding domain's DKIM key. Its envelope sender is rewritten with SRS to an address of the forwarding domain, so
// the receiving servers' SPF checks see a server allowed to send for it, and bounces come back here to be returned to
// the original sender. Bounces, which have no envelope sender, are forwarded with none.
func forwardMessage(sender string, raw []byte, subject string, forwards []forward) error {
	var order []string

	domains := make(map[string]*database.DomainDocument)
	addresses := make(map[string][]string)

	for _, f := range forwards {
		if _, ok := domains[f.domain.ID]; !ok {
			order = append(order, f.domain.ID)
			domains[f.domain.ID] = f.domain
		}

		addresses[f.domain.ID] = append(addresses[f.domain.ID], f.address)
	}

	for _, id := range order {
		domain := domains[id]
		from := ""

		if len(sender) > 0 {
			from, _ = srsRewriter.Forward(sender, domain.Name, time.Now())
		}

		if err := queueMessage(&outgoing{domain: domain, from: from, raw: raw, subject: subject}, addresses[id]); err != nil {
			return err
		}
	}

	return nil
}

// returnBounce sends a bounce of an email this server forwarded back to the email's original sender, from the domain
// that forwarded it. It goes without an envelope sender, as bounces do, so it cannot bounce in turn.
func returnBounce(domain *database.DomainDocument, sender string, raw []byte, subject string) error {
	return queueMessage(&outgoing{domain: domain, raw: raw, subject: subject}, []string{sender})
}
