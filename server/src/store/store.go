package store

import (
	"errors"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"main/src/database"
	"main/src/message"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Delimiter separates the levels of nested folder names
const Delimiter = '/'

var (
	ErrFolderExists   = errors.New("a folder with that name already exists")
	ErrFolderReserved = errors.New("that folder cannot be renamed or deleted")
)

// DefaultFolders are the folders every mailbox starts with. Their special uses tell IMAP clients which folder to save
// sent email to, move deleted email to, and so on.
var DefaultFolders = []struct {
	Name       string
	SpecialUse imap.MailboxAttr
}{
	{"INBOX", ""},
	{"Drafts", imap.MailboxAttrDrafts},
	{"Sent", imap.MailboxAttrSent},
	{"Archive", imap.MailboxAttrArchive},
	{"Junk", imap.MailboxAttrJunk},
	{"Trash", imap.MailboxAttrTrash},
}

// Store keeps mailboxes' folders and messages in the database. Every change to a folder's messages goes through it, so
// IMAP sessions that have the folder selected hear about changes made anywhere: by SMTP deliveries, webmail, POP3 or
// other IMAP sessions.
type Store struct {
	db      *database.MongoDB
	mutex   sync.Mutex
	folders map[string]*folderState
}

// folderState serializes the changes to one folder's messages, so the sequence numbers the IMAP tracker counts stay in
// step with the database. count is the number of messages the tracker knows of, while one exists.
type folderState struct {
	mutex    sync.Mutex
	tracker  *imapserver.MailboxTracker
	sessions int
	count    uint32
}

// AppendOptions are what a new message is stored with besides its data
type AppendOptions struct {
	Flags []string
	Date  time.Time
	Auth  *database.MessageAuth
}

// FolderStats are the counts of a folder's messages
type FolderStats struct {
	FolderID string `bson:"_id"`
	Total    int64  `bson:"total"`
	Unread   int64  `bson:"unread"`
	Size     int64  `bson:"size"`
}

func New(db *database.MongoDB) *Store {
	return &Store{db: db, folders: make(map[string]*folderState)}
}

func (s *Store) state(folderID string) *folderState {
	s.mutex.Lock()

	defer s.mutex.Unlock()

	state, ok := s.folders[folderID]

	if !ok {
		state = &folderState{}
		s.folders[folderID] = state
	}

	return state
}

// lockFolders locks folders in a fixed order, so two operations on the same folders cannot deadlock
func (s *Store) lockFolders(folderIDs ...string) func() {
	sorted := slices.Clone(folderIDs)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)

	states := make([]*folderState, 0, len(sorted))

	for _, folderID := range sorted {
		state := s.state(folderID)
		state.mutex.Lock()
		states = append(states, state)
	}

	return func() {
		for _, state := range states {
			state.mutex.Unlock()
		}
	}
}

// uids returns the UIDs of a folder's messages in order. The folder must be locked.
func (s *Store) uids(folderID string) ([]uint32, error) {
	messages, err := s.db.FindManyMessages(
		bson.M{"folderID": folderID},
		options.Find().SetSort(bson.D{{Key: "uid", Value: 1}}).SetProjection(bson.M{"uid": 1}),
	)

	if err != nil {
		return nil, err
	}

	result := make([]uint32, len(messages))

	for i, msg := range messages {
		result[i] = msg.UID
	}

	return result, nil
}

// SeqNum returns the sequence number of a UID in a folder's ordered UIDs, or 0 when it is not there
func SeqNum(uids []uint32, uid uint32) uint32 {
	i := sort.Search(len(uids), func(i int) bool { return uids[i] >= uid })

	if i < len(uids) && uids[i] == uid {
		return uint32(i + 1)
	}

	return 0
}

// WithUIDs runs fn with the UIDs of a folder's messages in order, while no other change can be made to the folder, so
// the sequence numbers fn works out agree with the folder's IMAP tracker
func (s *Store) WithUIDs(folderID string, fn func(uids []uint32)) error {
	unlock := s.lockFolders(folderID)

	defer unlock()

	uids, err := s.uids(folderID)

	if err != nil {
		return err
	}

	fn(uids)

	return nil
}

