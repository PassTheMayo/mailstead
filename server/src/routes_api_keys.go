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
		Name string `json:"name"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	name := strings.TrimSpace(body.Name)

	if len(name) < 1 || len(name) > 64 {
		writeError(w, http.StatusBadRequest, "Give the key a name of up to 64 characters, such as the app that will use it")

		return
	}

	secret := "ms_" + RandomHexString(24)

	key := &database.APIKeyDocument{
		ID:        database.NewID(),
		DomainID:  domain.ID,
		Name:      name,
		KeyHash:   hashToken(secret),
		Prefix:    secret[:11],
		CreatedAt: time.Now(),
	}

	if err := db.InsertOne(database.CollectionAPIKeys, key); err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"api_key": key, "key": secret})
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
