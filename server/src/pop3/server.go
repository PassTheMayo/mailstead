package pop3

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// idleTimeout is how long a client may be silent, at least the 10 minutes RFC 1939 asks for
	idleTimeout = 10 * time.Minute

	maxLineLength = 1024
)

// Message is a message of a POP3 session's mailbox. UID stays the same across sessions.
type Message struct {
	UID  string
	Size int64
}

// Mailbox is the mailbox a POP3 client signed in to
type Mailbox interface {
	// Messages lists the messages at the start of the session; the numbers the client uses are positions in the list
	Messages() ([]Message, error)
	// Read returns a message's data, and marks it as read
	Read(message Message) ([]byte, error)
	// Delete permanently deletes messages, when the client ends the session after marking them deleted
	Delete(messages []Message) error
}

// Authenticator checks a client's credentials, given the address it connects from
type Authenticator func(ip net.IP, username, password string) (Mailbox, error)

// Server serves mailboxes over POP3 (RFC 1939), with STLS (RFC 2595) on plain connections. Clients can only sign in
// over TLS.
type Server struct {
	Authenticate Authenticator
	TLSConfig    *tls.Config

	mutex     sync.Mutex
	listeners map[net.Listener]struct{}
	closed    bool
}

// Serve accepts connections from a listener. implicitTLS tells whether the listener already speaks TLS (port 995).
func (s *Server) Serve(listener net.Listener, implicitTLS bool) error {
	s.mutex.Lock()

	if s.listeners == nil {
		s.listeners = make(map[net.Listener]struct{})
	}

	s.listeners[listener] = struct{}{}
	s.mutex.Unlock()

	for {
		connection, err := listener.Accept()

		if err != nil {
			s.mutex.Lock()
			closed := s.closed
			s.mutex.Unlock()

			if closed || errors.Is(err, net.ErrClosed) {
				return nil
			}

			return err
		}

		go s.handle(connection, implicitTLS)
	}
}

// Close stops accepting connections
func (s *Server) Close() error {
	s.mutex.Lock()

	defer s.mutex.Unlock()

	s.closed = true

	for listener := range s.listeners {
		listener.Close()
	}

	return nil
}

type session struct {
	server     *Server
	connection net.Conn
	reader     *bufio.Reader
	writer     *bufio.Writer
	secure     bool

	username string
	mailbox  Mailbox
	messages []Message
	deleted  map[int]bool
}

func (s *Server) handle(connection net.Conn, implicitTLS bool) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("POP3 session failed", slog.Any("error", r))
		}

		connection.Close()
	}()

	sess := &session{
		server:     s,
		connection: connection,
		reader:     bufio.NewReader(connection),
		writer:     bufio.NewWriter(connection),
		secure:     implicitTLS,
		deleted:    make(map[int]bool),
	}

	sess.reply("+OK Mailstead POP3 server ready")

	for {
		connection.SetReadDeadline(time.Now().Add(idleTimeout))

		line, err := sess.readLine()

		if err != nil {
			return
		}

		command, argument, _ := strings.Cut(line, " ")

		if !sess.handle(strings.ToUpper(command), strings.TrimSpace(argument)) {
			return
		}
	}
}

func (s *session) readLine() (string, error) {
	line, err := s.reader.ReadSlice('\n')

	if errors.Is(err, bufio.ErrBufferFull) || len(line) > maxLineLength {
		return "", errors.New("line too long")
	}

	if err != nil {
		return "", err
	}

	return strings.TrimRight(string(line), "\r\n"), nil
}

func (s *session) reply(format string, args ...any) {
	fmt.Fprintf(s.writer, format+"\r\n", args...)
	s.writer.Flush()
}

