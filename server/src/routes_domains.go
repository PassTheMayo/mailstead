package main

import (
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"main/src/database"
	"main/src/dnscheck"
	"main/src/message"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// domainResponse is a domain with what the web interface shows about it
type domainResponse struct {
	*database.DomainDocument
	MailHost     string            `json:"mail_host"`
	Records      []dnscheck.Record `json:"records,omitempty"`
	MailboxCount int64             `json:"mailbox_count"`
}

func newDomainResponse(domain *database.DomainDocument, withRecords bool) (*domainResponse, error) {
	count, err := db.Count(database.CollectionMailboxes, bson.M{"domainID": domain.ID})

	if err != nil {
		return nil, err
	}

	response := &domainResponse{DomainDocument: domain, MailHost: dnscheck.MailHost(domain.Name), MailboxCount: count}

	if withRecords {
		zones, err := db.FindManyZones(bson.M{"domainID": domain.ID})

		if err != nil {
			return nil, err
		}

		response.Records = dnscheck.Expected(dnsServer(), domain, zones)
	}

	return response, nil
}

// findDomain looks up the domain of a request's {id}, responding with an error when there is none
func findDomain(w http.ResponseWriter, r *http.Request) *database.DomainDocument {
	domain, err := db.FindOneDomain(bson.M{"_id": r.PathValue("id")})

	if err != nil {
		writeInternalServerError(w, err)

		return nil
	}

	if domain == nil {
		writeError(w, http.StatusNotFound, "That domain does not exist")

		return nil
	}

	return domain
}

func handleGetDomains(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domains, err := db.FindManyDomains(bson.M{}, options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	result := make([]*domainResponse, 0, len(domains))

	for _, domain := range domains {
		response, err := newDomainResponse(domain, false)

		if err != nil {
			writeInternalServerError(w, err)

			return
		}

		result = append(result, response)
	}

	writeJSON(w, http.StatusOK, result)
}

// handleGetDomainOverview returns how a domain's email is doing: its email counts of the last statsDays days, the
// storage its mailboxes use and its latest mail log entries
func handleGetDomainOverview(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	stats, err := recentDomainStats(domain.ID)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	mailboxes, err := db.FindManyMailboxes(bson.M{"domainID": domain.ID})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	mailboxIDs := make(bson.A, 0, len(mailboxes))

	for _, mailbox := range mailboxes {
		mailboxIDs = append(mailboxIDs, mailbox.ID)
	}

	var storage []struct {
		Size int64 `bson:"size"`
	}

	err = db.Aggregate(database.CollectionMessages, bson.A{
		bson.M{"$match": bson.M{"mailboxID": bson.M{"$in": mailboxIDs}}},
		bson.M{"$group": bson.M{"_id": nil, "size": bson.M{"$sum": "$size"}}},
	}, &storage)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	// The mail log does not record domains, so its entries are matched by address: email to the domain's addresses and
	// email from them
	pattern := "@" + regexp.QuoteMeta(domain.Name) + "$"

	events, err := db.FindManyEvents(
		bson.M{"$or": bson.A{
			bson.M{"direction": database.EventDirectionInbound, "to": bson.M{"$regex": pattern, "$options": "i"}},
			bson.M{"direction": database.EventDirectionOutbound, "from": bson.M{"$regex": pattern, "$options": "i"}},
		}},
		options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}}).SetLimit(8),
	)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	response := map[string]any{"stats": stats, "storage": int64(0), "events": events}

	if len(storage) > 0 {
		response["storage"] = storage[0].Size
	}

	writeJSON(w, http.StatusOK, response)
}

func handlePostDomains(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	var body struct {
		Name string `json:"name"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	name, err := NormalizeDomain(body.Name)

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	existing, err := db.FindOneDomain(bson.M{"name": name})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if existing != nil {
		writeError(w, http.StatusConflict, name+" has already been added")

		return
	}

	publicKey, err := message.GenerateDKIMKey(dkimKeyFile(name))

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	now := time.Now()

	domain := &database.DomainDocument{
		ID:            database.NewID(),
		Name:          name,
		DKIMSelector:  currentConfig().DKIMSelector,
		DKIMPublicKey: publicKey,
		Certificate:   database.CertificateStatus{Status: database.CertificateStatusNone},
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err = db.InsertOne(database.CollectionDomains, domain); err != nil {
		writeInternalServerError(w, err)

		return
	}

	// The records may already be in place, such as when moving from another server. The check changes the domain it is
	// given, so it gets a copy of the one this response is made from.
	checked := *domain

	go func() {
		if _, err := verifyDomain(&checked); err != nil {
			slog.Error("Could not check a domain's DNS records", slog.String("domain", checked.Name), slog.String("error", err.Error()))
		}
	}()

	response, err := newDomainResponse(domain, true)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusCreated, response)
}

func handleGetDomain(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	response, err := newDomainResponse(domain, true)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, response)
}

func handlePatchDomain(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	var body struct {
		CatchAllMailboxID *string `json:"catch_all_mailbox_id"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if body.CatchAllMailboxID != nil {
		mailbox, err := db.FindOneMailbox(bson.M{"_id": *body.CatchAllMailboxID})

		if err != nil {
			writeInternalServerError(w, err)

			return
		}

		if mailbox == nil {
			writeError(w, http.StatusBadRequest, "That mailbox does not exist")

			return
		}
	}

	domain.CatchAllMailboxID = body.CatchAllMailboxID
	domain.UpdatedAt = time.Now()

	if _, err := db.UpdateOne(database.CollectionDomains, bson.M{"_id": domain.ID}, bson.M{"$set": bson.M{"catchAllMailboxID": domain.CatchAllMailboxID, "updatedAt": domain.UpdatedAt}}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	response, err := newDomainResponse(domain, true)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, response)
}

func handleDeleteDomain(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	if err := deleteDomain(domain); err != nil {
		writeInternalServerError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handlePostDomainVerify(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	domain, err := verifyDomain(domain)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	response, err := newDomainResponse(domain, true)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, response)
}

func handlePostDomainCertificate(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	if domain.VerifiedAt == nil {
		writeError(w, http.StatusBadRequest, "Verify the domain's DNS records first, so the certificate authority can reach "+dnscheck.MailHost(domain.Name))

		return
	}

	if domain.Certificate.Status != database.CertificateStatusPending {
		domain.Certificate = mailHostCertificate(domain).issue(domain.ID)
	}

	response, err := newDomainResponse(domain, true)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, response)
}
