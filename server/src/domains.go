package main

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"time"

	"main/src/database"
	"main/src/dnscheck"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	// pendingCheckInterval is how often the DNS records of domains still being set up are checked by themselves, so
	// they finish setting up without anyone pressing Verify
	pendingCheckInterval = 5 * time.Minute

	maintenanceInterval = time.Hour
)

// hostnameCertificate is where getting the certificate for the server hostname is at
var hostnameCertificate = struct {
	sync.Mutex
	database.CertificateStatus
}{CertificateStatus: database.CertificateStatus{Status: database.CertificateStatusNone}}

// verifyDomain checks a domain's DNS records and saves the results. The first time every required record is found the
// domain becomes verified and gets its TLS certificate.
func verifyDomain(domain *database.DomainDocument) (*database.DomainDocument, error) {
	zones, err := db.FindManyZones(bson.M{"domainID": domain.ID})

	if err != nil {
		return nil, err
	}

	server := dnsServer()
	records := dnscheck.Expected(server, domain, zones)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	defer cancel()

	now := time.Now()
	check := &database.DNSCheck{CheckedAt: now, Records: dnscheck.Check(ctx, resolver, server, domain, zones, records)}
	update := bson.M{"dnsCheck": check, "updatedAt": now}
	passed := dnscheck.Passed(records, check.Records)

	if passed && domain.VerifiedAt == nil {
		update["verifiedAt"] = now
		domain.VerifiedAt = &now
	}

	if _, err := db.UpdateOne(database.CollectionDomains, bson.M{"_id": domain.ID}, bson.M{"$set": update}); err != nil {
		return nil, err
	}

	domain.DNSCheck = check

	if certificate := mailHostCertificate(domain); passed && certificate.needsIssuing() {
		domain.Certificate = certificate.issue(domain.ID)
	}

	// The names email apps look up the domain's settings at get theirs once the domain is verified and their own
	// records, which are optional, are found
	if domain.VerifiedAt != nil {
		for _, record := range dnscheck.AutoconfigRecords {
			if certificate := autoconfigCertificate(domain, record); dnscheck.Found(check.Records, record) && certificate.needsIssuing() {
				if domain.AutoconfigCertificates == nil {
					domain.AutoconfigCertificates = make(map[string]database.CertificateStatus)
				}

				domain.AutoconfigCertificates[record] = certificate.issue(domain.ID)
			}
		}
	}

	return domain, nil
}

// domainCertificate is one of a domain's names that gets a TLS certificate: its mail host, or a name email apps look up
// its settings at
type domainCertificate struct {
	host   string
	field  string // the field of the domain document that keeps where getting it is at
	status database.CertificateStatus
}

func mailHostCertificate(domain *database.DomainDocument) domainCertificate {
	return domainCertificate{host: dnscheck.MailHost(domain.Name), field: "certificate", status: domain.Certificate}
}

// autoconfigCertificate is the certificate of the name that one of dnscheck.AutoconfigRecords leads to the mail host
func autoconfigCertificate(domain *database.DomainDocument, record string) domainCertificate {
	return domainCertificate{
		host:   dnscheck.AutoconfigHost(domain.Name, record),
		field:  "autoconfigCertificates." + record,
		status: domain.AutoconfigCertificates[record],
	}
}

// domainCertificates lists each of a domain's names that gets a TLS certificate
func domainCertificates(domain *database.DomainDocument) []domainCertificate {
	result := []domainCertificate{mailHostCertificate(domain)}

	for _, record := range dnscheck.AutoconfigRecords {
		result = append(result, autoconfigCertificate(domain, record))
	}

	return result
}

// needsIssuing reports whether the certificate has not been asked for yet, or could not be had
func (c domainCertificate) needsIssuing() bool {
	return c.status.Status != database.CertificateStatusIssued && c.status.Status != database.CertificateStatusPending
}