// handle runs a command and reports whether the session goes on
func (s *session) handle(command, argument string) bool {
	switch command {
	case "CAPA":
		s.capabilities()
	case "QUIT":
		s.quit()

		return false
	case "NOOP":
		s.reply("+OK")
	case "STLS":
		return s.startTLS()
	case "USER", "PASS", "AUTH":
		if s.mailbox != nil {
			s.reply("-ERR Already signed in")
		} else if !s.secure {
			s.reply("-ERR [AUTH] Sign-in needs a TLS connection; use STLS first")
		} else {
			s.authenticate(command, argument)
		}
	case "STAT", "LIST", "UIDL", "RETR", "TOP", "DELE", "RSET":
		if s.mailbox == nil {
			s.reply("-ERR Sign in first")
		} else {
			s.transaction(command, argument)
		}
	default:
		s.reply("-ERR Unknown command")
	}

	return true
}

func (s *session) capabilities() {
	lines := []string{"+OK Capabilities follow", "TOP", "UIDL", "RESP-CODES", "AUTH-RESP-CODE", "PIPELINING", "IMPLEMENTATION Mailstead"}

	if s.mailbox == nil {
		if s.secure {
			lines = append(lines, "USER", "SASL PLAIN")
		} else if s.server.TLSConfig != nil {
			lines = append(lines, "STLS")
		}
	}

	s.reply("%s\r\n.", strings.Join(lines, "\r\n"))
}

func (s *session) startTLS() bool {
	if s.secure || s.server.TLSConfig == nil {
		s.reply("-ERR TLS is not available")

		return true
	}

	s.reply("+OK Begin TLS negotiation")

	connection := tls.Server(s.connection, s.server.TLSConfig)
	connection.SetDeadline(time.Now().Add(time.Minute))

	if err := connection.Handshake(); err != nil {
		return false
	}

	connection.SetDeadline(time.Time{})

	s.connection = connection
	s.reader = bufio.NewReader(connection)
	s.writer = bufio.NewWriter(connection)
	s.secure = true

	return true
}

func (s *session) authenticate(command, argument string) {
	switch command {
	case "USER":
		if len(argument) < 1 {
			s.reply("-ERR Missing username")

			return
		}

		s.username = argument
		s.reply("+OK")
	case "PASS":
		if len(s.username) < 1 {
			s.reply("-ERR Send USER first")

			return
		}

		s.signIn(s.username, argument)
	case "AUTH":
		mechanism, initial, _ := strings.Cut(argument, " ")

		if !strings.EqualFold(mechanism, "PLAIN") {
			s.reply("-ERR Unsupported mechanism")

			return
		}

		if len(initial) < 1 {
			s.reply("+ ")

			line, err := s.readLine()

			if err != nil {
				return
			}

			initial = line
		}

		decoded, err := base64.StdEncoding.DecodeString(initial)
		parts := bytes.Split(decoded, []byte{0})

		if err != nil || len(parts) != 3 {
			s.reply("-ERR [AUTH] Invalid credentials")

			return
		}

		s.signIn(string(parts[1]), string(parts[2]))
	}
}

func (s *session) signIn(username, password string) {
	var ip net.IP

	if address, ok := s.connection.RemoteAddr().(*net.TCPAddr); ok {
		ip = address.IP
	}

	mailbox, err := s.server.Authenticate(ip, username, password)

	if err != nil || mailbox == nil {
		s.username = ""
		s.reply("-ERR [AUTH] Invalid credentials")

		return
	}

	messages, err := mailbox.Messages()

	if err != nil {
		s.reply("-ERR [SYS/TEMP] The mailbox could not be opened")

		return
	}

	s.mailbox = mailbox
	s.messages = messages
	s.reply("+OK Signed in, %d messages", len(messages))
}

// message finds a message by the number the client gave, leaving out messages marked deleted
func (s *session) message(argument string) (int, bool) {
	number, err := strconv.Atoi(argument)

	if err != nil || number < 1 || number > len(s.messages) || s.deleted[number] {
		s.reply("-ERR No such message")

		return 0, false
	}

	return number, true
}

