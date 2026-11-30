package main

import (
	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// maxAliasDepth is how many aliases and forwarding mailboxes deep an address is followed, so a long chain of them
// cannot hold up delivery
const maxAliasDepth = 8

// forward is an address on another server that email is sent on to, with the domain of the alias or mailbox sending
// it there
type forward struct {
	address string
	domain  *database.DomainDocument
}

// recipientRoute is where email to an address goes. Domain is nil when the address is not on one of this server's
// domains. An address on one goes to the mailboxes that keep a copy and the addresses on other servers it is
// forwarded to, and has nowhere to go when it has neither.
type recipientRoute struct {
	domain    *database.DomainDocument
	mailboxes []*database.MailboxDocument
	forwards  []forward
}

func (r *recipientRoute) empty() bool {
	return len(r.mailboxes) < 1 && len(r.forwards) < 1
}

// routeRecipient works out where email to an address goes: into its mailbox, unless the mailbox forwards without
// keeping a copy, and on through aliases and forwarding to every address they lead to. An address with neither a
// mailbox nor an alias goes to its domain's catch-all mailbox, when it has one.
func routeRecipient(address string) (*recipientRoute, error) {
	builder := &routeBuilder{
		domains:   make(map[string]*database.DomainDocument),
		addresses: make(map[string]bool),
		mailboxes: make(map[string]bool),
	}

	domain, err := builder.domain(DomainOf(address))

	if err != nil || domain == nil {
		return &recipientRoute{}, err
	}

	builder.route.domain = domain

	if err = builder.follow(address, nil, 0); err != nil {
		return nil, err
	}

	return &builder.route, nil
}

// routeBuilder follows an address through aliases and forwarding, visiting each address and mailbox once so aliases
// that lead to each other cannot loop
type routeBuilder struct {
	route     recipientRoute
	domains   map[string]*database.DomainDocument
	addresses map[string]bool
	mailboxes map[string]bool
}

// domain returns the domain with a name, or nil when it is not one of this server's
func (b *routeBuilder) domain(name string) (*database.DomainDocument, error) {
	if domain, ok := b.domains[name]; ok {
		return domain, nil
	}

	domain, err := db.FindOneDomain(bson.M{"name": name})

	if err != nil {
		return nil, err
	}

	b.domains[name] = domain

	return domain, nil
}

// follow adds where email to an address goes to the route. Via is the domain of the alias or mailbox that led to the
// address, and nil for the address the email was sent to.
func (b *routeBuilder) follow(address string, via *database.DomainDocument, depth int) error {
	if b.addresses[address] {
		return nil
	}

	b.addresses[address] = true

	domain, err := b.domain(DomainOf(address))

	if err != nil {
		return err
	}

	if domain == nil {
		if via != nil {
			b.route.forwards = append(b.route.forwards, forward{address: address, domain: via})
		}

		return nil
	}

	if depth > maxAliasDepth {
		return nil
	}

	mailbox, err := db.FindOneMailbox(bson.M{"address": address})

	if err != nil {
		return err
	}

	if mailbox != nil {
		return b.mailbox(mailbox, depth)
	}

	alias, err := db.FindOneAlias(bson.M{"address": address})

	if err != nil {
		return err
	}

	if alias != nil {
		for _, destination := range alias.Destinations {
			if err = b.follow(destination, domain, depth+1); err != nil {
				return err
			}
		}

		return nil
	}

	// Only the address the email was sent to falls back to the catch-all mailbox, since aliases and forwarding only lead
	// to addresses that existed when they were set up
	if via != nil || domain.CatchAllMailboxID == nil {
		return nil
	}

	if mailbox, err = db.FindOneMailbox(bson.M{"_id": *domain.CatchAllMailboxID}); err != nil || mailbox == nil {
		return err
	}

	return b.mailbox(mailbox, depth)
}

// mailbox adds a mailbox to the route, then the addresses it forwards to
func (b *routeBuilder) mailbox(mailbox *database.MailboxDocument, depth int) error {
	if b.mailboxes[mailbox.ID] {
		return nil
	}

	b.mailboxes[mailbox.ID] = true

	forwarding := mailbox.Forwarding

	if forwarding == nil || len(forwarding.Addresses) < 1 {
		b.route.mailboxes = append(b.route.mailboxes, mailbox)

		return nil
	}

	if forwarding.KeepCopy {
		b.route.mailboxes = append(b.route.mailboxes, mailbox)
	}

	domain, err := b.domain(DomainOf(mailbox.Address))

	if err != nil || domain == nil {
		return err
	}

	for _, address := range forwarding.Addresses {
		if err = b.follow(address, domain, depth+1); err != nil {
			return err
		}
	}

	return nil
}
