package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"main/src/certs"
	"main/src/config"
	"main/src/database"
	"main/src/dnscheck"
	"main/src/srs"
	"main/src/store"
)

// version is set at build time with -ldflags "-X main.version=..."
var version = "dev"

var (
	dataDir   string
	conf      = config.New()
	confMutex sync.RWMutex
	db        = database.New()

	// ready is set once the server is configured, connected to the database and running its mail services
	ready atomic.Bool

	// setupCode must be entered in the setup wizard, so only whoever can read the server's logs or files can set it up
	setupCode string

	// setupMutex stops the setup wizard from finishing twice at once
	setupMutex sync.Mutex

	mailStore   *store.Store
	certManager *certs.Manager
	srsRewriter *srs.Rewriter
	resolver    = dnscheck.NewResolver()
	services    = &serviceRegistry{statuses: make(map[string]*serviceStatus)}
	httpServer  *http.Server
	httpsServer *http.Server
)

func main() {
	flag.StringVar(&dataDir, "dir", defaultDataDir(), "the directory holding the configuration, TLS certificates and DKIM keys")
	showVersion := flag.Bool("version", false, "print the version and exit")
	upgradeMode := flag.Bool("upgrade", false, "install the latest release and restart Mailstead; run as root by mailstead-upgrade.service")

	flag.Parse()

	if *showVersion {
		fmt.Println(version)

		return
	}

	if v := os.Getenv("MAILSTEAD_DIR"); len(v) > 0 && !isFlagSet("dir") {
		dataDir = v
	}

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	if *upgradeMode {
		os.Exit(runUpgrade())
	}

	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		slog.Error("Could not create the data directory; run Mailstead as root or give it a directory it can write to with -dir", slog.String("dir", dataDir), slog.String("error", err.Error()))
		os.Exit(1)
	}

	err := conf.ReadFile(configFile())

	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Error("Could not read the configuration file", slog.String("file", configFile()), slog.String("error", err.Error()))
		os.Exit(1)
	}

	configured := err == nil

	httpServer = &http.Server{
		Addr:              listenAddress(conf.Ports.HTTP),
		Handler:           recoverHandler(httpHandler()),
		ReadHeaderTimeout: 10 * time.Second,
	}

	listener, err := net.Listen("tcp", httpServer.Addr)

	if err != nil {
		slog.Error("Could not start the web server", slog.String("address", httpServer.Addr), slog.String("error", err.Error()))
		os.Exit(1)
	}

	go func() {
		if err := httpServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("The web server stopped", slog.String("error", err.Error()))
		}
	}()

	if configured {
		if err = start(); err != nil {
			slog.Error("Could not start Mailstead", slog.String("error", err.Error()))
			os.Exit(1)
		}

		slog.Info("Mailstead is running", slog.String("version", version), slog.String("hostname", conf.Hostname), slog.String("web", "http://"+displayAddress(conf.Ports.HTTP)))
	} else {
		if err = beginSetup(); err != nil {
			slog.Error("Could not prepare the setup wizard", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}

	s := make(chan os.Signal, 1)
	signal.Notify(s, os.Interrupt, syscall.SIGTERM)
	<-s

	slog.Info("Shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer cancel()

	httpServer.Shutdown(ctx)

	if httpsServer != nil {
		httpsServer.Shutdown(ctx)
	}

	services.closeAll()

	if ready.Load() {
		db.Close()
	}
}

// beginSetup creates the code the setup wizard asks for and shows where to find it
func beginSetup() error {
	setupCode = RandomCode(8)

	if err := os.WriteFile(setupCodeFile(), []byte(setupCode+"\n"), 0o600); err != nil {
		return err
	}

	slog.Info(
		"Mailstead is not set up yet. Open the web interface and enter the setup code to begin.",
		slog.String("web", "http://"+displayAddress(conf.Ports.HTTP)),
		slog.String("setup_code", setupCode),
		slog.String("setup_code_file", setupCodeFile()),
	)

	return nil
}

// start connects to the database and starts the mail services, when the server starts already configured
func start() error {
	if err := db.Connect(conf.Database.URI, conf.Database.Name); err != nil {
		return fmt.Errorf("could not connect to MongoDB: %w", err)
	}

	if err := db.Migrate(version); err != nil {
		return fmt.Errorf("could not migrate the database: %w", err)
	}

	return startServer()
}

// startServer starts the mail services once connected to the database
func startServer() error {
	if err := db.EnsureIndexes(); err != nil {
		return fmt.Errorf("could not create the database indexes: %w", err)
	}

	manager, err := certs.New(filepath.Join(dataDir, "certs"), conf.Hostname, conf.ACME.Email, conf.ACME.DirectoryURL)

	if err != nil {
		return fmt.Errorf("could not prepare TLS certificates: %w", err)
	}

	rewriter, err := srs.Load(srsKeyFile())

	if err != nil {
		return fmt.Errorf("could not prepare the SRS key for forwarding email: %w", err)
	}

	certManager = manager
	srsRewriter = rewriter
	mailStore = store.New(db)

	loadCertificates()
	startServices()
	startHTTPS()

	go runQueue()
	go runMaintenance()
	go runUpdateChecks()

	ready.Store(true)

	return nil
}

// startHTTPS serves the web interface over HTTPS, with the certificates of the hostname and the domains' mail hosts
func startHTTPS() {
	if conf.Ports.HTTPS == 0 {
		return
	}

	httpsServer = &http.Server{
		Addr:              listenAddress(conf.Ports.HTTPS),
		Handler:           recoverHandler(router()),
		TLSConfig:         certManager.HTTPSConfig(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	listener, err := net.Listen("tcp", httpsServer.Addr)

	services.record("https", conf.Ports.HTTPS, err)

	if err != nil {
		return
	}

	go httpsServer.ServeTLS(listener, "", "")
}

func defaultDataDir() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(os.Getenv("ProgramData"), "Mailstead")
	}

	return "/etc/mailstead"
}

func isFlagSet(name string) bool {
	set := false

	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})

	return set
}

