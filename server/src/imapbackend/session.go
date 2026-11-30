package imapbackend

import (
	"bytes"
	"errors"
	"io"
	"net"
	"slices"
	"strings"

	"main/src/database"
	"main/src/store"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-message/textproto"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// Authenticator checks a mailbox's credentials, given the address the client connects from, and returns the mailbox
type Authenticator func(ip net.IP, address, password string) (*database.MailboxDocument, error)

// Backend serves mailboxes over IMAP from the store
type Backend struct {
	db             *database.MongoDB
	store          *store.Store
	authenticate   Authenticator
	maxMessageSize int64
}

func New(db *database.MongoDB, store *store.Store, authenticate Authenticator, maxMessageSize int64) *Backend {
	return &Backend{db: db, store: store, authenticate: authenticate, maxMessageSize: maxMessageSize}
}

// NewSession starts the session of a new IMAP connection
func (b *Backend) NewSession(conn *imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
	return &session{backend: b, conn: conn}, nil, nil
}

var _ imapserver.SessionIMAP4rev2 = (*session)(nil)

type session struct {
	backend  *Backend
	conn     *imapserver.Conn
	mailbox  *database.MailboxDocument
	selected *selection
}

// selection is the folder a session has selected, and its view of the folder's messages
type selection struct {
	folder    *database.FolderDocument
	tracker   *imapserver.SessionTracker
	readOnly  bool
	searchRes imap.UIDSet
}

// item is a message of the selected folder, by the sequence number the session knows it by and its UID
type item struct {
	seqNum uint32
	uid    uint32
}

var (
	errNoSuchFolder = &imap.Error{Type: imap.StatusResponseTypeNo, Code: imap.ResponseCodeNonExistent, Text: "No such folder"}
	errTryCreate    = &imap.Error{Type: imap.StatusResponseTypeNo, Code: imap.ResponseCodeTryCreate, Text: "No such folder"}
	errReadOnly     = &imap.Error{Type: imap.StatusResponseTypeNo, Text: "The folder is selected read-only"}
)

func (s *session) Close() error {
	if s.selected != nil {
		s.backend.store.Unselect(s.selected.folder.ID, s.selected.tracker)
		s.selected = nil
	}

	return nil
}

func (s *session) Login(username, password string) error {
	var ip net.IP

	if address, ok := s.conn.NetConn().RemoteAddr().(*net.TCPAddr); ok {
		ip = address.IP
	}

	mailbox, err := s.backend.authenticate(ip, username, password)

	if err != nil || mailbox == nil {
		return imapserver.ErrAuthFailed
	}

	s.mailbox = mailbox

	return s.backend.store.CreateDefaultFolders(mailbox.ID)
}

func (s *session) AppendLimit() uint32 {
	return uint32(s.backend.maxMessageSize)
}

func (s *session) folder(name string) (*database.FolderDocument, error) {
	folder, err := s.backend.store.FindFolder(s.mailbox.ID, name)

	if err != nil {
		return nil, err
	}

	if folder == nil {
		return nil, errNoSuchFolder
	}

	return folder, nil
}

func (s *session) Select(name string, options *imap.SelectOptions) (*imap.SelectData, error) {
	folder, err := s.folder(name)

	if err != nil {
		return nil, err
	}

	if s.selected != nil {
		s.backend.store.Unselect(s.selected.folder.ID, s.selected.tracker)
		s.selected = nil
	}

	data := &imap.SelectData{}

	tracker, err := s.backend.store.Select(folder.ID, func(uids []uint32) error {
		current, err := s.backend.db.FindOneFolder(bson.M{"_id": folder.ID})

		if err != nil || current == nil {
			return errNoSuchFolder
		}

		flags, err := s.flags(folder.ID)

		if err != nil {
			return err
		}

		data.Flags = flags
		data.PermanentFlags = append(slices.Clone(flags), imap.FlagWildcard)
		data.NumMessages = uint32(len(uids))
		data.UIDNext = imap.UID(current.UIDNext)
		data.UIDValidity = current.UIDValidity

		unseen, err := s.backend.db.FindOneMessage(bson.M{"folderID": folder.ID, "flags": bson.M{"$ne": string(imap.FlagSeen)}}, findFirstByUID())

		if err != nil {
			return err
		}

		if unseen != nil {
			data.FirstUnseenSeqNum = store.SeqNum(uids, unseen.UID)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	s.selected = &selection{folder: folder, tracker: tracker, readOnly: options.ReadOnly}

	return data, nil
}

// flags are the system flags and every keyword used in a folder
func (s *session) flags(folderID string) ([]imap.Flag, error) {
	flags := []imap.Flag{imap.FlagSeen, imap.FlagAnswered, imap.FlagFlagged, imap.FlagDeleted, imap.FlagDraft}

	values, err := s.backend.db.Distinct(database.CollectionMessages, "flags", bson.M{"folderID": folderID})

	if err != nil {
		return nil, err
	}

	for _, value := range values {
		flag, ok := value.StringValueOK()

		if ok && !strings.HasPrefix(flag, `\`) {
			flags = append(flags, imap.Flag(flag))
		}
	}

	return flags, nil
}

func (s *session) Unselect() error {
	if s.selected != nil {
		s.backend.store.Unselect(s.selected.folder.ID, s.selected.tracker)
		s.selected = nil
	}

	return nil
}

func (s *session) Create(name string, options *imap.CreateOptions) error {
	var specialUse imap.MailboxAttr

	if options != nil && len(options.SpecialUse) > 0 {
		specialUse = options.SpecialUse[0]
	}

	_, err := s.backend.store.CreateFolder(s.mailbox.ID, name, specialUse)

	if errors.Is(err, store.ErrFolderExists) {
		return &imap.Error{Type: imap.StatusResponseTypeNo, Code: imap.ResponseCodeAlreadyExists, Text: "The folder already exists"}
	}

	return err
}

func (s *session) Delete(name string) error {
	folder, err := s.folder(name)

	if err != nil {
		return err
	}

	if err = s.backend.store.DeleteFolder(folder); errors.Is(err, store.ErrFolderReserved) {
		return &imap.Error{Type: imap.StatusResponseTypeNo, Text: "INBOX cannot be deleted"}
	}

	return err
}

func (s *session) Rename(name, newName string, options *imap.RenameOptions) error {
	folder, err := s.folder(name)

	if err != nil {
		return err
	}

	err = s.backend.store.RenameFolder(folder, newName)

	switch {
	case errors.Is(err, store.ErrFolderExists):
		return &imap.Error{Type: imap.StatusResponseTypeNo, Code: imap.ResponseCodeAlreadyExists, Text: "A folder with that name already exists"}
	case errors.Is(err, store.ErrFolderReserved):
		return &imap.Error{Type: imap.StatusResponseTypeNo, Text: "INBOX cannot be renamed"}
	}

	return err
}

func (s *session) Subscribe(name string) error {
	folder, err := s.folder(name)

	if err != nil {
		return err
	}

	return s.backend.store.SetSubscribed(folder, true)
}

func (s *session) Unsubscribe(name string) error {
	folder, err := s.folder(name)

	if err != nil {
		return err
	}

	return s.backend.store.SetSubscribed(folder, false)
}

func (s *session) List(w *imapserver.ListWriter, ref string, patterns []string, options *imap.ListOptions) error {
	if len(patterns) < 1 {
		return w.WriteList(&imap.ListData{Attrs: []imap.MailboxAttr{imap.MailboxAttrNoSelect}, Delim: store.Delimiter})
	}

	folders, err := s.backend.db.FindManyFolders(bson.M{"mailboxID": s.mailbox.ID}, sortByName())

	if err != nil {
		return err
	}

	for _, folder := range folders {
		matched := false

		for _, pattern := range patterns {
			if imapserver.MatchList(folder.Name, store.Delimiter, ref, pattern) {
				matched = true

				break
			}
		}

		if !matched || (options.SelectSubscribed && !folder.Subscribed) || (options.SelectSpecialUse && len(folder.SpecialUse) < 1) {
			continue
		}

		data := imap.ListData{Mailbox: folder.Name, Delim: store.Delimiter}

		if hasChildren(folders, folder.Name) {
			data.Attrs = append(data.Attrs, imap.MailboxAttrHasChildren)
		} else {
			data.Attrs = append(data.Attrs, imap.MailboxAttrHasNoChildren)
		}

		if folder.Subscribed {
			data.Attrs = append(data.Attrs, imap.MailboxAttrSubscribed)
		}

		// Special uses are always listed, since many clients only find the Sent and Trash folders that way
		if len(folder.SpecialUse) > 0 {
			data.Attrs = append(data.Attrs, imap.MailboxAttr(folder.SpecialUse))
		}

		if options.ReturnStatus != nil {
			if data.Status, err = s.status(folder, options.ReturnStatus); err != nil {
				return err
			}
		}

		if err = w.WriteList(&data); err != nil {
			return err
		}
	}

	return nil
}

func hasChildren(folders []*database.FolderDocument, name string) bool {
	prefix := name + string(store.Delimiter)

	for _, folder := range folders {
		if strings.HasPrefix(folder.Name, prefix) {
			return true
		}
	}

	return false
}

func (s *session) Status(name string, options *imap.StatusOptions) (*imap.StatusData, error) {
	folder, err := s.folder(name)

	if err != nil {
		return nil, err
	}

	return s.status(folder, options)
}

func (s *session) status(folder *database.FolderDocument, options *imap.StatusOptions) (*imap.StatusData, error) {
	current, err := s.backend.db.FindOneFolder(bson.M{"_id": folder.ID})

	if err != nil {
		return nil, err
	}

	if current == nil {
		return nil, errNoSuchFolder
	}

	total, unread, deleted, size, err := s.backend.store.FolderStatus(folder.ID)

	if err != nil {
		return nil, err
	}

	data := &imap.StatusData{Mailbox: current.Name}

	if options.NumMessages {
		value := uint32(total)
		data.NumMessages = &value
	}

	if options.UIDNext {
		data.UIDNext = imap.UID(current.UIDNext)
	}

	if options.UIDValidity {
		data.UIDValidity = current.UIDValidity
	}

	if options.NumUnseen {
		value := uint32(unread)
		data.NumUnseen = &value
	}

	if options.NumDeleted {
		value := uint32(deleted)
		data.NumDeleted = &value
	}

	if options.Size {
		data.Size = &size
	}

	if options.NumRecent {
		value := uint32(0)
		data.NumRecent = &value
	}

	return data, nil
}

func (s *session) Append(name string, r imap.LiteralReader, options *imap.AppendOptions) (*imap.AppendData, error) {
	folder, err := s.backend.store.FindFolder(s.mailbox.ID, name)

	if err != nil {
		return nil, err
	}

	if folder == nil {
		return nil, errTryCreate
	}

	var buffer bytes.Buffer

	if _, err = buffer.ReadFrom(io.LimitReader(r, s.backend.maxMessageSize+1)); err != nil {
		return nil, err
	}

	if int64(buffer.Len()) > s.backend.maxMessageSize {
		return nil, &imap.Error{Type: imap.StatusResponseTypeNo, Code: imap.ResponseCodeTooBig, Text: "The message is too big"}
	}

	flags := make([]string, len(options.Flags))

	for i, flag := range options.Flags {
		flags[i] = string(flag)
	}

	msg, err := s.backend.store.Append(folder, buffer.Bytes(), store.AppendOptions{Flags: flags, Date: options.Time})

	if err != nil {
		return nil, err
	}

	return &imap.AppendData{UIDValidity: folder.UIDValidity, UID: imap.UID(msg.UID)}, nil
}

func (s *session) Poll(w *imapserver.UpdateWriter, allowExpunge bool) error {
	if s.selected == nil {
		return nil
	}

	return s.selected.tracker.Poll(w, allowExpunge)
}

func (s *session) Idle(w *imapserver.UpdateWriter, stop <-chan struct{}) error {
	if s.selected == nil {
		<-stop

		return nil
	}

	return s.selected.tracker.Idle(w, stop)
}

func (s *session) Expunge(w *imapserver.ExpungeWriter, uids *imap.UIDSet) error {
	if s.selected.readOnly {
		return errReadOnly
	}

	deleted, err := s.backend.db.FindManyMessages(bson.M{"folderID": s.selected.folder.ID, "flags": string(imap.FlagDeleted)}, projectUID())

	if err != nil {
		return err
	}

	expunge := make([]uint32, 0, len(deleted))

	for _, msg := range deleted {
		if uids == nil || uids.Contains(imap.UID(msg.UID)) {
			expunge = append(expunge, msg.UID)
		}
	}

	if len(expunge) < 1 {
		return nil
	}

	// The folder's tracker tells every session that has it selected, this one included, once the command ends
	return s.backend.store.Expunge(s.selected.folder.ID, expunge)
}

// resolve finds the messages of the selected folder a sequence or UID set refers to, in order. Messages the session
// has not been told about yet have no sequence number for it and are left out.
func (s *session) resolve(numSet imap.NumSet) ([]item, error) {
	var items []item

	err := s.backend.store.WithUIDs(s.selected.folder.ID, func(uids []uint32) {
		numSet = s.staticNumSet(numSet, uids)

		for i, uid := range uids {
			seqNum := s.selected.tracker.EncodeSeqNum(uint32(i + 1))

			if seqNum == 0 {
				continue
			}

			switch set := numSet.(type) {
			case imap.SeqSet:
				if !set.Contains(seqNum) {
					continue
				}
			case imap.UIDSet:
				if !set.Contains(imap.UID(uid)) {
					continue
				}
			}

			items = append(items, item{seqNum: seqNum, uid: uid})
		}
	})

	return items, err
}

// staticNumSet replaces the * in a set with the last sequence number or UID, and $ with the saved search result
func (s *session) staticNumSet(numSet imap.NumSet, uids []uint32) imap.NumSet {
	if imap.IsSearchRes(numSet) {
		return s.selected.searchRes
	}

	switch set := numSet.(type) {
	case imap.SeqSet:
		set = slices.Clone(set)
		last := uint32(len(uids))

		for i := range set {
			staticRange(&set[i].Start, &set[i].Stop, last)
		}

		return set
	case imap.UIDSet:
		set = slices.Clone(set)

		var last uint32

		if len(uids) > 0 {
			last = uids[len(uids)-1]
		}

		for i := range set {
			staticRange((*uint32)(&set[i].Start), (*uint32)(&set[i].Stop), last)
		}

		return set
	}

	return numSet
}

func staticRange(start, stop *uint32, last uint32) {
	dynamic := false

	if *start == 0 {
		*start = last
		dynamic = true
	}

	if *stop == 0 {
		*stop = last
		dynamic = true
	}

	if dynamic && *start > *stop {
		*start, *stop = *stop, *start
	}
}

func uidsOf(items []item) []uint32 {
	uids := make([]uint32, len(items))

	for i, it := range items {
		uids[i] = it.uid
	}

	return uids
}

func (s *session) Fetch(w *imapserver.FetchWriter, numSet imap.NumSet, options *imap.FetchOptions) error {
	items, err := s.resolve(numSet)

	if err != nil || len(items) < 1 {
		return err
	}

	markSeen := false

	for _, section := range options.BodySection {
		if !section.Peek {
			markSeen = !s.selected.readOnly
		}
	}

	if markSeen {
		if _, err = s.backend.store.UpdateFlags(s.selected.folder.ID, uidsOf(items), store.FlagsAdd, []string{string(imap.FlagSeen)}, nil); err != nil {
			return err
		}
	}

	messages, err := s.backend.db.FindManyMessages(bson.M{"folderID": s.selected.folder.ID, "uid": bson.M{"$in": uidsOf(items)}})

	if err != nil {
		return err
	}

	byUID := make(map[uint32]*database.MessageDocument, len(messages))

	for _, msg := range messages {
		byUID[msg.UID] = msg
	}

	needsData := options.Envelope || options.BodyStructure != nil || len(options.BodySection) > 0 || len(options.BinarySection) > 0 || len(options.BinarySectionSize) > 0

	for _, it := range items {
		msg, ok := byUID[it.uid]

		if !ok {
			continue
		}

		var raw []byte

		if needsData {
			if raw, err = s.backend.store.ReadMessage(msg); err != nil {
				return err
			}
		}

		if err = writeFetch(w.CreateMessage(it.seqNum), msg, raw, options); err != nil {
			return err
		}
	}

	return nil
}

func writeFetch(w *imapserver.FetchResponseWriter, msg *database.MessageDocument, raw []byte, options *imap.FetchOptions) error {
	w.WriteUID(imap.UID(msg.UID))

	if options.Flags {
		w.WriteFlags(store.IMAPFlags(msg.Flags))
	}

	if options.InternalDate {
		w.WriteInternalDate(msg.InternalDate)
	}

	if options.RFC822Size {
		w.WriteRFC822Size(msg.Size)
	}

	if options.Envelope {
		w.WriteEnvelope(envelope(raw))
	}

	if options.BodyStructure != nil {
		w.WriteBodyStructure(imapserver.ExtractBodyStructure(bytes.NewReader(raw)))
	}

	for _, section := range options.BodySection {
		data := imapserver.ExtractBodySection(bytes.NewReader(raw), section)
		writer := w.WriteBodySection(section, int64(len(data)))

		_, writeErr := writer.Write(data)
		closeErr := writer.Close()

		if writeErr != nil {
			return writeErr
		}

		if closeErr != nil {
			return closeErr
		}
	}

	for _, section := range options.BinarySection {
		data := imapserver.ExtractBinarySection(bytes.NewReader(raw), section)
		writer := w.WriteBinarySection(section, int64(len(data)))

		_, writeErr := writer.Write(data)
		closeErr := writer.Close()

		if writeErr != nil {
			return writeErr
		}

		if closeErr != nil {
			return closeErr
		}
	}

	for _, section := range options.BinarySectionSize {
		w.WriteBinarySectionSize(section, imapserver.ExtractBinarySectionSize(bytes.NewReader(raw), section))
	}

	return w.Close()
}

func envelope(raw []byte) *imap.Envelope {
	header, err := textproto.ReadHeader(bufioReader(raw))

	if err != nil {
		return nil
	}

	return imapserver.ExtractEnvelope(header)
}

func (s *session) Store(w *imapserver.FetchWriter, numSet imap.NumSet, flags *imap.StoreFlags, options *imap.StoreOptions) error {
	if s.selected.readOnly {
		return errReadOnly
	}

	items, err := s.resolve(numSet)

	if err != nil || len(items) < 1 {
		return err
	}

	operation := store.FlagsSet

	switch flags.Op {
	case imap.StoreFlagsAdd:
		operation = store.FlagsAdd
	case imap.StoreFlagsDel:
		operation = store.FlagsRemove
	}

	values := make([]string, len(flags.Flags))

	for i, flag := range flags.Flags {
		values[i] = string(flag)
	}

	messages, err := s.backend.store.UpdateFlags(s.selected.folder.ID, uidsOf(items), operation, values, s.selected.tracker)

	if err != nil || flags.Silent {
		return err
	}

	byUID := make(map[uint32]*database.MessageDocument, len(messages))

	for _, msg := range messages {
		byUID[msg.UID] = msg
	}

	for _, it := range items {
		if msg, ok := byUID[it.uid]; ok {
			if err = writeFetch(w.CreateMessage(it.seqNum), msg, nil, &imap.FetchOptions{Flags: true}); err != nil {
				return err
			}
		}
	}

	return nil
}

// destination finds the folder messages are copied or moved to
func (s *session) destination(name string) (*database.FolderDocument, error) {
	folder, err := s.backend.store.FindFolder(s.mailbox.ID, name)

	if err != nil {
		return nil, err
	}

	if folder == nil {
		return nil, errTryCreate
	}

	if folder.ID == s.selected.folder.ID {
		return nil, &imap.Error{Type: imap.StatusResponseTypeNo, Text: "The source and destination folders are the same"}
	}

	return folder, nil
}

func (s *session) Copy(numSet imap.NumSet, name string) (*imap.CopyData, error) {
	destination, err := s.destination(name)

	if err != nil {
		return nil, err
	}

	items, err := s.resolve(numSet)

	if err != nil {
		return nil, err
	}

	sourceUIDs, destinationUIDs, err := s.backend.store.Copy(s.selected.folder, destination, uidsOf(items))

	if err != nil || len(sourceUIDs) < 1 {
		return nil, err
	}

	return copyData(destination, sourceUIDs, destinationUIDs), nil
}

func (s *session) Move(w *imapserver.MoveWriter, numSet imap.NumSet, name string) error {
	if s.selected.readOnly {
		return errReadOnly
	}

	destination, err := s.destination(name)

	if err != nil {
		return err
	}

	items, err := s.resolve(numSet)

	if err != nil {
		return err
	}

	sourceUIDs, destinationUIDs, err := s.backend.store.Move(s.selected.folder, destination, uidsOf(items))

	if err != nil || len(sourceUIDs) < 1 {
		return err
	}

	// The expunges of the moved messages follow from the folder's tracker once the command ends
	return w.WriteCopyData(copyData(destination, sourceUIDs, destinationUIDs))
}

func copyData(destination *database.FolderDocument, sourceUIDs, destinationUIDs []uint32) *imap.CopyData {
	data := &imap.CopyData{UIDValidity: destination.UIDValidity}

	for i := range sourceUIDs {
		data.SourceUIDs.AddNum(imap.UID(sourceUIDs[i]))
		data.DestUIDs.AddNum(imap.UID(destinationUIDs[i]))
	}

	return data
}

func (s *session) Namespace() (*imap.NamespaceData, error) {
	return &imap.NamespaceData{Personal: []imap.NamespaceDescriptor{{Delim: store.Delimiter}}}, nil
}
