package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"main/src/database"
	"main/src/message"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// addressField is a list of addresses in an API request, given as one string or an array of strings
type addressField []string

func (a *addressField) UnmarshalJSON(data []byte) error {
	var single string

	if err := json.Unmarshal(data, &single); err == nil {
		if len(strings.TrimSpace(single)) > 0 {
			*a = addressField{single}
		}

		return nil
	}

	var list []string

	if err := json.Unmarshal(data, &list); err != nil {
		return errors.New("addresses must be a string or an array of strings")
	}

	*a = list

	return nil
}

// addresses parses the field's addresses, which may have names, such as "Jane <jane@example.com>"
func (a addressField) addresses(field string) ([]database.Address, error) {
	result := make([]database.Address, 0, len(a))

	for _, value := range a {
		address, err := mail.ParseAddress(value)

		if err != nil {
			return nil, fmt.Errorf("%s: %q is not a valid email address", field, value)
		}

		result = append(result, database.Address{Name: address.Name, Address: strings.ToLower(address.Address)})
	}

	return result, nil
}

type apiAttachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Content     string `json:"content"`
}

type apiSendRequest struct {
	From        string          `json:"from"`
	To          addressField    `json:"to"`
	Cc          addressField    `json:"cc"`
	Bcc         addressField    `json:"bcc"`
	ReplyTo     addressField    `json:"reply_to"`
	Subject     string          `json:"subject"`
	Text        string          `json:"text"`
	HTML        string          `json:"html"`
	Attachments []apiAttachment `json:"attachments"`
}

// apiKeyOf finds the API key a request is made with, in its Authorization header as a bearer token
func apiKeyOf(r *http.Request) (*database.APIKeyDocument, error) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")

	if !ok || len(strings.TrimSpace(token)) < 1 {
		return nil, nil
	}

	return db.FindOneAPIKey(bson.M{"keyHash": hashToken(strings.TrimSpace(token))})
}

// markAPIKeyUsed records that an API key just sent an email, through the REST API or SMTP
func markAPIKeyUsed(key *database.APIKeyDocument) {
	db.UpdateOne(database.CollectionAPIKeys, bson.M{"_id": key.ID}, bson.M{"$set": bson.M{"lastUsedAt": time.Now()}})
}

// handlePostAPISend sends an email through the REST API, from any address of the API key's domain
func handlePostAPISend(w http.ResponseWriter, r *http.Request) {
	if !ready.Load() {
		writeError(w, http.StatusServiceUnavailable, "Mailstead has not been set up yet")

		return
	}

	key, err := apiKeyOf(r)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if key == nil {
		writeError(w, http.StatusUnauthorized, "Send a valid API key as a bearer token in the Authorization header")

		return
	}

	if ip := clientIP(r); !allowsIP(key.AllowedIPs, ip) {
		writeError(w, http.StatusForbidden, "This API key cannot be used from "+ip.String())

		return
	}

	domain, err := db.FindOneDomain(bson.M{"_id": key.DomainID})

	if err != nil || domain == nil {
		writeInternalServerError(w, errors.Join(err, errors.New("the API key's domain is missing")))

		return
	}

	maxSize := currentConfig().MaxMessageSize

	var body apiSendRequest

	decoder := json.NewDecoder(io.LimitReader(r.Body, maxSize*4/3+1024*1024))
	decoder.DisallowUnknownFields()

	if err = decoder.Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "The request body is not valid JSON: "+err.Error())

		return
	}

	from, err := mail.ParseAddress(body.From)

	if err != nil {
		writeError(w, http.StatusBadRequest, "from: give the sender's address, such as \"Example <hello@"+domain.Name+">\"")

		return
	}

	fromAddress := strings.ToLower(from.Address)

	if DomainOf(fromAddress) != domain.Name {
		writeError(w, http.StatusForbidden, "from: this API key can only send from addresses at "+domain.Name)

		return
	}

	compose := &message.Compose{
		From:    database.Address{Name: from.Name, Address: fromAddress},
		Subject: body.Subject,
		Text:    body.Text,
		HTML:    body.HTML,
	}

	var bcc []database.Address

	fields := []struct {
		name   string
		value  addressField
		target *[]database.Address
	}{
		{"to", body.To, &compose.To},
		{"cc", body.Cc, &compose.Cc},
		{"bcc", body.Bcc, &bcc},
		{"reply_to", body.ReplyTo, &compose.ReplyTo},
	}

	for _, field := range fields {
		if *field.target, err = field.value.addresses(field.name); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())

			return
		}
	}

	recipients, err := checkRecipients(addressesOf(compose.To, compose.Cc, bcc))

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	for i, attachment := range body.Attachments {
		data, err := base64.StdEncoding.DecodeString(attachment.Content)

		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("attachments[%d].content must be base64", i))

			return
		}

		if len(strings.TrimSpace(attachment.Filename)) < 1 {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("attachments[%d].filename is missing", i))

			return
		}

		compose.Attachments = append(compose.Attachments, message.ComposeAttachment{Filename: attachment.Filename, ContentType: attachment.ContentType, Data: data})
	}

	raw, messageID, err := message.Build(compose)

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if int64(len(raw)) > maxSize {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("The email is larger than the %d MB limit", maxSize/1024/1024))

		return
	}

	err = sendMessage(&outgoing{domain: domain, from: fromAddress, recipients: recipients, raw: raw, subject: compose.Subject, ip: clientIP(r)})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	markAPIKeyUsed(key)

	writeJSON(w, http.StatusAccepted, map[string]any{"message_id": messageID, "recipients": recipients})
}
