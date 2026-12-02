package main

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	// maxFilters is how many filters a mailbox can have
	maxFilters = 100

	// maxFilterEntries is how many domains, or pieces of text, one of a filter's conditions can list
	maxFilterEntries = 50

	// maxFilterTextLength is the most characters a piece of text a filter looks for can have
	maxFilterTextLength = 200
)

// filterFields are a filter's settings as a request gives them
type filterFields struct {
	Name       string                    `json:"name"`
	Conditions database.FilterConditions `json:"conditions"`
	Actions    database.FilterActions    `json:"actions"`
}

// findMailboxFilter looks up a filter of a mailbox by ID, responding with an error when there is none
func findMailboxFilter(w http.ResponseWriter, mailbox *database.MailboxDocument, filterID string) *database.FilterDocument {
	filter, err := db.FindOneFilter(bson.M{"_id": filterID, "mailboxID": mailbox.ID})

	if err != nil {
		writeInternalServerError(w, err)

		return nil
	}

	if filter == nil {
		writeError(w, http.StatusNotFound, "That filter does not exist")

		return nil
	}

	return filter
}

// validateFilter checks and normalizes a mailbox's filter settings, returning a userError for whoever made the request
func validateFilter(mailbox *database.MailboxDocument, fields *filterFields) error {
	fields.Name = strings.TrimSpace(fields.Name)

	if len(fields.Name) < 1 || utf8.RuneCountInString(fields.Name) > 50 {
		return userError("Give the filter a name of up to 50 characters, such as Newsletters")
	}

	var err error

	conditions := &fields.Conditions

	// Each kind of condition lists the entries an email has to match one of, and those it has to match none of, which
	// are checked alike
	for _, entries := range []*[]string{&conditions.Domains, &conditions.NotDomains} {
		if *entries, err = normalizeFilterDomains(*entries); err != nil {
			return err
		}
	}

	for _, entries := range []*[]string{&conditions.IPs, &conditions.NotIPs} {
		if *entries, err = normalizeAllowedIPs(*entries); err != nil {
			return err
		}
	}

	for _, entries := range []*[]string{&conditions.Subject, &conditions.NotSubject} {
		if *entries, err = normalizeFilterTexts(*entries, "subject"); err != nil {
			return err
		}
	}

	for _, entries := range []*[]string{&conditions.Content, &conditions.NotContent} {
		if *entries, err = normalizeFilterTexts(*entries, "body"); err != nil {
			return err
		}
	}

	if !hasConditions(conditions) {
		return userError("Add at least one condition, on the domain or IP address the email comes from, or the text of its subject or body")
	}

	actions := &fields.Actions

	// A rejected email is not stored, and no filter after the one rejecting it runs, so nothing else applies to it
	if actions.Reject {
		*actions = database.FilterActions{Reject: true}

		return nil
	}

	if actions.FolderID != nil && len(*actions.FolderID) < 1 {
		actions.FolderID = nil
	}

	if actions.FolderID != nil {
		folder, err := db.FindOneFolder(bson.M{"_id": *actions.FolderID, "mailboxID": mailbox.ID})

		if err != nil {
			return err
		}

		if folder == nil {
			return userError("The folder to move email to does not exist. Choose another one.")
		}
	}

	if actions.FolderID == nil && !actions.MarkRead && !actions.Stop {
		return userError("Choose what the filter does: move the email to a folder, mark it as read, stop processing more filters, or reject it")
	}

	return nil
}

// normalizeFilterDomains checks the domains a filter matches email from, or not from, returning them in their ASCII form
// without blanks or repeats, or a userError naming the first that is not a domain name
func normalizeFilterDomains(values []string) ([]string, error) {
	result := make([]string, 0, len(values))

	for _, value := range values {
		value = strings.TrimSpace(value)

		if len(value) < 1 {
			continue
		}

		domain, err := NormalizeDomain(value)

		if err != nil {
			return nil, userError(value + " is not a domain name. Enter domains such as example.com, which match its subdomains too.")
		}

		if !slices.Contains(result, domain) {
			result = append(result, domain)
		}
	}

	if len(result) > maxFilterEntries {
		return nil, userError(fmt.Sprintf("Use at most %d domains", maxFilterEntries))
	}

	return result, nil
}