// Select starts tracking the changes to a folder for an IMAP session that selected it, and runs fn with the folder's
// UIDs at that moment, so what the session is first told agrees with the changes it hears about afterwards. The
// session must call Unselect when done.
func (s *Store) Select(folderID string, fn func(uids []uint32) error) (*imapserver.SessionTracker, error) {
	state := s.state(folderID)
	state.mutex.Lock()

	defer state.mutex.Unlock()

	uids, err := s.uids(folderID)

	if err != nil {
		return nil, err
	}

	if err = fn(uids); err != nil {
		return nil, err
	}

	if state.tracker == nil {
		state.count = uint32(len(uids))
		state.tracker = imapserver.NewMailboxTracker(state.count)
	}

	state.sessions++

	return state.tracker.NewSession(), nil
}

// Unselect stops tracking a folder for a session
func (s *Store) Unselect(folderID string, tracker *imapserver.SessionTracker) {
	state := s.state(folderID)
	state.mutex.Lock()

	defer state.mutex.Unlock()

	tracker.Close()
	state.sessions--

	if state.sessions < 1 {
		state.tracker = nil
		state.sessions = 0
	}
}

// Append stores a new message in a folder
func (s *Store) Append(folder *database.FolderDocument, raw []byte, opts AppendOptions) (*database.MessageDocument, error) {
	summary := message.Summarize(raw)
	dataID, err := s.db.UploadData(raw)

	if err != nil {
		return nil, err
	}

	date := opts.Date

	if date.IsZero() {
		date = time.Now()
	}

	msg := &database.MessageDocument{
		ID:             database.NewID(),
		MailboxID:      folder.MailboxID,
		FolderID:       folder.ID,
		Flags:          CanonicalFlags(opts.Flags),
		DataID:         dataID,
		Size:           int64(len(raw)),
		InternalDate:   date.UTC(),
		Date:           summary.Date,
		MessageID:      summary.MessageID,
		Subject:        summary.Subject,
		From:           summary.From,
		To:             summary.To,
		Cc:             summary.Cc,
		Preview:        summary.Preview,
		HasAttachments: summary.HasAttachments,
		Auth:           opts.Auth,
	}

	if msg.To == nil {
		msg.To = []database.Address{}
	}

	if msg.Cc == nil {
		msg.Cc = []database.Address{}
	}

	state := s.state(folder.ID)
	state.mutex.Lock()

	defer state.mutex.Unlock()

	if msg.UID, err = s.db.AllocateUIDs(folder.ID, 1); err == nil {
		err = s.db.InsertOne(database.CollectionMessages, msg)
	}

	if err != nil {
		s.db.DeleteData(dataID)

		return nil, err
	}

	if state.tracker != nil {
		state.count++
		state.tracker.QueueNumMessages(state.count)
	}

	return msg, nil
}

// ReadMessage returns the raw data of a message
func (s *Store) ReadMessage(msg *database.MessageDocument) ([]byte, error) {
	return s.db.ReadData(msg.DataID)
}

// UpdateFlags changes the flags of a folder's messages and returns the messages (UID and flags only) as they are after
// the change. source is the IMAP session making the change, which is not told about it again, or nil.
func (s *Store) UpdateFlags(folderID string, uids []uint32, operation FlagOperation, flags []string, source *imapserver.SessionTracker) ([]*database.MessageDocument, error) {
	state := s.state(folderID)
	state.mutex.Lock()

	defer state.mutex.Unlock()

	messages, err := s.db.FindManyMessages(
		bson.M{"folderID": folderID, "uid": bson.M{"$in": uids}},
		options.Find().SetSort(bson.D{{Key: "uid", Value: 1}}).SetProjection(bson.M{"uid": 1, "flags": 1}),
	)

	if err != nil || len(messages) < 1 {
		return messages, err
	}

	var all []uint32

	if state.tracker != nil {
		if all, err = s.uids(folderID); err != nil {
			return nil, err
		}
	}

	for _, msg := range messages {
		updated := applyFlags(msg.Flags, operation, flags)

		if !slices.Equal(updated, msg.Flags) {
			if _, err = s.db.UpdateOne(database.CollectionMessages, bson.M{"_id": msg.ID}, bson.M{"$set": bson.M{"flags": updated}}); err != nil {
				return nil, err
			}
		}

		msg.Flags = updated

		if state.tracker != nil {
			if seqNum := SeqNum(all, msg.UID); seqNum > 0 {
				state.tracker.QueueMessageFlags(seqNum, imap.UID(msg.UID), IMAPFlags(updated), source)
			}
		}
	}

	return messages, nil
}