func (s *session) transaction(command, argument string) {
	switch command {
	case "STAT":
		count, size := 0, int64(0)

		for i, msg := range s.messages {
			if !s.deleted[i+1] {
				count++
				size += msg.Size
			}
		}

		s.reply("+OK %d %d", count, size)
	case "LIST", "UIDL":
		value := func(number int) string {
			if command == "LIST" {
				return strconv.FormatInt(s.messages[number-1].Size, 10)
			}

			return s.messages[number-1].UID
		}

		if len(argument) > 0 {
			if number, ok := s.message(argument); ok {
				s.reply("+OK %d %s", number, value(number))
			}

			return
		}

		lines := []string{"+OK"}

		for i := range s.messages {
			if !s.deleted[i+1] {
				lines = append(lines, fmt.Sprintf("%d %s", i+1, value(i+1)))
			}
		}

		s.reply("%s\r\n.", strings.Join(lines, "\r\n"))
	case "RETR", "TOP":
		numberArgument, linesArgument, _ := strings.Cut(argument, " ")
		number, ok := s.message(numberArgument)

		if !ok {
			return
		}

		bodyLines := -1

		if command == "TOP" {
			value, err := strconv.Atoi(strings.TrimSpace(linesArgument))

			if err != nil || value < 0 {
				s.reply("-ERR Give the number of lines")

				return
			}

			bodyLines = value
		}

		data, err := s.mailbox.Read(s.messages[number-1])

		if err != nil {
			s.reply("-ERR [SYS/TEMP] The message could not be read")

			return
		}

		if bodyLines >= 0 {
			data = top(data, bodyLines)
		}

		s.writer.WriteString(fmt.Sprintf("+OK %d octets\r\n", len(data)))
		writeDotStuffed(s.writer, data)
		s.writer.WriteString(".\r\n")
		s.writer.Flush()
	case "DELE":
		if number, ok := s.message(argument); ok {
			s.deleted[number] = true
			s.reply("+OK Message %d deleted", number)
		}
	case "RSET":
		s.deleted = make(map[int]bool)
		s.reply("+OK")
	}
}

// quit deletes the messages marked deleted, when signed in, and ends the session
func (s *session) quit() {
	if s.mailbox == nil || len(s.deleted) < 1 {
		s.reply("+OK Goodbye")

		return
	}

	deleted := make([]Message, 0, len(s.deleted))

	for number := range s.deleted {
		deleted = append(deleted, s.messages[number-1])
	}

	if err := s.mailbox.Delete(deleted); err != nil {
		s.reply("-ERR [SYS/TEMP] Some messages could not be deleted")

		return
	}

	s.reply("+OK Goodbye")
}

// top returns a message's headers and the first lines of its body
func top(data []byte, lines int) []byte {
	end := bytes.Index(data, []byte("\r\n\r\n"))
	separator := 4

	if end < 0 {
		end = bytes.Index(data, []byte("\n\n"))
		separator = 2
	}

	if end < 0 {
		return data
	}

	result := append([]byte{}, data[:end+separator]...)
	body := data[end+separator:]

	for i := 0; i < lines && len(body) > 0; i++ {
		next := bytes.IndexByte(body, '\n')

		if next < 0 {
			result = append(result, body...)

			break
		}

		result = append(result, body[:next+1]...)
		body = body[next+1:]
	}

	return result
}

// writeDotStuffed writes a message for a multi-line response: lines end in CRLF and lines starting with a dot get
// another one
func writeDotStuffed(writer *bufio.Writer, data []byte) {
	for len(data) > 0 {
		next := bytes.IndexByte(data, '\n')

		var line []byte

		if next < 0 {
			line, data = data, nil
		} else {
			line, data = data[:next], data[next+1:]
		}

		line = bytes.TrimSuffix(line, []byte("\r"))

		if len(line) > 0 && line[0] == '.' {
			writer.WriteByte('.')
		}

		writer.Write(line)
		writer.WriteString("\r\n")
	}
}
