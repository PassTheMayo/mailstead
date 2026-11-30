// Package autoconfig describes a domain's mail server settings to the email apps that look them up by themselves from
// the email address being set up: Thunderbird and many other apps with Mozilla's autoconfig format, and Outlook with
// Microsoft's Autodiscover
package autoconfig

import (
	"encoding/xml"
	"errors"
	"io"
	"slices"
	"strings"

	"main/src/config"
)

const (
	protocolIMAP = "imap"
	protocolPOP3 = "pop3"
	protocolSMTP = "smtp"

	// outlookSchema is the Autodiscover response schema with IMAP, POP3 and SMTP settings. Other clients ask for other
	// schemas, such as ActiveSync's, which the server does not offer.
	outlookSchema = "http://schemas.microsoft.com/exchange/autodiscover/outlook/responseschema/2006a"
)

// server is one way for email apps to connect to the mail host
type server struct {
	protocol string
	port     uint16

	// starttls is TLS after the STARTTLS command, rather than from the first byte
	starttls bool
}

// servers lists the ways to connect that are turned on, in the order apps should prefer them: IMAP, then POP3, then
// SMTP for sending, each with TLS from the first byte before STARTTLS
func servers(ports config.Ports) []server {
	all := []server{
		{protocol: protocolIMAP, port: ports.IMAPS},
		{protocol: protocolIMAP, port: ports.IMAP, starttls: true},
		{protocol: protocolPOP3, port: ports.POP3S},
		{protocol: protocolPOP3, port: ports.POP3, starttls: true},
		{protocol: protocolSMTP, port: ports.Submissions},
		{protocol: protocolSMTP, port: ports.Submission, starttls: true},
	}

	return slices.DeleteFunc(all, func(s server) bool { return s.port == 0 })
}

type clientConfig struct {
	XMLName  xml.Name      `xml:"clientConfig"`
	Version  string        `xml:"version,attr"`
	Provider emailProvider `xml:"emailProvider"`
}

type emailProvider struct {
	ID               string          `xml:"id,attr"`
	Domain           string          `xml:"domain"`
	DisplayName      string          `xml:"displayName"`
	DisplayShortName string          `xml:"displayShortName"`
	Incoming         []mozillaServer `xml:"incomingServer"`
	Outgoing         []mozillaServer `xml:"outgoingServer"`
}

type mozillaServer struct {
	Type           string `xml:"type,attr"`
	Hostname       string `xml:"hostname"`
	Port           uint16 `xml:"port"`
	SocketType     string `xml:"socketType"`
	Authentication string `xml:"authentication"`
	Username       string `xml:"username"`
}

// Mozilla returns the settings of a domain's mailboxes, whose mail host is host, in Mozilla's autoconfig format
// (config-v1.1.xml). The username is a placeholder that apps replace with the email address being set up.
func Mozilla(domain, host string, ports config.Ports) ([]byte, error) {
	provider := emailProvider{ID: domain, Domain: domain, DisplayName: domain, DisplayShortName: domain}

	for _, s := range servers(ports) {
		entry := mozillaServer{
			Type:           s.protocol,
			Hostname:       host,
			Port:           s.port,
			SocketType:     "SSL",
			Authentication: "password-cleartext",
			Username:       "%EMAILADDRESS%",
		}

		if s.starttls {
			entry.SocketType = "STARTTLS"
		}

		if s.protocol == protocolSMTP {
			provider.Outgoing = append(provider.Outgoing, entry)
		} else {
			provider.Incoming = append(provider.Incoming, entry)
		}
	}

	return marshal(clientConfig{Version: "1.1", Provider: provider})
}

type autodiscoverRequest struct {
	XMLName xml.Name `xml:"Autodiscover"`
	Address string   `xml:"Request>EMailAddress"`
	Schema  string   `xml:"Request>AcceptableResponseSchema"`
}

// ParseAutodiscover reads an Autodiscover request and returns the email address it asks for the settings of. Requests
// for a response schema other than Outlook's are refused, as the server only has IMAP, POP3 and SMTP settings to give.
func ParseAutodiscover(body io.Reader) (string, error) {
	var request autodiscoverRequest

	if err := xml.NewDecoder(body).Decode(&request); err != nil {
		return "", errors.New("the request is not an Autodiscover request: " + err.Error())
	}

	if schema := strings.TrimSpace(request.Schema); len(schema) > 0 && schema != outlookSchema {
		return "", errors.New("only Outlook's response schema is offered, not " + schema)
	}

	return strings.TrimSpace(request.Address), nil
}

type autodiscoverResponse struct {
	XMLName  xml.Name        `xml:"http://schemas.microsoft.com/exchange/autodiscover/responseschema/2006 Autodiscover"`
	Response outlookResponse `xml:"http://schemas.microsoft.com/exchange/autodiscover/outlook/responseschema/2006a Response"`
}

type outlookResponse struct {
	AccountType string            `xml:"Account>AccountType"`
	Action      string            `xml:"Account>Action"`
	Protocols   []outlookProtocol `xml:"Account>Protocol"`
}

type outlookProtocol struct {
	Type           string `xml:"Type"`
	Server         string `xml:"Server"`
	Port           uint16 `xml:"Port"`
	LoginName      string `xml:"LoginName"`
	DomainRequired string `xml:"DomainRequired"`
	SPA            string `xml:"SPA"`
	Encryption     string `xml:"Encryption"`
	AuthRequired   string `xml:"AuthRequired"`
}

// Autodiscover returns the settings of the mailbox with address, whose mail host is host, as an Autodiscover response
// in Outlook's schema. Outlook takes one way to read email and one to send it, so only the preferred of each is given.
func Autodiscover(address, host string, ports config.Ports) ([]byte, error) {
	response := outlookResponse{AccountType: "email", Action: "settings"}
	added := map[bool]bool{}

	for _, s := range servers(ports) {
		sending := s.protocol == protocolSMTP

		if added[sending] {
			continue
		}

		added[sending] = true

		protocol := outlookProtocol{
			Type:           strings.ToUpper(s.protocol),
			Server:         host,
			Port:           s.port,
			LoginName:      address,
			DomainRequired: "off",
			SPA:            "off",
			Encryption:     "SSL",
			AuthRequired:   "on",
		}

		if s.starttls {
			protocol.Encryption = "TLS"
		}

		response.Protocols = append(response.Protocols, protocol)
	}

	return marshal(autodiscoverResponse{Response: response})
}

func marshal(document any) ([]byte, error) {
	data, err := xml.MarshalIndent(document, "", "    ")

	if err != nil {
		return nil, err
	}

	return append([]byte(xml.Header), data...), nil
}