// Expunge permanently deletes messages from a folder
func (s *Store) Expunge(folderID string, uids []uint32) error {
	state := s.state(folderID)
	state.mutex.Lock()

	messages, err := s.db.FindManyMessages(
		bson.M{"folderID": folderID, "uid": bson.M{"$in": uids}},
		options.Find().SetProjection(bson.M{"uid": 1, "dataID": 1}),
	)

	if err != nil || len(messages) < 1 {
		state.mutex.Unlock()

		return err
	}

	if err = s.removeLocked(state, folderID, messages); err != nil {
		state.mutex.Unlock()

		return err
	}

	state.mutex.Unlock()

	return s.releaseData(dataIDs(messages))
}

// removeLocked deletes messages of a locked folder and tells its tracker, from the last sequence number to the first
// so each one stays valid while the earlier ones are told
func (s *Store) removeLocked(state *folderState, folderID string, messages []*database.MessageDocument) error {
	var (
		all []uint32
		err error
	)

	if state.tracker != nil {
		if all, err = s.uids(folderID); err != nil {
			return err
		}
	}

	ids := make([]string, len(messages))

	for i, msg := range messages {
		ids[i] = msg.ID
	}

	if err = s.db.DeleteMany(database.CollectionMessages, bson.M{"_id": bson.M{"$in": ids}}); err != nil {
		return err
	}

	s.queueExpunges(state, all, messages)

	return nil
}

// queueExpunges tells a folder's tracker that messages left it
func (s *Store) queueExpunges(state *folderState, all []uint32, messages []*database.MessageDocument) {
	if state.tracker == nil {
		return
	}

	seqNums := make([]uint32, 0, len(messages))

	for _, msg := range messages {
		if seqNum := SeqNum(all, msg.UID); seqNum > 0 {
			seqNums = append(seqNums, seqNum)
		}
	}

	slices.Sort(seqNums)

	for _, seqNum := range slices.Backward(seqNums) {
		state.tracker.QueueExpunge(seqNum)
		state.count--
	}
}

// Move moves messages from one folder to another of the same mailbox, giving them new UIDs there. It returns the UIDs
// moved and their new UIDs, in the same order.
func (s *Store) Move(source, destination *database.FolderDocument, uids []uint32) ([]uint32, []uint32, error) {
	unlock := s.lockFolders(source.ID, destination.ID)

	defer unlock()

	sourceState, destinationState := s.state(source.ID), s.state(destination.ID)

	messages, err := s.db.FindManyMessages(
		bson.M{"folderID": source.ID, "uid": bson.M{"$in": uids}},
		options.Find().SetSort(bson.D{{Key: "uid", Value: 1}}).SetProjection(bson.M{"uid": 1}),
	)

	if err != nil || len(messages) < 1 {
		return nil, nil, err
	}

	var all []uint32

	if sourceState.tracker != nil {
		if all, err = s.uids(source.ID); err != nil {
			return nil, nil, err
		}
	}

	first, err := s.db.AllocateUIDs(destination.ID, len(messages))

	if err != nil {
		return nil, nil, err
	}

	sourceUIDs, destinationUIDs := make([]uint32, 0, len(messages)), make([]uint32, 0, len(messages))
	moved := make([]*database.MessageDocument, 0, len(messages))

	for i, msg := range messages {
		uid := first + uint32(i)

		_, err = s.db.UpdateOne(
			database.CollectionMessages,
			bson.M{"_id": msg.ID},
			bson.M{"$set": bson.M{"folderID": destination.ID, "mailboxID": destination.MailboxID, "uid": uid}},
		)

		if err != nil {
			break
		}

		moved = append(moved, msg)
		sourceUIDs = append(sourceUIDs, msg.UID)
		destinationUIDs = append(destinationUIDs, uid)
	}

	s.queueExpunges(sourceState, all, moved)

	if destinationState.tracker != nil && len(moved) > 0 {
		destinationState.count += uint32(len(moved))
		destinationState.tracker.QueueNumMessages(destinationState.count)
	}

	return sourceUIDs, destinationUIDs, err
}