// issue gets the certificate in the background, keeping where it is at in the domain document. It returns the pending
// status, for the caller's copy of the domain.
func (c domainCertificate) issue(domainID string) database.CertificateStatus {
	now := time.Now()
	pending := database.CertificateStatus{Status: database.CertificateStatusPending, UpdatedAt: &now}

	db.UpdateOne(database.CollectionDomains, bson.M{"_id": domainID}, bson.M{"$set": bson.M{c.field: pending}})

	go func() {
		expiresAt, err := certManager.Issue(c.host)
		now := time.Now()
		status := database.CertificateStatus{Status: database.CertificateStatusIssued, ExpiresAt: &expiresAt, UpdatedAt: &now}

		if err != nil {
			slog.Warn("Could not get a TLS certificate", slog.String("host", c.host), slog.String("error", err.Error()))

			status = database.CertificateStatus{Status: database.CertificateStatusFailed, Error: err.Error(), UpdatedAt: &now}
		} else {
			slog.Info("Got a TLS certificate", slog.String("host", c.host), slog.Time("expires_at", expiresAt))
		}

		db.UpdateOne(database.CollectionDomains, bson.M{"_id": domainID}, bson.M{"$set": bson.M{c.field: status}})
	}()

	return pending
}

// issueHostnameCertificate gets the TLS certificate for the server hostname in the background
func issueHostnameCertificate() {
	hostname := currentConfig().Hostname

	hostnameCertificate.Lock()

	if hostnameCertificate.Status == database.CertificateStatusPending || len(hostname) < 1 {
		hostnameCertificate.Unlock()

		return
	}

	now := time.Now()
	hostnameCertificate.CertificateStatus = database.CertificateStatus{Status: database.CertificateStatusPending, UpdatedAt: &now}
	hostnameCertificate.Unlock()

	go func() {
		expiresAt, err := certManager.Issue(hostname)
		now := time.Now()

		hostnameCertificate.Lock()

		defer hostnameCertificate.Unlock()

		if err != nil {
			slog.Warn("Could not get a TLS certificate", slog.String("host", hostname), slog.String("error", err.Error()))

			hostnameCertificate.CertificateStatus = database.CertificateStatus{Status: database.CertificateStatusFailed, Error: err.Error(), UpdatedAt: &now}

			return
		}

		slog.Info("Got a TLS certificate", slog.String("host", hostname), slog.Time("expires_at", expiresAt))

		hostnameCertificate.CertificateStatus = database.CertificateStatus{Status: database.CertificateStatusIssued, ExpiresAt: &expiresAt, UpdatedAt: &now}
	}()
}

// loadCertificates serves the certificates issued before the server started, and starts renewing them
func loadCertificates() {
	if expiresAt, err := certManager.Load(currentConfig().Hostname); err == nil {
		now := time.Now()

		hostnameCertificate.Lock()
		hostnameCertificate.CertificateStatus = database.CertificateStatus{Status: database.CertificateStatusIssued, ExpiresAt: &expiresAt, UpdatedAt: &now}
		hostnameCertificate.Unlock()
	}

	domains, err := db.FindManyDomains(bson.M{})

	if err != nil {
		slog.Error("Could not load the domains' certificates", slog.String("error", err.Error()))

		return
	}

	for _, domain := range domains {
		for _, certificate := range domainCertificates(domain) {
			switch certificate.status.Status {
			case database.CertificateStatusPending:
				// The server stopped while getting it, so start again
				certificate.issue(domain.ID)
			case database.CertificateStatusIssued:
				if _, err = certManager.Load(certificate.host); err != nil {
					certificate.issue(domain.ID)
				}
			}
		}
	}
}

// runMaintenance checks pending domains' DNS records every few minutes, and hourly gets the hostname's certificate
// once its DNS points here and records when renewed certificates expire
func runMaintenance() {
	lastHourly := time.Time{}

	for {
		domains, err := db.FindManyDomains(bson.M{"verifiedAt": nil})

		if err == nil {
			for _, domain := range domains {
				verifyDomain(domain)
			}
		}

		if time.Since(lastHourly) >= maintenanceInterval {
			lastHourly = time.Now()

			hourlyMaintenance()
		}

		time.Sleep(pendingCheckInterval)
	}
}