// normalizeFilterTexts checks the pieces of text a filter looks for in an email's subject or body (part), returning each
// with single spaces between its words, without blanks or repeats in any case
func normalizeFilterTexts(values []string, part string) ([]string, error) {
	result := make([]string, 0, len(values))

	for _, value := range values {
		value = strings.Join(strings.Fields(value), " ")

		if len(value) < 1 {
			continue
		}

		if utf8.RuneCountInString(value) > maxFilterTextLength {
			return nil, userError(fmt.Sprintf("Text to look for in the %s can be at most %d characters long", part, maxFilterTextLength))
		}

		if !slices.ContainsFunc(result, func(existing string) bool { return strings.EqualFold(existing, value) }) {
			result = append(result, value)
		}
	}

	if len(result) > maxFilterEntries {
		return nil, userError(fmt.Sprintf("Look for at most %d pieces of text in the %s", maxFilterEntries, part))
	}

	return result, nil
}

// handleGetFilters lists a mailbox's filters in the order they run
func handleGetFilters(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	filters, err := findFilters(mailbox.ID)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, filters)
}

// handlePostFilters adds a filter to a mailbox, running after its others
func handlePostFilters(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	var fields filterFields

	if err := readJSON(r, &fields); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if err := validateFilter(mailbox, &fields); err != nil {
		writeUserError(w, err)

		return
	}

	filters, err := findFilters(mailbox.ID)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if len(filters) >= maxFilters {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("A mailbox can have at most %d filters", maxFilters))

		return
	}

	position := 0

	if len(filters) > 0 {
		position = filters[len(filters)-1].Position + 1
	}

	now := time.Now()

	filter := &database.FilterDocument{
		ID:         database.NewID(),
		MailboxID:  mailbox.ID,
		Name:       fields.Name,
		Position:   position,
		Conditions: fields.Conditions,
		Actions:    fields.Actions,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err = db.InsertOne(database.CollectionFilters, filter); err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusCreated, filter)
}

// handlePatchFilter changes all of a filter's settings at once
func handlePatchFilter(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	filter := findMailboxFilter(w, mailbox, r.PathValue("filter"))

	if filter == nil {
		return
	}

	var fields filterFields

	if err := readJSON(r, &fields); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if err := validateFilter(mailbox, &fields); err != nil {
		writeUserError(w, err)

		return
	}

	filter.Name, filter.Conditions, filter.Actions, filter.UpdatedAt = fields.Name, fields.Conditions, fields.Actions, time.Now()

	update := bson.M{"name": filter.Name, "conditions": filter.Conditions, "actions": filter.Actions, "updatedAt": filter.UpdatedAt}

	if _, err := db.UpdateOne(database.CollectionFilters, bson.M{"_id": filter.ID}, bson.M{"$set": update}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, filter)
}

func handleDeleteFilter(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	filter := findMailboxFilter(w, mailbox, r.PathValue("filter"))

	if filter == nil {
		return
	}

	if _, err := db.DeleteOne(database.CollectionFilters, bson.M{"_id": filter.ID}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handlePostFiltersOrder puts a mailbox's filters in a new order, given as the IDs of all of them in the order they are
// to run
func handlePostFiltersOrder(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	var body struct {
		IDs []string `json:"ids"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	filters, err := findFilters(mailbox.ID)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	positions := make(map[string]int, len(filters))

	for _, filter := range filters {
		positions[filter.ID] = filter.Position
	}

	// The order must name every filter once, so a filter added or deleted since it was read cannot be lost or left in
	// the wrong place
	ordered := make(map[string]bool, len(body.IDs))

	for _, id := range body.IDs {
		if _, ok := positions[id]; !ok || ordered[id] {
			break
		}

		ordered[id] = true
	}

	if len(ordered) != len(body.IDs) || len(ordered) != len(filters) {
		writeError(w, http.StatusConflict, "The filters were changed somewhere else. Reload them and try again.")

		return
	}

	for position, id := range body.IDs {
		if positions[id] == position {
			continue
		}

		if _, err = db.UpdateOne(database.CollectionFilters, bson.M{"_id": id}, bson.M{"$set": bson.M{"position": position}}); err != nil {
			writeInternalServerError(w, err)

			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}