// Copy copies messages to another folder of the same mailbox, sharing their data. It returns the UIDs copied and the
// UIDs of the copies, in the same order.
func (s *Store) Copy(source, destination *database.FolderDocument, uids []uint32) ([]uint32, []uint32, error) {
	unlock := s.lockFolders(source.ID, destination.ID)

	defer unlock()

	messages, err := s.db.FindManyMessages(
		bson.M{"folderID": source.ID, "uid": bson.M{"$in": uids}},
		options.Find().SetSort(bson.D{{Key: "uid", Value: 1}}),
	)

	if err != nil || len(messages) < 1 {
		return nil, nil, err
	}

	first, err := s.db.AllocateUIDs(destination.ID, len(messages))

	if err != nil {
		return nil, nil, err
	}

	sourceUIDs, destinationUIDs := make([]uint32, 0, len(messages)), make([]uint32, 0, len(messages))
	copies := make([]any, 0, len(messages))

	for i, msg := range messages {
		sourceUIDs = append(sourceUIDs, msg.UID)

		msg.ID = database.NewID()
		msg.FolderID = destination.ID
		msg.MailboxID = destination.MailboxID
		msg.UID = first + uint32(i)

		destinationUIDs = append(destinationUIDs, msg.UID)
		copies = append(copies, msg)
	}

	if err = s.db.InsertMany(database.CollectionMessages, copies); err != nil {
		return nil, nil, err
	}

	if state := s.state(destination.ID); state.tracker != nil {
		state.count += uint32(len(copies))
		state.tracker.QueueNumMessages(state.count)
	}

	return sourceUIDs, destinationUIDs, nil
}

// CreateDefaultFolders creates the default folders a mailbox does not have yet
func (s *Store) CreateDefaultFolders(mailboxID string) error {
	for _, folder := range DefaultFolders {
		if _, err := s.CreateFolder(mailboxID, folder.Name, folder.SpecialUse); err != nil && !errors.Is(err, ErrFolderExists) {
			return err
		}
	}

	return nil
}

// CreateFolder creates a folder in a mailbox
func (s *Store) CreateFolder(mailboxID, name string, specialUse imap.MailboxAttr) (*database.FolderDocument, error) {
	name = NormalizeFolderName(name)

	folder := &database.FolderDocument{
		ID:          database.NewID(),
		MailboxID:   mailboxID,
		Name:        name,
		SpecialUse:  string(specialUse),
		UIDValidity: uint32(time.Now().Unix()),
		UIDNext:     1,
		Subscribed:  true,
		CreatedAt:   time.Now(),
	}

	if err := s.db.InsertOne(database.CollectionFolders, folder); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, ErrFolderExists
		}

		return nil, err
	}

	return folder, nil
}

// FindFolder returns a mailbox's folder by name, or nil when it has none. INBOX is matched in any case, as IMAP says.
func (s *Store) FindFolder(mailboxID, name string) (*database.FolderDocument, error) {
	return s.db.FindOneFolder(bson.M{"mailboxID": mailboxID, "name": NormalizeFolderName(name)})
}

