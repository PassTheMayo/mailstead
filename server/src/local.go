package main

import (
	"log/slog"
	"time"

	"main/src/database"
	"main/src/store"

	"github.com/emersion/go-imap/v2"
)

// deliverLocal stores an email in a mailbox's inbox, or in its Junk folder
func deliverLocal(mailbox *database.MailboxDocument, raw []byte, junk bool, auth *database.MessageAuth) error {
	folder, err := deliveryFolder(mailbox.ID, junk)

	if err != nil {
		return err
	}

	_, err = mailStore.Append(folder, raw, store.AppendOptions{Auth: auth})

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
