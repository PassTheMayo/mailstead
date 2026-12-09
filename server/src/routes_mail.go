package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"main/src/database"
	"main/src/message"
	"main/src/store"

	"github.com/emersion/go-imap/v2"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// folderResponse is a folder with its message counts
type folderResponse struct {
	*database.FolderDocument
	Total  int64 `json:"total"`
	Unread int64 `json:"unread"`
}

// mailMailboxResponse is a mailbox webmail can show, with how many unread emails are in its inbox
type mailMailboxResponse struct {
	*database.MailboxDocument
	Unread int64 `json:"unread"`
}

// findAccessibleMailbox looks up the mailbox of a request's {mailbox}, responding with an error when there is none or
// the session may not use it
func findAccessibleMailbox(w http.ResponseWriter, r *http.Request, session *Session) *database.MailboxDocument {
	id := r.PathValue("mailbox")

	if !session.CanAccessMailbox(id) {
		writeError(w, http.StatusNotFound, "That mailbox does not exist")

		return nil
	}

	mailbox, err := db.FindOneMailbox(bson.M{"_id": id})

	if err != nil {
		writeInternalServerError(w, err)

		return nil
	}

	if mailbox == nil {
		writeError(w, http.StatusNotFound, "That mailbox does not exist")

		return nil
	}

	return mailbox
}

// findMailboxFolder looks up a folder of a mailbox by ID, responding with an error when there is none
func findMailboxFolder(w http.ResponseWriter, mailbox *database.MailboxDocument, folderID string) *database.FolderDocument {
	folder, err := db.FindOneFolder(bson.M{"_id": folderID, "mailboxID": mailbox.ID})

	if err != nil {
		writeInternalServerError(w, err)

		return nil
	}

	if folder == nil {
		writeError(w, http.StatusNotFound, "That folder does not exist")

		return nil
	}

	return folder
}

func handleGetMailMailboxes(w http.ResponseWriter, r *http.Request, session *Session) {
	mailboxes := []*database.MailboxDocument{session.Mailbox}

	if session.Mailbox == nil {
		var err error

		mailboxes, err = db.FindManyMailboxes(bson.M{}, options.Find().SetSort(bson.D{{Key: "address", Value: 1}}))

		if err != nil {
			writeInternalServerError(w, err)

			return
		}
	}

	ids := make([]string, len(mailboxes))

	for i, mailbox := range mailboxes {
		ids[i] = mailbox.ID
	}

	unread, err := mailStore.UnreadInboxes(ids...)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	result := make([]mailMailboxResponse, len(mailboxes))

	for i, mailbox := range mailboxes {
		result[i] = mailMailboxResponse{MailboxDocument: mailbox, Unread: unread[mailbox.ID]}
	}

	writeJSON(w, http.StatusOK, result)
}