// FindSpecialFolder returns a mailbox's folder with a special use, such as \Sent, or nil when it has none
func (s *Store) FindSpecialFolder(mailboxID string, specialUse imap.MailboxAttr) (*database.FolderDocument, error) {
	return s.db.FindOneFolder(bson.M{"mailboxID": mailboxID, "specialUse": string(specialUse)})
}

// RenameFolder renames a folder and the folders nested in it
func (s *Store) RenameFolder(folder *database.FolderDocument, name string) error {
	name = NormalizeFolderName(name)

	if folder.Name == "INBOX" || name == "INBOX" {
		return ErrFolderReserved
	}

	existing, err := s.FindFolder(folder.MailboxID, name)

	if err != nil {
		return err
	}

	if existing != nil {
		return ErrFolderExists
	}

	children, err := s.db.FindManyFolders(bson.M{"mailboxID": folder.MailboxID, "name": bson.M{"$regex": "^" + regexp.QuoteMeta(folder.Name+string(Delimiter))}})

	if err != nil {
		return err
	}

	if _, err = s.db.UpdateOne(database.CollectionFolders, bson.M{"_id": folder.ID}, bson.M{"$set": bson.M{"name": name}}); err != nil {
		return err
	}

	for _, child := range children {
		childName := name + strings.TrimPrefix(child.Name, folder.Name)

		if _, err = s.db.UpdateOne(database.CollectionFolders, bson.M{"_id": child.ID}, bson.M{"$set": bson.M{"name": childName}}); err != nil {
			return err
		}
	}

	return nil
}

// SetSubscribed changes whether IMAP clients list a folder as subscribed
func (s *Store) SetSubscribed(folder *database.FolderDocument, subscribed bool) error {
	_, err := s.db.UpdateOne(database.CollectionFolders, bson.M{"_id": folder.ID}, bson.M{"$set": bson.M{"subscribed": subscribed}})

	return err
}

// DeleteFolder deletes a folder and its messages
func (s *Store) DeleteFolder(folder *database.FolderDocument) error {
	if folder.Name == "INBOX" {
		return ErrFolderReserved
	}

	return s.deleteFolder(folder)
}

func (s *Store) deleteFolder(folder *database.FolderDocument) error {
	state := s.state(folder.ID)
	state.mutex.Lock()

	messages, err := s.db.FindManyMessages(bson.M{"folderID": folder.ID}, options.Find().SetProjection(bson.M{"dataID": 1}))

	if err == nil {
		err = s.db.DeleteMany(database.CollectionMessages, bson.M{"folderID": folder.ID})
	}

	if err == nil {
		_, err = s.db.DeleteOne(database.CollectionFolders, bson.M{"_id": folder.ID})
	}

	state.mutex.Unlock()

	if err != nil {
		return err
	}

	return s.releaseData(dataIDs(messages))
}

// DeleteMailbox deletes all folders and messages of a mailbox
func (s *Store) DeleteMailbox(mailboxID string) error {
	folders, err := s.db.FindManyFolders(bson.M{"mailboxID": mailboxID})

	if err != nil {
		return err
	}

	for _, folder := range folders {
		if err = s.deleteFolder(folder); err != nil {
			return err
		}
	}

	return nil
}

// FolderStatus returns the message counts of one folder, including how many are marked deleted
func (s *Store) FolderStatus(folderID string) (total, unread, deleted, size int64, err error) {
	var result []struct {
		Total   int64 `bson:"total"`
		Unread  int64 `bson:"unread"`
		Deleted int64 `bson:"deleted"`
		Size    int64 `bson:"size"`
	}

	err = s.db.Aggregate(database.CollectionMessages, bson.A{
		bson.M{"$match": bson.M{"folderID": folderID}},
		bson.M{"$group": bson.M{
			"_id":     nil,
			"total":   bson.M{"$sum": 1},
			"unread":  bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$in": bson.A{string(imap.FlagSeen), "$flags"}}, 0, 1}}},
			"deleted": bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$in": bson.A{string(imap.FlagDeleted), "$flags"}}, 1, 0}}},
			"size":    bson.M{"$sum": "$size"},
		}},
	}, &result)

	if err != nil || len(result) < 1 {
		return 0, 0, 0, 0, err
	}

	return result[0].Total, result[0].Unread, result[0].Deleted, result[0].Size, nil
}

