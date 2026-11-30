package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/idna"
)

const (
	// maxJSONBodySize is the largest JSON request body accepted, besides email sends, which have their own limit
	maxJSONBodySize = 1024 * 1024

	pageSize = 50
)

var (
	// localPartPattern matches the local parts of mailbox addresses that can be created: letters, digits and . _ - +
	// without a dot at either end or two in a row
	localPartPattern = regexp.MustCompile(`^[a-z0-9_+-]+(\.[a-z0-9_+-]+)*$`)

	// domainLabelPattern matches one label of a domain name
	domainLabelPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

	// usernamePattern matches administrator usernames
	usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,32}$`)
)

// userError is an error message meant for whoever made the request, shown to them as it is
type userError string

func (e userError) Error() string {
	return string(e)
}

// RandomHexString returns byteLength random bytes as hex
func RandomHexString(byteLength int) string {
	data := make([]byte, byteLength)

	if _, err := rand.Read(data); err != nil {
		panic(err)
	}

	return hex.EncodeToString(data)
}

// RandomCode returns a random code of letters and digits that cannot be mistaken for each other, in groups of four
func RandomCode(length int) string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

	var builder strings.Builder

	for i := 0; i < length; i++ {
		if i > 0 && i%4 == 0 {
			builder.WriteByte('-')
		}

		index, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))

		if err != nil {
			panic(err)
		}

		builder.WriteByte(alphabet[index.Int64()])
	}

	return builder.String()
}

// hashToken returns the SHA-256 hash of a secret token as hex, which is what gets stored
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// NormalizeDomain lowercases a domain name and converts it to its ASCII form, or returns an error when it is not a
// valid domain name
func NormalizeDomain(value string) (string, error) {
	value = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(value)), ".")

	ascii, err := idna.Lookup.ToASCII(value)

	if err != nil {
		return "", userError("Enter a valid domain name, such as example.com")
	}

	labels := strings.Split(ascii, ".")

	if len(labels) < 2 || len(ascii) > 253 {
		return "", userError("Enter a valid domain name, such as example.com")
	}

	for _, label := range labels {
		if !domainLabelPattern.MatchString(label) {
			return "", userError("Enter a valid domain name, such as example.com")
		}
	}

	return ascii, nil
}

// NormalizeAddress lowercases an email address, or returns an error when it is not a plain address
func NormalizeAddress(value string) (string, error) {
	address, err := mail.ParseAddress(strings.TrimSpace(value))

	if err != nil || address.Name != "" || !strings.Contains(address.Address, "@") {
		return "", userError("Enter a valid email address")
	}

	return strings.ToLower(address.Address), nil
}

// DomainOf returns the domain of an email address
func DomainOf(address string) string {
	return strings.ToLower(address[strings.LastIndex(address, "@")+1:])
}

// clientIP is the address a request comes from
func clientIP(r *http.Request) net.IP {
	host, _, err := net.SplitHostPort(r.RemoteAddr)

	if err != nil {
		return nil
	}

	return net.ParseIP(host)
}

// requestHost is the name a web request was made to, without its port
func requestHost(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.Host)

	if err != nil {
		host = r.Host
	}

	return strings.ToLower(strings.TrimSuffix(host, "."))
}

// readJSON decodes a request's JSON body, rejecting unknown fields so mistakes in API calls are noticed
func readJSON(r *http.Request, out any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxJSONBodySize))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(out); err != nil {
		return userError("The request body is not valid JSON: " + err.Error())
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	data, err := json.Marshal(value)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(data)
}

// writeXML responds with an XML document, for the email apps that look up a domain's settings
func writeXML(w http.ResponseWriter, data []byte) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

// writeError responds with an error message the web interface shows as it is
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// writeUserError responds with the message of a userError, and with an internal server error to any other error
func writeUserError(w http.ResponseWriter, err error) {
	if _, ok := err.(userError); ok {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	writeInternalServerError(w, err)
}

func writeInternalServerError(w http.ResponseWriter, err error) {
	slog.Error("Failed to handle request", slog.String("error", err.Error()))

	writeError(w, http.StatusInternalServerError, "Something went wrong on the server. Check its logs for details.")
}

// pageNumber reads the page query parameter, starting at 1
func pageNumber(r *http.Request) int64 {
	page, err := strconv.ParseInt(r.URL.Query().Get("page"), 10, 64)

	if err != nil || page < 1 {
		return 1
	}

	return page
}

// Page is one page of a list
type Page[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int64 `json:"page"`
	PageSize int64 `json:"page_size"`
}
