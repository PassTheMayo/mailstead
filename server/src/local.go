package main

import (
	"log/slog"
	"time"

	"main/src/database"
	"main/src/store"

	"github.com/emersion/go-imap/v2"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// deliverLocal stores an email in a mailbox: in the folder its filters chose, or else its inbox, or its Junk folder when
// it is junk, and marked read when the filters ask for it. Junk stays in Junk whatever the filters choose, so a forged
// sender cannot have a filter that trusts its domain move the email somewhere it looks genuine.
func deliverLocal(mailbox *database.MailboxDocument, raw []byte, junk bool, auth *database.MessageAuth, filtered filterResult) error {
	folder, err := deliveryFolder(mailbox.ID, junk)

	if err != nil {
		return err
	}

	if filtered.folderID != nil && !junk {
		chosen, err := db.FindOneFolder(bson.M{"_id": *filtered.folderID, "mailboxID": mailbox.ID})

		if err != nil {
			return err
		}

		// A folder deleted since the filter chose it leaves the email where it would have gone
		if chosen != nil {
			folder = chosen
		}
	}

	var flags []string

	if filtered.markRead {
		flags = []string{string(imap.FlagSeen)}
	}

	_, err = mailStore.Append(folder, raw, store.AppendOptions{Flags: flags, Auth: auth})

	return err
}

// deliveryFolder is the folder new email goes to, creating the default folders when the mailbox lacks them
func deliveryFolder(mailboxID string, junk bool) (*database.FolderDocument, error) {
	for attempt := 0; attempt < 2; attempt++ {
		var (
			folder *database.FolderDocument
			err    error
		)

		if junk {
			folder, err = mailStore.FindSpecialFolder(mailboxID, imap.MailboxAttrJunk)
		}

		if folder == nil && err == nil {
			folder, err = mailStore.FindFolder(mailboxID, "INBOX")
		}

		if err != nil || folder != nil {
			return folder, err
		}

		if err = mailStore.CreateDefaultFolders(mailboxID); err != nil {
			return nil, err
		}
	}

	return mailStore.FindFolder(mailboxID, "INBOX")
}

// logEvent adds an entry to the mail log
func logEvent(event database.EventDocument) {
	event.ID = database.NewID()
	event.Timestamp = time.Now()

	if event.To == nil {
		event.To = []string{}
	}

	if err := db.InsertOne(database.CollectionEvents, &event); err != nil {
		slog.Error("Could not write to the mail log", slog.String("error", err.Error()))
	}
}
