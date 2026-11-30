package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// maxDestinations is how many addresses an alias, or a mailbox's forwarding, can send email on to
const maxDestinations = 50

func handleGetAliases(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	aliases, err := db.FindManyAliases(bson.M{"domainID": domain.ID}, options.Find().SetSort(bson.D{{Key: "address", Value: 1}}))

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, aliases)
}

func handlePostAliases(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	var body struct {
		LocalPart    string   `json:"local_part"`
		Destinations []string `json:"destinations"`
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

	destinations, err := normalizeDestinations(body.Destinations, address)

	if err != nil {
		writeUserError(w, err)

		return
	}

	if len(destinations) < 1 {
		writeError(w, http.StatusBadRequest, "Add at least one address to send email on to")

		return
	}

	now := time.Now()

	alias := &database.AliasDocument{
		ID:           database.NewID(),
		DomainID:     domain.ID,
		Address:      address,
		Destinations: destinations,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err = db.InsertOne(database.CollectionAliases, alias); err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusCreated, alias)
}

// handlePatchAlias changes where an alias sends email on to
func handlePatchAlias(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	alias, err := db.FindOneAlias(bson.M{"_id": r.PathValue("id")})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if alias == nil {
		writeError(w, http.StatusNotFound, "That alias does not exist")

		return
	}

	var body struct {
		Destinations []string `json:"destinations"`
	}

	if err = readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	destinations, err := normalizeDestinations(body.Destinations, alias.Address)

	if err != nil {
		writeUserError(w, err)

		return
	}

	if len(destinations) < 1 {
		writeError(w, http.StatusBadRequest, "Add at least one address to send email on to")

		return
	}

	alias.Destinations, alias.UpdatedAt = destinations, time.Now()

	if _, err = db.UpdateOne(database.CollectionAliases, bson.M{"_id": alias.ID}, bson.M{"$set": bson.M{"destinations": alias.Destinations, "updatedAt": alias.UpdatedAt}}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, alias)
}

func handleDeleteAlias(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	alias, err := db.FindOneAlias(bson.M{"_id": r.PathValue("id")})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if alias == nil {
		writeError(w, http.StatusNotFound, "That alias does not exist")

		return
	}

	if err = deleteAlias(alias); err != nil {
		writeInternalServerError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// addressTaken reports whether an address already belongs to a mailbox or an alias
func addressTaken(address string) (bool, error) {
	mailbox, err := db.FindOneMailbox(bson.M{"address": address})

	if err != nil || mailbox != nil {
		return mailbox != nil, err
	}

	alias, err := db.FindOneAlias(bson.M{"address": address})

	return alias != nil, err
}

// normalizeDestinations checks and normalizes the addresses an alias or a mailbox's forwarding sends email on to: valid
// addresses other than its own, without repeats, and on this server's domains only ones that exist
func normalizeDestinations(values []string, self string) ([]string, error) {
	result := make([]string, 0, len(values))
	seen := make(map[string]bool)

	for _, value := range values {
		if len(strings.TrimSpace(value)) < 1 {
			continue
		}

		address, err := NormalizeAddress(value)

		if err != nil {
			return nil, userError(strings.TrimSpace(value) + " is not a valid email address")
		}

		if address == self {
			return nil, userError("Email cannot be sent on to the address it came to")
		}

		if seen[address] {
			continue
		}

		seen[address] = true

		domain, err := db.FindOneDomain(bson.M{"name": DomainOf(address)})

		if err != nil {
			return nil, err
		}

		if domain != nil {
			taken, err := addressTaken(address)

			if err != nil {
				return nil, err
			}

			if !taken {
				return nil, userError(address + " does not exist on this server. Create its mailbox or alias first.")
			}
		}

		result = append(result, address)
	}

	if len(result) > maxDestinations {
		return nil, userError(fmt.Sprintf("Email can be sent on to at most %d addresses", maxDestinations))
	}

	return result, nil
}
