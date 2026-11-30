package main

import (
	"net/http"
	"strings"
	"time"

	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func handleGetUsers(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	users, err := db.FindManyUsers(bson.M{}, options.Find().SetSort(bson.D{{Key: "username", Value: 1}}))

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, users)
}

func handlePostUsers(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	var body setupAdmin

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	firstName, lastName := strings.TrimSpace(body.FirstName), strings.TrimSpace(body.LastName)

	if err := validateName(firstName, lastName); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	username := strings.ToLower(strings.TrimSpace(body.Username))

	if !usernamePattern.MatchString(username) {
		writeError(w, http.StatusBadRequest, "The username must be 3 to 32 letters, digits, dots, dashes or underscores")

		return
	}

	if err := validatePassword(body.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	existing, err := db.FindOneUser(bson.M{"username": username})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if existing != nil {
		writeError(w, http.StatusConflict, "An administrator with that username already exists")

		return
	}

	password, err := hashPassword(body.Password)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	now := time.Now()
	created := &database.UserDocument{
		ID:        database.NewID(),
		FirstName: firstName,
		LastName:  lastName,
		Username:  username,
		Password:  password,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err = db.InsertOne(database.CollectionUsers, created); err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusCreated, created)
}

// handlePatchUser changes an administrator's name
func handlePatchUser(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	target, err := db.FindOneUser(bson.M{"_id": r.PathValue("id")})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if target == nil {
		writeError(w, http.StatusNotFound, "That administrator does not exist")

		return
	}

	var body struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}

	if err = readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	target.FirstName, target.LastName = strings.TrimSpace(body.FirstName), strings.TrimSpace(body.LastName)
	target.UpdatedAt = time.Now()

	if err = validateName(target.FirstName, target.LastName); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	update := bson.M{"firstName": target.FirstName, "lastName": target.LastName, "updatedAt": target.UpdatedAt}

	if _, err = db.UpdateOne(database.CollectionUsers, bson.M{"_id": target.ID}, bson.M{"$set": update}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, target)
}

func handleDeleteUser(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	id := r.PathValue("id")

	if id == user.ID {
		writeError(w, http.StatusBadRequest, "You cannot delete your own account")

		return
	}

	deleted, err := db.DeleteOne(database.CollectionUsers, bson.M{"_id": id})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if !deleted {
		writeError(w, http.StatusNotFound, "That administrator does not exist")

		return
	}

	if err = db.DeleteMany(database.CollectionSessions, bson.M{"subjectID": id}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
