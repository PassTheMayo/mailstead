package main

import (
	"net/http"
	"time"

	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// statsDays is how many days of email counts the overview charts
const statsDays = 14

// attentionItem is something on the overview that needs the administrator's attention
type attentionItem struct {
	Kind     string `json:"kind"`
	DomainID string `json:"domain_id,omitempty"`
	Name     string `json:"name"`
	Detail   string `json:"detail,omitempty"`
}

func handleGetOverview(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	counts := map[string]int64{}

	queries := []struct {
		key        string
		collection string
		filter     bson.M
	}{
		{"domains", database.CollectionDomains, bson.M{}},
		{"verified_domains", database.CollectionDomains, bson.M{"verifiedAt": bson.M{"$ne": nil}}},
		{"mailboxes", database.CollectionMailboxes, bson.M{}},
		{"queued", database.CollectionQueue, bson.M{"status": bson.M{"$in": bson.A{database.QueueStatusQueued, database.QueueStatusSending}}}},
		{"failed", database.CollectionQueue, bson.M{"status": database.QueueStatusFailed}},
	}

	for _, query := range queries {
		count, err := db.Count(query.collection, query.filter)

		if err != nil {
			writeInternalServerError(w, err)

			return
		}

		counts[query.key] = count
	}

	var storage []struct {
		Size int64 `bson:"size"`
	}

	if err := db.Aggregate(database.CollectionMessages, bson.A{bson.M{"$group": bson.M{"_id": nil, "size": bson.M{"$sum": "$size"}}}}, &storage); err != nil {
		writeInternalServerError(w, err)

		return
	}

	if len(storage) > 0 {
		counts["storage"] = storage[0].Size
	}

	unread, err := mailStore.UnreadInboxes()

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	counts["unread"] = 0

	for _, count := range unread {
		counts["unread"] += count
	}

	stats, err := recentStats()

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	attention, err := attentionItems()

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	events, err := db.FindManyEvents(bson.M{}, options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}}).SetLimit(8))

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"counts":    counts,
		"stats":     stats,
		"attention": attention,
		"events":    events,
		"hostname":  currentConfig().Hostname,
	})
}

// recentStats returns the email counts of the last statsDays days, oldest first, with days without email as zeros
func recentStats() ([]database.StatsDocument, error) {
	documents, err := db.FindManyStats(bson.M{"_id": bson.M{"$gte": firstStatsDay()}})

	if err != nil {
		return nil, err
	}

	byDay := make(map[string]database.StatsDocument, len(documents))

	for _, document := range documents {
		byDay[document.ID] = *document
	}

	return fillStatsDays(byDay), nil
}

// recentDomainStats returns a domain's email counts of the last statsDays days, like recentStats
func recentDomainStats(domainID string) ([]database.StatsDocument, error) {
	documents, err := db.FindManyDomainStats(bson.M{"domainID": domainID, "date": bson.M{"$gte": firstStatsDay()}})

	if err != nil {
		return nil, err
	}

	byDay := make(map[string]database.StatsDocument, len(documents))

	for _, document := range documents {
		byDay[document.Date] = database.StatsDocument{
			ID:       document.Date,
			Received: document.Received,
			Sent:     document.Sent,
			Rejected: document.Rejected,
			Bounced:  document.Bounced,
		}
	}

	return fillStatsDays(byDay), nil
}

// firstStatsDay is the first of the last statsDays days, as YYYY-MM-DD in UTC
func firstStatsDay() string {
	return time.Now().UTC().AddDate(0, 0, -(statsDays - 1)).Format(time.DateOnly)
}

// fillStatsDays lists the counts of the last statsDays days from byDay, oldest first, with zeros for days without email
func fillStatsDays(byDay map[string]database.StatsDocument) []database.StatsDocument {
	today := time.Now().UTC()
	result := make([]database.StatsDocument, statsDays)

	for i := range result {
		day := today.AddDate(0, 0, i-(statsDays-1)).Format(time.DateOnly)

		if document, ok := byDay[day]; ok {
			result[i] = document
		} else {
			result[i] = database.StatsDocument{ID: day}
		}
	}

	return result
}

// attentionItems lists what is not set up or not working: domains still being set up, certificates that could not be
// had, and services that could not start
func attentionItems() ([]attentionItem, error) {
	items := []attentionItem{}

	domains, err := db.FindManyDomains(bson.M{}, options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))

	if err != nil {
		return nil, err
	}

	for _, domain := range domains {
		if domain.VerifiedAt == nil {
			items = append(items, attentionItem{Kind: "domain_unverified", DomainID: domain.ID, Name: domain.Name})

			continue
		}

		for _, certificate := range domainCertificates(domain) {
			if certificate.status.Status == database.CertificateStatusFailed {
				items = append(items, attentionItem{Kind: "certificate_failed", DomainID: domain.ID, Name: certificate.host, Detail: certificate.status.Error})
			}
		}
	}

	for _, service := range services.list() {
		if len(service.Error) > 0 {
			items = append(items, attentionItem{Kind: "service_failed", Name: service.Name, Detail: service.Error})
		}
	}

	return items, nil
}
