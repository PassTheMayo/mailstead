package main

import (
	"net/http"
	"strings"
	"time"

	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// mailboxResponse is a mailbox with how much email it holds
type mailboxResponse struct {
	*database.MailboxDocument
	Messages int64 `json:"messages" bson:"-"`
	Size     int64 `json:"size" bson:"-"`
}

func handleGetMailboxes(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	mailboxes, err := db.FindManyMailboxes(bson.M{"domainID": domain.ID}, options.Find().SetSort(bson.D{{Key: "address", Value: 1}}))

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	ids := make([]string, len(mailboxes))

	for i, mailbox := range mailboxes {
		ids[i] = mailbox.ID
	}

	var usage []struct {
		MailboxID string `bson:"_id"`
		Messages  int64  `bson:"messages"`
		Size      int64  `bson:"size"`
	}

	err = db.Aggregate(database.CollectionMessages, bson.A{
		bson.M{"$match": bson.M{"mailboxID": bson.M{"$in": ids}}},
		bson.M{"$group": bson.M{"_id": "$mailboxID", "messages": bson.M{"$sum": 1}, "size": bson.M{"$sum": "$size"}}},
	}, &usage)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	result := make([]*mailboxResponse, len(mailboxes))

	for i, mailbox := range mailboxes {
		result[i] = &mailboxResponse{MailboxDocument: mailbox}

		for _, entry := range usage {
			if entry.MailboxID == mailbox.ID {
				result[i].Messages = entry.Messages
				result[i].Size = entry.Size
			}
		}
	}

	writeJSON(w, http.StatusOK, result)
}

func handlePostMailboxes(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	var body struct {
		LocalPart string `json:"local_part"`
		Name      string `json:"name"`
		Password  string `json:"password"`
		ZoneID    string `json:"zone_id"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	localPart := strings.ToLower(strings.TrimSpace(body.LocalPart))

	if len(localPart) > 64 || !localPartPattern.MatchString(localPart) {
		writeError(w, http.StatusBadRequest, "The address can use letters, digits and . _ - +, and cannot start or end with a dot")

		return
	}

	if err := validatePassword(body.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	zoneID, found, err := mailboxZoneID(domain.ID, body.ZoneID)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if !found {
		writeError(w, http.StatusBadRequest, "That zone does not exist")

		return
	}

	address := localPart + "@" + domain.Name

	taken, err := addressTaken(address)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if taken {
		writeError(w, http.StatusConflict, address+" already exists")

		return
	}

	password, err := hashPassword(body.Password)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	now := time.Now()

	mailbox := &database.MailboxDocument{
		ID:        database.NewID(),
		DomainID:  domain.ID,
		Address:   address,
		Name:      strings.TrimSpace(body.Name),
		Password:  password,
		ZoneID:    zoneID,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err = db.InsertOne(database.CollectionMailboxes, mailbox); err != nil {
		writeInternalServerError(w, err)

		return
	}

	if err = mailStore.CreateDefaultFolders(mailbox.ID); err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusCreated, &mailboxResponse{MailboxDocument: mailbox})
}

func handlePatchMailbox(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	mailbox, err := db.FindOneMailbox(bson.M{"_id": r.PathValue("id")})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if mailbox == nil {
		writeError(w, http.StatusNotFound, "That mailbox does not exist")

		return
	}

	// A missing field is left as it is; an empty zone_id sends from the server's own addresses, forwarding without
	// addresses turns forwarding off, and empty smtp_allowed_ips allow SMTP sign-ins from any address
	var body struct {
		Name       *string `json:"name"`
		Password   *string `json:"password"`
		ZoneID     *string `json:"zone_id"`
		Forwarding *struct {
			Addresses []string `json:"addresses"`
			KeepCopy  bool     `json:"keep_copy"`
		} `json:"forwarding"`
		SMTPAllowedIPs *[]string `json:"smtp_allowed_ips"`
	}

	if err = readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	update := bson.M{"updatedAt": time.Now()}

	if body.Name != nil {
		update["name"] = strings.TrimSpace(*body.Name)
	}

	if body.ZoneID != nil {
		zoneID, found, err := mailboxZoneID(mailbox.DomainID, *body.ZoneID)

		if err != nil {
			writeInternalServerError(w, err)

			return
		}

		if !found {
			writeError(w, http.StatusBadRequest, "That zone does not exist")

			return
		}

		update["zoneID"] = zoneID
		mailbox.ZoneID = zoneID
	}

	if body.Forwarding != nil {
		addresses, err := normalizeDestinations(body.Forwarding.Addresses, mailbox.Address)

		if err != nil {
			writeUserError(w, err)

			return
		}

		mailbox.Forwarding = nil

		if len(addresses) > 0 {
			mailbox.Forwarding = &database.Forwarding{Addresses: addresses, KeepCopy: body.Forwarding.KeepCopy}
		}

		update["forwarding"] = mailbox.Forwarding
	}

	if body.SMTPAllowedIPs != nil {
		if mailbox.SMTPAllowedIPs, err = normalizeAllowedIPs(*body.SMTPAllowedIPs); err != nil {
			writeUserError(w, err)

			return
		}

		update["smtpAllowedIPs"] = mailbox.SMTPAllowedIPs
	}

	if body.Password != nil {
		if err = validatePassword(*body.Password); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())

			return
		}

		if update["password"], err = hashPassword(*body.Password); err != nil {
			writeInternalServerError(w, err)

			return
		}

		// A new password signs the mailbox out of webmail everywhere
		if err = db.DeleteMany(database.CollectionSessions, bson.M{"subjectID": mailbox.ID}); err != nil {
			writeInternalServerError(w, err)

			return
		}
	}

	if _, err = db.UpdateOne(database.CollectionMailboxes, bson.M{"_id": mailbox.ID}, bson.M{"$set": update}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	// The mailbox's email not yet delivered, including failed email that may be tried again, leaves from its new zone
	// too. Queued email is matched by its sender, which is the mailbox's address for everything the mailbox sends.
	if body.ZoneID != nil {
		filter := bson.M{
			"from":   mailbox.Address,
			"status": bson.M{"$in": bson.A{database.QueueStatusQueued, database.QueueStatusSending, database.QueueStatusFailed}},
		}

		if err = db.UpdateMany(database.CollectionQueue, filter, bson.M{"$set": bson.M{"zoneID": mailbox.ZoneID}}); err != nil {
			writeInternalServerError(w, err)

			return
		}
	}

	if body.Name != nil {
		mailbox.Name = strings.TrimSpace(*body.Name)
	}

	writeJSON(w, http.StatusOK, &mailboxResponse{MailboxDocument: mailbox})
}

func handleDeleteMailbox(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	mailbox, err := db.FindOneMailbox(bson.M{"_id": r.PathValue("id")})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if mailbox == nil {
		writeError(w, http.StatusNotFound, "That mailbox does not exist")

		return
	}

	if err = deleteMailbox(mailbox); err != nil {
		writeInternalServerError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
