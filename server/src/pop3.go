package main

import (
	"errors"
	"net"

	"main/src/database"
	"main/src/pop3"
	"main/src/store"

	"github.com/emersion/go-imap/v2"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// pop3Mailbox serves a mailbox's inbox over POP3, which only knows a single folder
type pop3Mailbox struct {
	folder *database.FolderDocument
	uids   map[string]uint32
}

func authenticatePOP3(ip net.IP, username, password string) (pop3.Mailbox, error) {
	mailbox, err := authenticateMailbox(ip, username, password)

	if err != nil {
		return nil, err
	}

	folder, err := deliveryFolder(mailbox.ID, false)

	if err != nil {
		return nil, err
	}

	return &pop3Mailbox{folder: folder, uids: make(map[string]uint32)}, nil
}

func (m *pop3Mailbox) Messages() ([]pop3.Message, error) {
	messages, err := db.FindManyMessages(
		bson.M{"folderID": m.folder.ID},
		options.Find().SetSort(bson.D{{Key: "uid", Value: 1}}).SetProjection(bson.M{"uid": 1, "size": 1}),
	)

	if err != nil {
		return nil, err
	}

	result := make([]pop3.Message, len(messages))

	for i, msg := range messages {
		result[i] = pop3.Message{UID: msg.ID, Size: msg.Size}
		m.uids[msg.ID] = msg.UID
	}

	return result, nil
}

func (m *pop3Mailbox) Read(msg pop3.Message) ([]byte, error) {
	doc, err := db.FindOneMessage(bson.M{"_id": msg.UID, "folderID": m.folder.ID})

	if err != nil {
		return nil, err
	}

	if doc == nil {
		return nil, errors.New("the message no longer exists")
	}

	data, err := mailStore.ReadMessage(doc)

	if err != nil {
		return nil, err
	}

	if !store.HasFlag(doc.Flags, string(imap.FlagSeen)) {
		mailStore.UpdateFlags(m.folder.ID, []uint32{doc.UID}, store.FlagsAdd, []string{string(imap.FlagSeen)}, nil)
	}

	return data, nil
}

func (m *pop3Mailbox) Delete(messages []pop3.Message) error {
	uids := make([]uint32, 0, len(messages))

	for _, msg := range messages {
		if uid, ok := m.uids[msg.UID]; ok {
			uids = append(uids, uid)
		}
	}

	return mailStore.Expunge(m.folder.ID, uids)
}
