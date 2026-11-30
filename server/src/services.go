package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"time"

	"main/src/imapbackend"
	"main/src/pop3"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-smtp"
)

// serviceOrder is the order services are listed in on the settings page
var serviceOrder = []string{"https", "smtp", "submission", "submissions", "imap", "imaps", "pop3", "pop3s"}

// serviceStatus is whether a service is listening on its port
type serviceStatus struct {
	Name  string `json:"name"`
	Port  uint16 `json:"port"`
	Error string `json:"error"`
}

// serviceRegistry keeps track of the running mail services, to show their status and stop them
type serviceRegistry struct {
	mutex    sync.Mutex
	statuses map[string]*serviceStatus
	closers  []io.Closer
}

func (r *serviceRegistry) record(name string, port uint16, err error) {
	r.mutex.Lock()

	defer r.mutex.Unlock()

	status := &serviceStatus{Name: name, Port: port}

	if err != nil {
		status.Error = err.Error()

		slog.Error("Could not start a service", slog.String("service", name), slog.Int("port", int(port)), slog.String("error", err.Error()))
	}

	r.statuses[name] = status
}

func (r *serviceRegistry) add(closer io.Closer) {
	r.mutex.Lock()
	r.closers = append(r.closers, closer)
	r.mutex.Unlock()
}

// list returns the status of every service that has a port
func (r *serviceRegistry) list() []serviceStatus {
	r.mutex.Lock()

	defer r.mutex.Unlock()

	result := make([]serviceStatus, 0, len(r.statuses))

	for _, name := range serviceOrder {
		if status, ok := r.statuses[name]; ok {
			result = append(result, *status)
		}
	}

	return result
}

// closeAll stops the mail services
func (r *serviceRegistry) closeAll() {
	r.mutex.Lock()
	closers := r.closers
	r.closers = nil
	r.mutex.Unlock()

	for _, closer := range closers {
		closer.Close()
	}
}

// logAdapter passes the log lines of the SMTP and IMAP libraries to slog. They mostly report clients that disconnect
// or fail TLS handshakes, which is normal on the internet, so they are debug messages.
type logAdapter struct {
	service string
}

func (l logAdapter) Printf(format string, args ...any) {
	slog.Debug(fmt.Sprintf(format, args...), slog.String("service", l.service))
}

func (l logAdapter) Println(args ...any) {
	slog.Debug(fmt.Sprint(args...), slog.String("service", l.service))
}

// startServices starts listening for SMTP, IMAP and POP3 on their configured ports. A port that cannot be listened
// on is recorded and shown on the settings page rather than stopping the others.
func startServices() {
	c := currentConfig()
	tlsConfig := certManager.TLSConfig()

	inbound := newSMTPServer(c.Hostname, c.MaxMessageSize, tlsConfig, smtp.BackendFunc(newInboundSession), "smtp")
	submission := newSMTPServer(c.Hostname, c.MaxMessageSize, tlsConfig, smtp.BackendFunc(newSubmissionSession), "submission")

	listen("smtp", c.Ports.SMTP, nil, inbound.Serve)
	listen("submission", c.Ports.Submission, nil, submission.Serve)
	listen("submissions", c.Ports.Submissions, tlsConfig, submission.Serve)

	services.add(inbound)
	services.add(submission)

	imapServer := imapserver.New(&imapserver.Options{
		NewSession: imapbackend.New(db, mailStore, authenticateMailbox, c.MaxMessageSize).NewSession,
		Caps: imap.CapSet{
			imap.CapIMAP4rev1:   {},
			imap.CapNamespace:   {},
			imap.CapUIDPlus:     {},
			imap.CapMove:        {},
			imap.CapSpecialUse:  {},
			imap.CapListStatus:  {},
			imap.CapStatusSize:  {},
			imap.CapChildren:    {},
			imap.CapAppendLimit: {},
		},
		TLSConfig: tlsConfig,
		Logger:    logAdapter{"imap"},
	})

	listen("imap", c.Ports.IMAP, nil, imapServer.Serve)
	listen("imaps", c.Ports.IMAPS, tlsConfig, imapServer.Serve)

	services.add(imapServer)

	pop3Server := &pop3.Server{Authenticate: authenticatePOP3, TLSConfig: tlsConfig}

	listen("pop3", c.Ports.POP3, nil, func(listener net.Listener) error { return pop3Server.Serve(listener, false) })
	listen("pop3s", c.Ports.POP3S, tlsConfig, func(listener net.Listener) error { return pop3Server.Serve(listener, true) })

	services.add(pop3Server)
}

// restartServices restarts the mail services, after a change to the hostname they greet clients with
func restartServices() {
	services.closeAll()
	startServices()
}

// listen starts serving a service on a port, over TLS from the first byte when tlsConfig is given. A port of 0 leaves
// the service off.
func listen(name string, port uint16, tlsConfig *tls.Config, serve func(net.Listener) error) {
	if port == 0 {
		return
	}

	listener, err := net.Listen("tcp", listenAddress(port))

	services.record(name, port, err)

	if err != nil {
		return
	}

	if tlsConfig != nil {
		listener = tls.NewListener(listener, tlsConfig)
	}

	go func() {
		if err := serve(listener); err != nil {
			slog.Debug("A service stopped", slog.String("service", name), slog.String("error", err.Error()))
		}
	}()
}

func newSMTPServer(hostname string, maxMessageSize int64, tlsConfig *tls.Config, backend smtp.Backend, name string) *smtp.Server {
	server := smtp.NewServer(backend)
	server.Domain = hostname
	server.MaxMessageBytes = maxMessageSize
	server.MaxRecipients = maxRecipients
	server.ReadTimeout = 5 * time.Minute
	server.WriteTimeout = 5 * time.Minute
	server.TLSConfig = tlsConfig
	server.ErrorLog = logAdapter{name}

	return server
}
