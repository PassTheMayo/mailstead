package main

import (
	"net/http"
	"slices"
	"time"

	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func handleGetQueue(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	filter := bson.M{}

	switch status := r.URL.Query().Get("status"); status {
	case database.QueueStatusQueued:
		filter["status"] = bson.M{"$in": bson.A{database.QueueStatusQueued, database.QueueStatusSending}}
	case database.QueueStatusSent, database.QueueStatusFailed:
		filter["status"] = status
	}

	page := pageNumber(r)

	total, err := db.Count(database.CollectionQueue, filter)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	items, err := db.FindManyQueueItems(filter, options.Find().
		SetSort(bson.D{{Key: "createdAt", Value: -1}}).
		SetSkip((page-1)*pageSize).
		SetLimit(pageSize))

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, Page[*database.QueueDocument]{Items: items, Total: total, Page: page, PageSize: pageSize})
}

// findQueueItem looks up the queue item of a request's {id}, responding with an error when there is none
func findQueueItem(w http.ResponseWriter, r *http.Request) *database.QueueDocument {
	item, err := db.FindOneQueueItem(bson.M{"_id": r.PathValue("id")})

	if err != nil {
		writeInternalServerError(w, err)

		return nil
	}

	if item == nil {
		writeError(w, http.StatusNotFound, "That email is no longer in the queue")

		return nil
	}

	return item
}

func handlePostQueueRetry(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	item := findQueueItem(w, r)

	if item == nil {
		return
	}

	if !slices.Contains([]string{database.QueueStatusQueued, database.QueueStatusFailed}, item.Status) {
		writeError(w, http.StatusBadRequest, "Only waiting or failed emails can be tried again")

		return
	}

	// Retrying starts the email's give-up period over, so it gets the same days of attempts as a new one
	now := time.Now()

	_, err := db.UpdateOne(database.CollectionQueue, bson.M{"_id": item.ID}, bson.M{"$set": bson.M{
		"status":        database.QueueStatusQueued,
		"attempts":      0,
		"nextAttemptAt": now,
		"createdAt":     now,
		"updatedAt":     now,
	}})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	wakeQueue()

	w.WriteHeader(http.StatusNoContent)
}

func handleDeleteQueueItem(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	item := findQueueItem(w, r)

	if item == nil {
		return
	}

	if item.Status == database.QueueStatusSending {
		writeError(w, http.StatusConflict, "The email is being sent right now. Try again in a moment.")

		return
	}

	if _, err := db.DeleteOne(database.CollectionQueue, bson.M{"_id": item.ID}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	if remaining, err := db.Count(database.CollectionQueue, bson.M{"dataID": item.DataID}); err == nil && remaining < 1 {
		db.DeleteData(item.DataID)
	}

	w.WriteHeader(http.StatusNoContent)
}
