package config

import (
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config is the server configuration, read from config.yml in the data directory. The setup wizard writes the file on
// first boot and the settings page updates it afterwards.
type Config struct {
	Hostname       string   `yaml:"hostname"`
	PublicIPv4     string   `yaml:"public_ipv4"`
	PublicIPv6     string   `yaml:"public_ipv6"`
	ListenAddress  string   `yaml:"listen_address"`
	Database       Database `yaml:"database"`
	Ports          Ports    `yaml:"ports"`
	MaxMessageSize int64    `yaml:"max_message_size"`
	ACME           ACME     `yaml:"acme"`
	DKIMSelector   string   `yaml:"dkim_selector"`

	// CheckForUpdates has Mailstead look for a new release on GitHub when it starts and every 12 hours after
	CheckForUpdates bool `yaml:"check_for_updates"`
}

type Database struct {
	URI  string `yaml:"uri"`
	Name string `yaml:"name"`
}

// Ports are the ports each service listens on. A port of 0 turns that service off.
type Ports struct {
	HTTP        uint16 `yaml:"http" json:"http"`
	HTTPS       uint16 `yaml:"https" json:"https"`
	SMTP        uint16 `yaml:"smtp" json:"smtp"`
	Submission  uint16 `yaml:"submission" json:"submission"`
	Submissions uint16 `yaml:"submissions" json:"submissions"`
	IMAP        uint16 `yaml:"imap" json:"imap"`
	IMAPS       uint16 `yaml:"imaps" json:"imaps"`
	POP3        uint16 `yaml:"pop3" json:"pop3"`
	POP3S       uint16 `yaml:"pop3s" json:"pop3s"`
}

// ACME is the certificate authority TLS certificates are requested from, Let's Encrypt by default
type ACME struct {
	Email        string `yaml:"email"`
	DirectoryURL string `yaml:"directory_url"`
}

// New returns a configuration with the default values, which a configuration file only needs to override
func New() *Config {
	return &Config{
		Database: Database{
			URI:  "mongodb://127.0.0.1:27017",
			Name: "mailstead",
		},
		Ports: Ports{
			HTTP:        80,
			HTTPS:       443,
			SMTP:        25,
			Submission:  587,
			Submissions: 465,
			IMAP:        143,
			IMAPS:       993,
			POP3:        110,
			POP3S:       995,
		},
		MaxMessageSize: 25 * 1024 * 1024,
		ACME: ACME{
			DirectoryURL: "https://acme-v02.api.letsencrypt.org/directory",
		},
		DKIMSelector:    "mailstead",
		CheckForUpdates: true,
	}
}

// ReadFile reads the configuration file over the defaults. Environment variables are applied even when the file does
// not exist yet, so the web port can be changed before the setup wizard has written it.
func (c *Config) ReadFile(file string) error {
	data, err := os.ReadFile(file)

	if err != nil {
		c.readEnvVars()

		return err
	}

	if err = yaml.Unmarshal(data, c); err != nil {
		return err
	}

	c.readEnvVars()

	return nil
}

// Save changes the configuration file: apply runs on the file's own values, without environment variable overrides,
// so those never end up in the file. The file is replaced atomically and only readable by its owner, since it holds
// the database connection string.
func Save(file string, apply func(*Config)) error {
	c := New()

	if data, err := os.ReadFile(file); err == nil {
		if err = yaml.Unmarshal(data, c); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	apply(c)

	data, err := yaml.Marshal(c)

	if err != nil {
		return err
	}

	if err = os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		return err
	}

	temporary := file + ".tmp"

	if err = os.WriteFile(temporary, data, 0o600); err != nil {
		return err
	}

	return os.Rename(temporary, file)
}

func (c *Config) readEnvVars() {
	if v := os.Getenv("MAILSTEAD_HOSTNAME"); len(v) > 0 {
		c.Hostname = v
	}

	if v := os.Getenv("MAILSTEAD_LISTEN_ADDRESS"); len(v) > 0 {
		c.ListenAddress = v
	}

	if v := os.Getenv("MAILSTEAD_DATABASE_URI"); len(v) > 0 {
		c.Database.URI = v
	}

	if v := os.Getenv("MAILSTEAD_DATABASE_NAME"); len(v) > 0 {
		c.Database.Name = v
	}

	if v := os.Getenv("MAILSTEAD_ACME_DIRECTORY_URL"); len(v) > 0 {
		c.ACME.DirectoryURL = v
	}

	ports := map[string]*uint16{
		"MAILSTEAD_HTTP_PORT":        &c.Ports.HTTP,
		"MAILSTEAD_HTTPS_PORT":       &c.Ports.HTTPS,
		"MAILSTEAD_SMTP_PORT":        &c.Ports.SMTP,
		"MAILSTEAD_SUBMISSION_PORT":  &c.Ports.Submission,
		"MAILSTEAD_SUBMISSIONS_PORT": &c.Ports.Submissions,
		"MAILSTEAD_IMAP_PORT":        &c.Ports.IMAP,
		"MAILSTEAD_IMAPS_PORT":       &c.Ports.IMAPS,
		"MAILSTEAD_POP3_PORT":        &c.Ports.POP3,
		"MAILSTEAD_POP3S_PORT":       &c.Ports.POP3S,
	}

	for name, port := range ports {
		v := os.Getenv(name)

		if len(v) < 1 {
			continue
		}

		value, err := strconv.ParseUint(v, 10, 16)

		if err != nil {
			panic(err)
		}

		*port = uint16(value)
	}
}
