package main

import (
	"net/http"
	"strings"
	"time"

	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func handleGetAPIKeys(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	keys, err := db.FindManyAPIKeys(bson.M{"domainID": domain.ID}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}))

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, keys)
}

func handlePostAPIKeys(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	var body struct {
		Name       string   `json:"name"`
		AllowedIPs []string `json:"allowed_ips"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	name, err := apiKeyName(body.Name)

	if err != nil {
		writeUserError(w, err)

		return
	}

	allowedIPs, err := normalizeAllowedIPs(body.AllowedIPs)

	if err != nil {
		writeUserError(w, err)

		return
	}

	secret := "ms_" + RandomHexString(24)

	key := &database.APIKeyDocument{
		ID:         database.NewID(),
		DomainID:   domain.ID,
		Name:       name,
		KeyHash:    hashToken(secret),
		Prefix:     secret[:11],
		AllowedIPs: allowedIPs,
		CreatedAt:  time.Now(),
	}

	if err := db.InsertOne(database.CollectionAPIKeys, key); err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"api_key": key, "key": secret})
}

// handlePatchAPIKey changes an API key's name and the addresses it may be used from; a missing field is left as it is
func handlePatchAPIKey(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	key, err := db.FindOneAPIKey(bson.M{"_id": r.PathValue("id")})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if key == nil {
		writeError(w, http.StatusNotFound, "That API key does not exist")

		return
	}

	var body struct {
		Name       *string   `json:"name"`
		AllowedIPs *[]string `json:"allowed_ips"`
	}

	if err = readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	update := bson.M{}

	if body.Name != nil {
		if key.Name, err = apiKeyName(*body.Name); err != nil {
			writeUserError(w, err)

			return
		}

		update["name"] = key.Name
	}

	if body.AllowedIPs != nil {
		if key.AllowedIPs, err = normalizeAllowedIPs(*body.AllowedIPs); err != nil {
			writeUserError(w, err)

			return
		}

		update["allowedIPs"] = key.AllowedIPs
	}

	if len(update) > 0 {
		if _, err = db.UpdateOne(database.CollectionAPIKeys, bson.M{"_id": key.ID}, bson.M{"$set": update}); err != nil {
			writeInternalServerError(w, err)

			return
		}
	}

	writeJSON(w, http.StatusOK, key)
}

func handleDeleteAPIKey(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	deleted, err := db.DeleteOne(database.CollectionAPIKeys, bson.M{"_id": r.PathValue("id")})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if !deleted {
		writeError(w, http.StatusNotFound, "That API key does not exist")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// apiKeyName checks the name of an API key, returning it trimmed
func apiKeyName(value string) (string, error) {
	name := strings.TrimSpace(value)

	if len(name) < 1 || len(name) > 64 {
		return "", userError("Give the key a name of up to 64 characters, such as the app that will use it")
	}

	return name, nil
}
