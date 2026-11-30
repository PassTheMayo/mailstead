package main

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

func handlePostLogin(w http.ResponseWriter, r *http.Request) {
	if !ready.Load() {
		writeError(w, http.StatusServiceUnavailable, "Mailstead has not been set up yet")

		return
	}

	if !sameOrigin(r) {
		writeError(w, http.StatusForbidden, "Requests from other websites are not allowed")

		return
	}

	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	var (
		kind, subjectID string
		err             error
	)

	// Administrators sign in with a username, and mailboxes with their email address
	if strings.Contains(body.Username, "@") {
		var mailbox *database.MailboxDocument

		if mailbox, err = authenticateMailbox(clientIP(r), body.Username, body.Password); err == nil {
			kind, subjectID = database.SessionKindMailbox, mailbox.ID
		}
	} else {
		var user *database.UserDocument

		if user, err = authenticateUser(clientIP(r), body.Username, body.Password); err == nil {
			kind, subjectID = database.SessionKindUser, user.ID
		}
	}

	switch {
	case errors.Is(err, errTooManyAttempts):
		writeError(w, http.StatusTooManyRequests, "Too many failed sign-ins. Try again in 15 minutes.")

		return
	case errors.Is(err, errInvalidCredential):
		writeError(w, http.StatusUnauthorized, "The username or password is not right")

		return
	case err != nil:
		writeInternalServerError(w, err)

		return
	}

	if err = startSession(w, r, kind, subjectID); err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"kind": kind})
}

func handlePostLogout(w http.ResponseWriter, r *http.Request) {
	if !ready.Load() {
		w.WriteHeader(http.StatusNoContent)

		return
	}

	if err := endSession(w, r); err != nil {
		writeInternalServerError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleGetMe returns who is signed in, or null when nobody is, which the web interface checks on every page
func handleGetMe(w http.ResponseWriter, r *http.Request) {
	if !ready.Load() {
		writeJSON(w, http.StatusOK, nil)

		return
	}

	session, err := getSession(r)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if session == nil {
		writeJSON(w, http.StatusOK, nil)

		return
	}

	if session.User != nil {
		writeJSON(w, http.StatusOK, map[string]any{"kind": database.SessionKindUser, "user": session.User})

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"kind": database.SessionKindMailbox, "mailbox": session.Mailbox})
}

// handlePostPassword changes the password of whoever is signed in, after checking their current one. Their other
// sessions are signed out.
func handlePostPassword(w http.ResponseWriter, r *http.Request, session *Session) {
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	collection, id, hash := database.CollectionUsers, "", ""

	if session.User != nil {
		id, hash = session.User.ID, session.User.Password
	} else {
		collection, id, hash = database.CollectionMailboxes, session.Mailbox.ID, session.Mailbox.Password
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.CurrentPassword)) != nil {
		writeError(w, http.StatusBadRequest, "Your current password is not right")

		return
	}

	if err := validatePassword(body.NewPassword); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	password, err := hashPassword(body.NewPassword)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if _, err = db.UpdateOne(collection, bson.M{"_id": id}, bson.M{"$set": bson.M{"password": password, "updatedAt": time.Now()}}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	cookie, _ := r.Cookie(sessionCookie)

	if err = db.DeleteMany(database.CollectionSessions, bson.M{"subjectID": id, "_id": bson.M{"$ne": hashToken(cookie.Value)}}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
