package main

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"

	"main/src/config"
	"main/src/database"
	"main/src/dnscheck"
)

func settingsResponse() map[string]any {
	c := currentConfig()

	hostnameCertificate.Lock()
	certificate := hostnameCertificate.CertificateStatus
	hostnameCertificate.Unlock()

	return map[string]any{
		"hostname":         c.Hostname,
		"public_ipv4":      c.PublicIPv4,
		"public_ipv6":      c.PublicIPv6,
		"acme_email":       c.ACME.Email,
		"dkim_selector":    c.DKIMSelector,
		"max_message_size": c.MaxMessageSize,
		"ports":            c.Ports,
		"services":         services.list(),
		"certificate":      certificate,
		"data_dir":         dataDir,
		"version":          version,
	}
}

func handleGetSettings(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	writeJSON(w, http.StatusOK, settingsResponse())
}

func handlePatchSettings(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	var body setupServer

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	hostname, err := NormalizeDomain(body.Hostname)

	if err != nil {
		writeError(w, http.StatusBadRequest, "Enter a valid hostname, such as mail.example.com")

		return
	}

	ipv4 := net.ParseIP(strings.TrimSpace(body.PublicIPv4))

	if ipv4 == nil || ipv4.To4() == nil {
		writeError(w, http.StatusBadRequest, "Enter the server's public IPv4 address")

		return
	}

	ipv6 := ""

	if value := strings.TrimSpace(body.PublicIPv6); len(value) > 0 {
		parsed := net.ParseIP(value)

		if parsed == nil || parsed.To4() != nil {
			writeError(w, http.StatusBadRequest, "Enter a valid public IPv6 address, or leave it empty")

			return
		}

		ipv6 = parsed.String()
	}

	acmeEmail := ""

	if value := strings.TrimSpace(body.ACMEEmail); len(value) > 0 {
		if acmeEmail, err = NormalizeAddress(value); err != nil {
			writeError(w, http.StatusBadRequest, "Enter a valid email address for certificate notices, or leave it empty")

			return
		}
	}

	previousHostname := currentConfig().Hostname

	err = config.Save(configFile(), func(c *config.Config) {
		c.Hostname = hostname
		c.PublicIPv4 = ipv4.String()
		c.PublicIPv6 = ipv6
		c.ACME.Email = acmeEmail
	})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	confMutex.Lock()
	err = conf.ReadFile(configFile())
	confMutex.Unlock()

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if hostname != previousHostname {
		certManager.SetHostname(hostname)

		hostnameCertificate.Lock()
		hostnameCertificate.CertificateStatus = database.CertificateStatus{Status: database.CertificateStatusNone}
		hostnameCertificate.Unlock()

		// The mail services greet clients with the hostname
		restartServices()
	}

	writeJSON(w, http.StatusOK, settingsResponse())
}

func handlePostSettingsChecks(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)

	defer cancel()

	writeJSON(w, http.StatusOK, dnscheck.CheckServer(ctx, resolver, dnsServer()))
}

func handlePostSettingsCertificate(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	issueHostnameCertificate()

	writeJSON(w, http.StatusOK, settingsResponse())
}