func hourlyMaintenance() {
	hostnameCertificate.Lock()
	status := hostnameCertificate.Status
	hostnameCertificate.Unlock()

	if status != database.CertificateStatusIssued && status != database.CertificateStatusPending {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		checks := dnscheck.CheckServer(ctx, resolver, dnsServer())
		cancel()

		if checks[0].Status == dnscheck.StatusPass {
			issueHostnameCertificate()
		}
	}

	domains, err := db.FindManyDomains(bson.M{})

	if err != nil {
		return
	}

	for _, domain := range domains {
		for _, certificate := range domainCertificates(domain) {
			if certificate.status.Status != database.CertificateStatusIssued {
				continue
			}

			expiresAt, err := certManager.Load(certificate.host)

			if err != nil || (certificate.status.ExpiresAt != nil && expiresAt.Equal(*certificate.status.ExpiresAt)) {
				continue
			}

			db.UpdateOne(database.CollectionDomains, bson.M{"_id": domain.ID}, bson.M{"$set": bson.M{certificate.field + ".expiresAt": expiresAt}})
		}
	}
}

// deleteDomain deletes a domain with its mailboxes, their email, its aliases, API keys, DKIM key and certificates
func deleteDomain(domain *database.DomainDocument) error {
	mailboxes, err := db.FindManyMailboxes(bson.M{"domainID": domain.ID})

	if err != nil {
		return err
	}

	for _, mailbox := range mailboxes {
		if err = deleteMailbox(mailbox); err != nil {
			return err
		}
	}

	aliases, err := db.FindManyAliases(bson.M{"domainID": domain.ID})

	if err != nil {
		return err
	}

	for _, alias := range aliases {
		if err = deleteAlias(alias); err != nil {
			return err
		}
	}

	if err = db.DeleteMany(database.CollectionAPIKeys, bson.M{"domainID": domain.ID}); err != nil {
		return err
	}

	if err = db.DeleteMany(database.CollectionDomainStats, bson.M{"domainID": domain.ID}); err != nil {
		return err
	}

	if err = db.DeleteMany(database.CollectionZones, bson.M{"domainID": domain.ID}); err != nil {
		return err
	}

	if _, err = db.DeleteOne(database.CollectionDomains, bson.M{"_id": domain.ID}); err != nil {
		return err
	}

	dkimKeys.Delete(domain.Name)

	for _, certificate := range domainCertificates(domain) {
		certManager.Forget(certificate.host)
	}

	if err = os.Remove(dkimKeyFile(domain.Name)); err != nil && !os.IsNotExist(err) {
		slog.Warn("Could not delete a DKIM key", slog.String("domain", domain.Name), slog.String("error", err.Error()))
	}

	return nil
}

// deleteMailbox deletes a mailbox with its email, filters and sessions, and stops any domain sending unknown addresses
// to it and any alias or mailbox sending email on to it
func deleteMailbox(mailbox *database.MailboxDocument) error {
	if err := mailStore.DeleteMailbox(mailbox.ID); err != nil {
		return err
	}

	if err := db.DeleteMany(database.CollectionFilters, bson.M{"mailboxID": mailbox.ID}); err != nil {
		return err
	}

	if err := forgetAddress(mailbox.Address); err != nil {
		return err
	}

	if err := db.DeleteMany(database.CollectionSessions, bson.M{"subjectID": mailbox.ID}); err != nil {
		return err
	}

	if err := db.UpdateMany(database.CollectionDomains, bson.M{"catchAllMailboxID": mailbox.ID}, bson.M{"$set": bson.M{"catchAllMailboxID": nil}}); err != nil {
		return err
	}

	_, err := db.DeleteOne(database.CollectionMailboxes, bson.M{"_id": mailbox.ID})

	return err
}

// deleteAlias deletes an alias, and stops any alias or mailbox sending email on to it
func deleteAlias(alias *database.AliasDocument) error {
	if err := forgetAddress(alias.Address); err != nil {
		return err
	}

	_, err := db.DeleteOne(database.CollectionAliases, bson.M{"_id": alias.ID})

	return err
}

// forgetAddress removes an address that is going away from the aliases and mailboxes sending email on to it
func forgetAddress(address string) error {
	if err := db.UpdateMany(database.CollectionAliases, bson.M{"destinations": address}, bson.M{"$pull": bson.M{"destinations": address}}); err != nil {
		return err
	}

	return db.UpdateMany(database.CollectionMailboxes, bson.M{"forwarding.addresses": address}, bson.M{"$pull": bson.M{"forwarding.addresses": address}})
}
