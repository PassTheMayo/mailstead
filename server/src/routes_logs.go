package main

import (
	"net/http"
	"regexp"

	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func handleGetLogs(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	filter := bson.M{}
	query := r.URL.Query()

	switch direction := query.Get("direction"); direction {
	case database.EventDirectionInbound, database.EventDirectionOutbound:
		filter["direction"] = direction
	}

	if search := query.Get("search"); len(search) > 0 {
		pattern := bson.M{"$regex": regexp.QuoteMeta(search), "$options": "i"}
		filter["$or"] = bson.A{bson.M{"from": pattern}, bson.M{"to": pattern}, bson.M{"subject": pattern}}
	}

	page := pageNumber(r)

	total, err := db.Count(database.CollectionEvents, filter)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	events, err := db.FindManyEvents(filter, options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetSkip((page-1)*pageSize).
		SetLimit(pageSize))

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, Page[*database.EventDocument]{Items: events, Total: total, Page: page, PageSize: pageSize})
}