func handleGetFolders(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	if err := mailStore.CreateDefaultFolders(mailbox.ID); err != nil {
		writeInternalServerError(w, err)

		return
	}

	folders, err := db.FindManyFolders(bson.M{"mailboxID": mailbox.ID})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	stats, err := mailStore.Stats(mailbox.ID)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	// The default folders come first in their usual order, then the others by name
	rank := func(folder *database.FolderDocument) int {
		for i, defaultFolder := range store.DefaultFolders {
			if folder.Name == defaultFolder.Name && folder.SpecialUse == string(defaultFolder.SpecialUse) {
				return i
			}
		}

		return len(store.DefaultFolders)
	}

	slices.SortFunc(folders, func(a, b *database.FolderDocument) int {
		if rankA, rankB := rank(a), rank(b); rankA != rankB {
			return rankA - rankB
		}

		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	result := make([]folderResponse, len(folders))

	for i, folder := range folders {
		result[i] = folderResponse{FolderDocument: folder, Total: stats[folder.ID].Total, Unread: stats[folder.ID].Unread}
	}

	writeJSON(w, http.StatusOK, result)
}

// validateFolderName checks the name of a folder being created or renamed
func validateFolderName(name string) (string, error) {
	name = store.NormalizeFolderName(name)

	if len(name) < 1 || len(name) > 100 {
		return "", userError("Give the folder a name of up to 100 characters")
	}

	if strings.Contains(name, "//") || strings.ContainsAny(name, "*%") {
		return "", userError("Folder names cannot contain *, % or //")
	}

	return name, nil
}

func handlePostFolders(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	var body struct {
		Name string `json:"name"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	name, err := validateFolderName(body.Name)

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	folder, err := mailStore.CreateFolder(mailbox.ID, name, "")

	if errors.Is(err, store.ErrFolderExists) {
		writeError(w, http.StatusConflict, "A folder with that name already exists")

		return
	}

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusCreated, folderResponse{FolderDocument: folder})
}

func handlePatchFolder(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	folder := findMailboxFolder(w, mailbox, r.PathValue("folder"))

	if folder == nil {
		return
	}

	var body struct {
		Name string `json:"name"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	name, err := validateFolderName(body.Name)

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if len(folder.SpecialUse) > 0 {
		writeError(w, http.StatusBadRequest, "The default folders cannot be renamed")

		return
	}

	err = mailStore.RenameFolder(folder, name)

	switch {
	case errors.Is(err, store.ErrFolderExists):
		writeError(w, http.StatusConflict, "A folder with that name already exists")
	case errors.Is(err, store.ErrFolderReserved):
		writeError(w, http.StatusBadRequest, "The inbox cannot be renamed")
	case err != nil:
		writeInternalServerError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleDeleteFolder(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	folder := findMailboxFolder(w, mailbox, r.PathValue("folder"))

	if folder == nil {
		return
	}

	if len(folder.SpecialUse) > 0 || folder.Name == "INBOX" {
		writeError(w, http.StatusBadRequest, "The default folders cannot be deleted")

		return
	}

	if err := mailStore.DeleteFolder(folder); err != nil {
		writeInternalServerError(w, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleGetMessages(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	folder := findMailboxFolder(w, mailbox, r.URL.Query().Get("folder"))

	if folder == nil {
		return
	}

	filter := bson.M{"folderID": folder.ID}

	if search := strings.TrimSpace(r.URL.Query().Get("search")); len(search) > 0 {
		pattern := bson.M{"$regex": regexp.QuoteMeta(search), "$options": "i"}

		filter["$or"] = bson.A{
			bson.M{"subject": pattern},
			bson.M{"from.name": pattern},
			bson.M{"from.address": pattern},
			bson.M{"to.address": pattern},
			bson.M{"preview": pattern},
		}
	}

	page := pageNumber(r)

	total, err := db.Count(database.CollectionMessages, filter)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	messages, err := db.FindManyMessages(filter, options.Find().
		SetSort(bson.D{{Key: "internalDate", Value: -1}}).
		SetSkip((page-1)*pageSize).
		SetLimit(pageSize))

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, Page[*database.MessageDocument]{Items: messages, Total: total, Page: page, PageSize: pageSize})
}

// findMessage looks up the message of a request's {message} in a mailbox, responding with an error when there is none
func findMessage(w http.ResponseWriter, r *http.Request, mailbox *database.MailboxDocument) *database.MessageDocument {
	msg, err := db.FindOneMessage(bson.M{"_id": r.PathValue("message"), "mailboxID": mailbox.ID})

	if err != nil {
		writeInternalServerError(w, err)

		return nil
	}

	if msg == nil {
		writeError(w, http.StatusNotFound, "That email does not exist")

		return nil
	}

	return msg
}

// parseMessage reads and parses a stored message
func parseMessage(w http.ResponseWriter, msg *database.MessageDocument) *message.Parsed {
	raw, err := mailStore.ReadMessage(msg)

	if err != nil {
		writeInternalServerError(w, err)

		return nil
	}

	parsed, err := message.Parse(raw)

	if err != nil {
		parsed = &message.Parsed{Text: string(raw)}
	}

	return parsed
}

func handleGetMessage(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	msg := findMessage(w, r, mailbox)

	if msg == nil {
		return
	}

	parsed := parseMessage(w, msg)

	if parsed == nil {
		return
	}

	attachments := make([]*message.Attachment, 0, len(parsed.Attachments))

	for _, attachment := range parsed.Attachments {
		if !attachment.Inline {
			attachments = append(attachments, attachment)
		}
	}

	if parsed.ReplyTo == nil {
		parsed.ReplyTo = []database.Address{}
	}

	if parsed.References == nil {
		parsed.References = []string{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":     msg,
		"reply_to":    parsed.ReplyTo,
		"references":  parsed.References,
		"text":        parsed.Text,
		"html":        parsed.HTMLWithInlineImages(),
		"attachments": attachments,
	})
}

func handleGetMessageRaw(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	msg := findMessage(w, r, mailbox)

	if msg == nil {
		return
	}

	raw, err := mailStore.ReadMessage(msg)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	w.Header().Set("Content-Type", "message/rfc822")
	w.Header().Set("Content-Disposition", `attachment; filename="message.eml"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(raw)
}

func handleGetAttachment(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	msg := findMessage(w, r, mailbox)

	if msg == nil {
		return
	}

	parsed := parseMessage(w, msg)

	if parsed == nil {
		return
	}

	index, err := strconv.Atoi(r.PathValue("index"))

	if err != nil || index < 0 || index >= len(parsed.Attachments) {
		writeError(w, http.StatusNotFound, "That attachment does not exist")

		return
	}

	attachment := parsed.Attachments[index]

	// Attachments are always downloaded rather than shown, so an HTML or SVG attachment cannot run in this site's origin
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", strings.ReplaceAll(attachment.Filename, `"`, "")))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.Write(attachment.Data)
}

// messageGroups returns the UIDs of a mailbox's messages with the given IDs, by folder
func messageGroups(mailbox *database.MailboxDocument, ids []string) (map[string][]uint32, error) {
	messages, err := db.FindManyMessages(bson.M{"_id": bson.M{"$in": ids}, "mailboxID": mailbox.ID}, options.Find().SetProjection(bson.M{"folderID": 1, "uid": 1}))

	if err != nil {
		return nil, err
	}

	groups := make(map[string][]uint32)

	for _, msg := range messages {
		groups[msg.FolderID] = append(groups[msg.FolderID], msg.UID)
	}

	return groups, nil
}

func handlePostMessagesUpdate(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	var body struct {
		IDs      []string `json:"ids"`
		Seen     *bool    `json:"seen"`
		Flagged  *bool    `json:"flagged"`
		FolderID *string  `json:"folder_id"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	groups, err := messageGroups(mailbox, body.IDs)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	var destination *database.FolderDocument

	if body.FolderID != nil {
		if destination = findMailboxFolder(w, mailbox, *body.FolderID); destination == nil {
			return
		}
	}

	flagChanges := []struct {
		value *bool
		flag  imap.Flag
	}{
		{body.Seen, imap.FlagSeen},
		{body.Flagged, imap.FlagFlagged},
	}

	for folderID, uids := range groups {
		for _, change := range flagChanges {
			if change.value == nil {
				continue
			}

			operation := store.FlagsRemove

			if *change.value {
				operation = store.FlagsAdd
			}

			if _, err = mailStore.UpdateFlags(folderID, uids, operation, []string{string(change.flag)}, nil); err != nil {
				writeInternalServerError(w, err)

				return
			}
		}

		if destination != nil && destination.ID != folderID {
			source := &database.FolderDocument{ID: folderID, MailboxID: mailbox.ID}

			if _, _, err = mailStore.Move(source, destination, uids); err != nil {
				writeInternalServerError(w, err)

				return
			}
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

// handlePostMessagesDelete moves messages to Trash, or deletes them for good when they already are in Trash
func handlePostMessagesDelete(w http.ResponseWriter, r *http.Request, session *Session) {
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

	groups, err := messageGroups(mailbox, body.IDs)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	trash, err := mailStore.FindSpecialFolder(mailbox.ID, imap.MailboxAttrTrash)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	for folderID, uids := range groups {
		if trash == nil || trash.ID == folderID {
			err = mailStore.Expunge(folderID, uids)
		} else {
			_, _, err = mailStore.Move(&database.FolderDocument{ID: folderID, MailboxID: mailbox.ID}, trash, uids)
		}

		if err != nil {
			writeInternalServerError(w, err)

			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

// parseAddressList parses a list of addresses as people type them, such as "Jane <jane@example.com>, bob@example.com"
func parseAddressList(value string) ([]database.Address, error) {
	value = strings.Trim(strings.TrimSpace(value), ",")

	if len(value) < 1 {
		return []database.Address{}, nil
	}

	list, err := mail.ParseAddressList(value)

	if err != nil {
		return nil, userError(value + " is not a valid list of email addresses")
	}

	result := make([]database.Address, len(list))

	for i, address := range list {
		result[i] = database.Address{Name: address.Name, Address: strings.ToLower(address.Address)}
	}

	return result, nil
}

func addressesOf(lists ...[]database.Address) []string {
	var result []string

	for _, list := range lists {
		for _, address := range list {
			result = append(result, address.Address)
		}
	}

	return result
}

// handlePostSend sends an email from a mailbox, from webmail. The form fields are to, cc, bcc, subject, text, html,
// in_reply_to, references and answered_id (the stored message being replied to), with files as attachments.
func handlePostSend(w http.ResponseWriter, r *http.Request, session *Session) {
	mailbox := findAccessibleMailbox(w, r, session)

	if mailbox == nil {
		return
	}

	maxSize := currentConfig().MaxMessageSize

	// Attachments grow by a third when encoded, so the form may be smaller than the message it becomes
	r.Body = http.MaxBytesReader(w, r.Body, maxSize+1024*1024)

	if err := r.ParseMultipartForm(32 * 1024 * 1024); err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "The email is too large to send")

		return
	}

	domain, err := db.FindOneDomain(bson.M{"_id": mailbox.DomainID})

	if err != nil || domain == nil {
		writeInternalServerError(w, errors.Join(err, errors.New("the mailbox's domain is missing")))

		return
	}

	compose := &message.Compose{
		From:       database.Address{Name: mailbox.Name, Address: mailbox.Address},
		Subject:    strings.TrimSpace(r.FormValue("subject")),
		Text:       r.FormValue("text"),
		HTML:       r.FormValue("html"),
		InReplyTo:  strings.TrimSpace(r.FormValue("in_reply_to")),
		References: strings.Fields(r.FormValue("references")),
	}

	var bcc []database.Address

	for _, field := range []struct {
		name   string
		target *[]database.Address
	}{{"to", &compose.To}, {"cc", &compose.Cc}, {"bcc", &bcc}} {
		if *field.target, err = parseAddressList(r.FormValue(field.name)); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())

			return
		}
	}

	recipients, err := checkRecipients(addressesOf(compose.To, compose.Cc, bcc))

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if r.MultipartForm != nil {
		for _, header := range r.MultipartForm.File["attachments"] {
			file, err := header.Open()

			if err != nil {
				writeInternalServerError(w, err)

				return
			}

			data, err := io.ReadAll(file)
			file.Close()

			if err != nil {
				writeInternalServerError(w, err)

				return
			}

			compose.Attachments = append(compose.Attachments, message.ComposeAttachment{
				Filename:    header.Filename,
				ContentType: header.Header.Get("Content-Type"),
				Data:        data,
			})
		}
	}

	if len(compose.Text) < 1 && len(compose.HTML) < 1 && len(compose.Attachments) < 1 {
		writeError(w, http.StatusBadRequest, "Write a message or attach a file")

		return
	}

	raw, messageID, err := message.Build(compose)

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if int64(len(raw)) > maxSize {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("The email is %d MB, more than the %d MB limit", len(raw)/1024/1024, maxSize/1024/1024))

		return
	}

	err = sendMessage(&outgoing{
		domain:     domain,
		sender:     mailbox,
		from:       mailbox.Address,
		recipients: recipients,
		raw:        raw,
		subject:    compose.Subject,
		saveSent:   true,
		ip:         clientIP(r),
	})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if answeredID := r.FormValue("answered_id"); len(answeredID) > 0 {
		if answered, err := db.FindOneMessage(bson.M{"_id": answeredID, "mailboxID": mailbox.ID}); err == nil && answered != nil {
			mailStore.UpdateFlags(answered.FolderID, []uint32{answered.UID}, store.FlagsAdd, []string{string(imap.FlagAnswered)}, nil)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"message_id": messageID, "recipients": len(recipients)})
}