// Stats returns the message counts of each folder of a mailbox that has messages
func (s *Store) Stats(mailboxID string) (map[string]FolderStats, error) {
	var stats []FolderStats

	err := s.db.Aggregate(database.CollectionMessages, bson.A{
		bson.M{"$match": bson.M{"mailboxID": mailboxID}},
		bson.M{"$group": bson.M{
			"_id":    "$folderID",
			"total":  bson.M{"$sum": 1},
			"unread": bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$in": bson.A{string(imap.FlagSeen), "$flags"}}, 0, 1}}},
			"size":   bson.M{"$sum": "$size"},
		}},
	}, &stats)

	if err != nil {
		return nil, err
	}

	result := make(map[string]FolderStats, len(stats))

	for _, stat := range stats {
		result[stat.FolderID] = stat
	}

	return result, nil
}

// UnreadInboxes returns how many unread messages are in the INBOX of each of the mailboxes, by mailbox ID, or of every
// mailbox when none are given. Mailboxes without unread messages are left out.
func (s *Store) UnreadInboxes(mailboxIDs ...string) (map[string]int64, error) {
	filter := bson.M{"name": "INBOX"}

	if len(mailboxIDs) > 0 {
		filter["mailboxID"] = bson.M{"$in": mailboxIDs}
	}

	folders, err := s.db.FindManyFolders(filter)

	if err != nil {
		return nil, err
	}

	folderIDs := make([]string, len(folders))

	for i, folder := range folders {
		folderIDs[i] = folder.ID
	}

	var counts []struct {
		MailboxID string `bson:"_id"`
		Unread    int64  `bson:"unread"`
	}

	err = s.db.Aggregate(database.CollectionMessages, bson.A{
		bson.M{"$match": bson.M{"folderID": bson.M{"$in": folderIDs}, "flags": bson.M{"$ne": string(imap.FlagSeen)}}},
		bson.M{"$group": bson.M{"_id": "$mailboxID", "unread": bson.M{"$sum": 1}}},
	}, &counts)

	if err != nil {
		return nil, err
	}

	result := make(map[string]int64, len(counts))

	for _, count := range counts {
		result[count.MailboxID] = count.Unread
	}

	return result, nil
}

// releaseData deletes message data that no message or queued email uses anymore
func (s *Store) releaseData(ids []bson.ObjectID) error {
	for _, id := range ids {
		messages, err := s.db.Count(database.CollectionMessages, bson.M{"dataID": id})

		if err != nil {
			return err
		}

		queued, err := s.db.Count(database.CollectionQueue, bson.M{"dataID": id})

		if err != nil {
			return err
		}

		if messages+queued < 1 {
			if err = s.db.DeleteData(id); err != nil {
				return err
			}
		}
	}

	return nil
}

// NormalizeFolderName trims stray delimiters from a folder name and spells INBOX in capitals
func NormalizeFolderName(name string) string {
	name = strings.Trim(strings.TrimSpace(name), string(Delimiter))

	if strings.EqualFold(name, "INBOX") {
		return "INBOX"
	}

	return name
}

// IMAPFlags converts stored flags to IMAP flags
func IMAPFlags(flags []string) []imap.Flag {
	result := make([]imap.Flag, len(flags))

	for i, flag := range flags {
		result[i] = imap.Flag(flag)
	}

	return result
}

func dataIDs(messages []*database.MessageDocument) []bson.ObjectID {
	ids := make([]bson.ObjectID, 0, len(messages))

	for _, msg := range messages {
		if !msg.DataID.IsZero() && !slices.Contains(ids, msg.DataID) {
			ids = append(ids, msg.DataID)
		}
	}

	return ids
}
