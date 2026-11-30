package main

import (
	"io"
	"net/http"
	"strings"

	"main/src/autoconfig"
	"main/src/database"
	"main/src/dnscheck"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// maxAutodiscoverRequestSize is the largest Autodiscover request read; real ones are a few hundred bytes
const maxAutodiscoverRequestSize = 64 * 1024

// handleGetAutoconfig answers Thunderbird and the other email apps that look up a domain's settings in Mozilla's
// autoconfig format, at autoconfig.<domain>/mail/config-v1.1.xml or <domain>/.well-known/autoconfig/mail/config-v1.1.xml.
// They usually give the email address being set up in the emailaddress parameter; without it, the domain is the one
// whose name they looked up.
func handleGetAutoconfig(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(requestHost(r), dnscheck.RecordAutoconfig+".")

	if value := r.URL.Query().Get("emailaddress"); len(value) > 0 {
		address, err := NormalizeAddress(value)

		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())

			return
		}

		name = DomainOf(address)
	}

	domain := findAutoconfigDomain(w, name)

	if domain == nil {
		return
	}

	data, err := autoconfig.Mozilla(domain.Name, dnscheck.MailHost(domain.Name), currentConfig().Ports)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeXML(w, data)
}

// handlePostAutodiscover answers Outlook, which posts the email address being set up to
// autodiscover.<domain>/autodiscover/autodiscover.xml
func handlePostAutodiscover(w http.ResponseWriter, r *http.Request) {
	value, err := autoconfig.ParseAutodiscover(io.LimitReader(r.Body, maxAutodiscoverRequestSize))

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	address, err := NormalizeAddress(value)

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	domain := findAutoconfigDomain(w, DomainOf(address))

	if domain == nil {
		return
	}

	data, err := autoconfig.Autodiscover(address, dnscheck.MailHost(domain.Name), currentConfig().Ports)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeXML(w, data)
}

// findAutoconfigDomain looks up the domain an email app asks for the settings of, responding with an error when it is
// not one of this server's
func findAutoconfigDomain(w http.ResponseWriter, name string) *database.DomainDocument {
	if !ready.Load() {
		writeError(w, http.StatusServiceUnavailable, "Mailstead has not been set up yet")

		return nil
	}

	domain, err := db.FindOneDomain(bson.M{"name": name})

	if err != nil {
		writeInternalServerError(w, err)

		return nil
	}

	if domain == nil {
		writeError(w, http.StatusNotFound, "This server does not handle email for "+name)

		return nil
	}

	return domain
}
