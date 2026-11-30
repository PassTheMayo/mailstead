package srs

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// maxAge is how many days a rewritten address stays valid, for bounces that come back late
	maxAge = 21

	// hashLength is how many characters of the HMAC a rewritten address carries
	hashLength = 5

	// timestampAlphabet is base32, the characters the two-character timestamp is written with
	timestampAlphabet = "abcdefghijklmnopqrstuvwxyz234567"

	prefix = "SRS0="
)

// encoding writes hashes in lowercase base32, which survives mail servers that lowercase the addresses they are given
var encoding = base32.NewEncoding(strings.ToUpper(timestampAlphabet)).WithPadding(base32.NoPadding)

// Rewriter rewrites the envelope senders of forwarded email with the Sender Rewriting Scheme, so the servers it is
// forwarded to see an address of the forwarding domain, whose SPF record allows this server, and bounces come back
// here. A rewritten address is SRS0=hash=timestamp=domain=local@forwarding-domain; the hash, an HMAC of the rest,
// stops anyone else from making addresses this server would send bounces on from.
type Rewriter struct {
	secret []byte
}

func New(secret []byte) *Rewriter {
	return &Rewriter{secret: secret}
}

// Load returns a Rewriter with the secret kept in file, creating the file with a random secret when it does not exist
func Load(file string) (*Rewriter, error) {
	data, err := os.ReadFile(file)

	if errors.Is(err, os.ErrNotExist) {
		secret := make([]byte, 32)

		if _, err = rand.Read(secret); err != nil {
			return nil, err
		}

		if err = os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
			return nil, err
		}

		if err = os.WriteFile(file, []byte(hex.EncodeToString(secret)+"\n"), 0o600); err != nil {
			return nil, err
		}

		return New(secret), nil
	}

	if err != nil {
		return nil, err
	}

	secret, err := hex.DecodeString(strings.TrimSpace(string(data)))

	if err != nil || len(secret) < 16 {
		return nil, fmt.Errorf("%s does not hold a valid SRS secret", file)
	}

	return New(secret), nil
}

// Forward returns the address at domain that stands for sender, or false when sender is not a plain address
func (r *Rewriter) Forward(sender, domain string, now time.Time) (string, bool) {
	at := strings.LastIndex(sender, "@")

	if at < 1 || at == len(sender)-1 || strings.ContainsAny(sender, " \"<>") {
		return "", false
	}

	local, host := sender[:at], sender[at+1:]
	timestamp := encodeTimestamp(now)

	return prefix + r.hash(timestamp, host, local) + "=" + timestamp + "=" + host + "=" + local + "@" + domain, true
}

// Reverse returns the sender a rewritten address stands for, or false when it is not one this Rewriter made or it has
// expired
func (r *Rewriter) Reverse(address string, now time.Time) (string, bool) {
	at := strings.LastIndex(address, "@")

	if at < 0 || !strings.HasPrefix(strings.ToUpper(address[:at]), prefix) {
		return "", false
	}

	parts := strings.SplitN(address[len(prefix):at], "=", 4)

	if len(parts) != 4 || len(parts[2]) < 1 || len(parts[3]) < 1 {
		return "", false
	}

	hash, timestamp, host, local := strings.ToLower(parts[0]), strings.ToLower(parts[1]), parts[2], parts[3]

	if !hmac.Equal([]byte(hash), []byte(r.hash(timestamp, host, local))) {
		return "", false
	}

	age, ok := timestampAge(timestamp, now)

	if !ok || age > maxAge {
		return "", false
	}

	return local + "@" + host, true
}

// hash is the HMAC of an address's timestamp and original sender, ignoring case
func (r *Rewriter) hash(timestamp, host, local string) string {
	mac := hmac.New(sha256.New, r.secret)
	mac.Write([]byte(strings.ToLower(timestamp + "=" + host + "=" + local)))

	return strings.ToLower(encoding.EncodeToString(mac.Sum(nil)))[:hashLength]
}

// encodeTimestamp writes the day as two base32 characters, the days since the Unix epoch modulo 1024
func encodeTimestamp(now time.Time) string {
	day := now.Unix() / 86400 % 1024

	return string([]byte{timestampAlphabet[day>>5&31], timestampAlphabet[day&31]})
}

// timestampAge returns how many days old a timestamp is, allowing for it wrapping around every 1024 days
func timestampAge(timestamp string, now time.Time) (int64, bool) {
	if len(timestamp) != 2 {
		return 0, false
	}

	high, low := strings.IndexByte(timestampAlphabet, timestamp[0]), strings.IndexByte(timestampAlphabet, timestamp[1])

	if high < 0 || low < 0 {
		return 0, false
	}

	today := now.Unix() / 86400 % 1024

	return (today - int64(high<<5|low) + 1024) % 1024, true
}
