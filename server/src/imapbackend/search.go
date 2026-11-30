package imapbackend

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"time"

	"main/src/database"
	"main/src/store"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	gomessage "github.com/emersion/go-message"
	"github.com/emersion/go-message/mail"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func (s *session) Search(kind imapserver.NumKind, criteria *imap.SearchCriteria, options *imap.SearchOptions) (*imap.SearchData, error) {
	all, err := s.resolve(imap.SeqSet{{Start: 1, Stop: 0}})

	if err != nil {
		return nil, err
	}

	s.staticCriteria(criteria, all)

	messages, err := s.backend.db.FindManyMessages(bson.M{"folderID": s.selected.folder.ID})

	if err != nil {
		return nil, err
	}

	byUID := make(map[uint32]*database.MessageDocument, len(messages))

	for _, msg := range messages {
		byUID[msg.UID] = msg
	}

	var (
		data   imap.SearchData
		seqSet imap.SeqSet
		uidSet imap.UIDSet
	)

	for _, it := range all {
		msg, ok := byUID[it.uid]

		if !ok {
			continue
		}

		candidate := &candidate{session: s, msg: msg, seqNum: it.seqNum}

		if !candidate.matches(criteria) {
			continue
		}

		uidSet.AddNum(imap.UID(it.uid))

		num := it.seqNum

		if kind == imapserver.NumKindUID {
			num = it.uid
		} else {
			seqSet.AddNum(it.seqNum)
		}

		if data.Min == 0 || num < data.Min {
			data.Min = num
		}

		if num > data.Max {
			data.Max = num
		}

		data.Count++
	}

	if kind == imapserver.NumKindUID {
		data.All = uidSet
	} else {
		data.All = seqSet
	}

	if options.ReturnSave {
		s.selected.searchRes = uidSet
	}

	return &data, nil
}

// staticCriteria replaces * and $ in a search's sequence and UID sets, as for any other command
func (s *session) staticCriteria(criteria *imap.SearchCriteria, all []item) {
	uids := uidsOf(all)

	seqNums := make([]imap.SeqSet, 0, len(criteria.SeqNum))

	for _, seqSet := range criteria.SeqNum {
		switch set := s.staticNumSet(seqSet, uids).(type) {
		case imap.SeqSet:
			seqNums = append(seqNums, set)
		case imap.UIDSet:
			criteria.UID = append(criteria.UID, set)
		}
	}

	criteria.SeqNum = seqNums

	for i, uidSet := range criteria.UID {
		criteria.UID[i] = s.staticNumSet(uidSet, uids).(imap.UIDSet)
	}

	for i := range criteria.Not {
		s.staticCriteria(&criteria.Not[i], all)
	}

	for i := range criteria.Or {
		for j := range criteria.Or[i] {
			s.staticCriteria(&criteria.Or[i][j], all)
		}
	}
}

// candidate is a message being matched against search criteria. Its data is only read when a criterion needs the
// headers or text.
type candidate struct {
	session *session
	msg     *database.MessageDocument
	seqNum  uint32
	raw     []byte
	loaded  bool
}

func (c *candidate) data() []byte {
	if !c.loaded {
		c.raw, _ = c.session.backend.store.ReadMessage(c.msg)
		c.loaded = true
	}

	return c.raw
}

func (c *candidate) entity() *gomessage.Entity {
	entity, _ := gomessage.Read(bytes.NewReader(c.data()))

	if entity == nil {
		entity, _ = gomessage.New(gomessage.Header{}, bytes.NewReader(nil))
	}

	return entity
}

func (c *candidate) matches(criteria *imap.SearchCriteria) bool {
	for _, seqSet := range criteria.SeqNum {
		if !seqSet.Contains(c.seqNum) {
			return false
		}
	}

	for _, uidSet := range criteria.UID {
		if !uidSet.Contains(imap.UID(c.msg.UID)) {
			return false
		}
	}

	if !matchDate(c.msg.InternalDate, criteria.Since, criteria.Before) {
		return false
	}

	for _, flag := range criteria.Flag {
		if !store.HasFlag(c.msg.Flags, string(flag)) {
			return false
		}
	}

	for _, flag := range criteria.NotFlag {
		if store.HasFlag(c.msg.Flags, string(flag)) {
			return false
		}
	}

	if criteria.Larger != 0 && c.msg.Size <= criteria.Larger {
		return false
	}

	if criteria.Smaller != 0 && c.msg.Size >= criteria.Smaller {
		return false
	}

	if len(criteria.Header) > 0 {
		header := mail.Header{Header: c.entity().Header}

		for _, field := range criteria.Header {
			if !matchHeaderFields(header.FieldsByKey(field.Key), field.Value) {
				return false
			}
		}
	}

	if !criteria.SentSince.IsZero() || !criteria.SentBefore.IsZero() {
		if c.msg.Date == nil || !matchDate(*c.msg.Date, criteria.SentSince, criteria.SentBefore) {
			return false
		}
	}

	for _, text := range criteria.Text {
		if !matchEntity(c.entity(), text, true) {
			return false
		}
	}

	for _, body := range criteria.Body {
		if !matchEntity(c.entity(), body, false) {
			return false
		}
	}

	for _, not := range criteria.Not {
		if c.matches(&not) {
			return false
		}
	}

	for _, or := range criteria.Or {
		if !c.matches(&or[0]) && !c.matches(&or[1]) {
			return false
		}
	}

	return true
}

// matchDate compares the day of t, ignoring the time, with since (inclusive) and before (exclusive)
func matchDate(t, since, before time.Time) bool {
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)

	if !since.IsZero() && t.Before(since) {
		return false
	}

	if !before.IsZero() && !t.Before(before) {
		return false
	}

	return true
}

func matchHeaderFields(fields gomessage.HeaderFields, pattern string) bool {
	if len(pattern) < 1 {
		return fields.Len() > 0
	}

	pattern = strings.ToLower(pattern)

	for fields.Next() {
		value, _ := fields.Text()

		if strings.Contains(strings.ToLower(value), pattern) {
			return true
		}
	}

	return false
}

// matchEntity searches the text parts of a message, and its headers too when includeHeader is set
func matchEntity(entity *gomessage.Entity, pattern string, includeHeader bool) bool {
	if len(pattern) < 1 {
		return true
	}

	if includeHeader && matchHeaderFields(entity.Header.Fields(), pattern) {
		return true
	}

	if reader := entity.MultipartReader(); reader != nil {
		for {
			part, err := reader.NextPart()

			if err != nil {
				return false
			}

			if matchEntity(part, pattern, includeHeader) {
				return true
			}
		}
	}

	contentType, _, err := entity.Header.ContentType()

	if err != nil || (!strings.HasPrefix(contentType, "text/") && !strings.HasPrefix(contentType, "message/")) {
		return false
	}

	data, err := io.ReadAll(entity.Body)

	if err != nil {
		return false
	}

	return bytes.Contains(bytes.ToLower(data), bytes.ToLower([]byte(pattern)))
}

func bufioReader(raw []byte) *bufio.Reader {
	return bufio.NewReader(bytes.NewReader(raw))
}

func findFirstByUID() options.Lister[options.FindOneOptions] {
	return options.FindOne().SetSort(bson.D{{Key: "uid", Value: 1}}).SetProjection(bson.M{"uid": 1})
}

func sortByName() options.Lister[options.FindOptions] {
	return options.Find().SetSort(bson.D{{Key: "name", Value: 1}})
}

func projectUID() options.Lister[options.FindOptions] {
	return options.Find().SetProjection(bson.M{"uid": 1})
}