func configFile() string {
	return filepath.Join(dataDir, "config.yml")
}

func setupCodeFile() string {
	return filepath.Join(dataDir, "setup-code")
}

func dkimKeyFile(domain string) string {
	return filepath.Join(dataDir, "dkim", domain+".pem")
}

// srsKeyFile holds the secret that the SRS addresses of forwarded email are signed with
func srsKeyFile() string {
	return filepath.Join(dataDir, "srs.key")
}

// upgradeRequestFile is written by the web interface to ask for an upgrade, which systemd starts once it exists
func upgradeRequestFile() string {
	return filepath.Join(dataDir, "upgrade-request")
}

// upgradeStatusFile is where the upgrade process reports how it is going, for the web interface
func upgradeStatusFile() string {
	return filepath.Join(dataDir, "upgrade-status")
}

func listenAddress(port uint16) string {
	return net.JoinHostPort(conf.ListenAddress, strconv.Itoa(int(port)))
}

// displayAddress is where to open the web interface, for the logs
func displayAddress(port uint16) string {
	host := conf.ListenAddress

	if len(host) < 1 {
		host = "<server address>"
	}

	if port == 80 {
		return host
	}

	return net.JoinHostPort(host, strconv.Itoa(int(port)))
}

// currentConfig returns a copy of the configuration, which the settings page can change while the server runs
func currentConfig() config.Config {
	confMutex.RLock()

	defer confMutex.RUnlock()

	return *conf
}

// dnsServer is what the DNS records and checks are worked out from
func dnsServer() dnscheck.Server {
	c := currentConfig()

	return dnscheck.Server{Hostname: c.Hostname, IPv4: c.PublicIPv4, IPv6: c.PublicIPv6, DKIMSelector: c.DKIMSelector}
}
