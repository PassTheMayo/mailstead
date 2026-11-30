package message

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/emersion/go-msgauth/dkim"
)

// dkimKeyBits is the size of new DKIM keys. 2048 bits is what mail providers recommend; larger keys don't fit in a
// DNS TXT record at many DNS providers.
const dkimKeyBits = 2048

// signedHeaders are the headers DKIM signatures cover. Headers listed more often than a message has them are
// over-signed, so nobody can add another From, To, Subject, Reply-To or Cc without breaking the signature.
var signedHeaders = []string{
	"From", "From", "To", "To", "Subject", "Subject", "Date", "Message-ID", "Reply-To", "Reply-To", "Cc", "Cc",
	"In-Reply-To", "References", "MIME-Version", "Content-Type", "Content-Transfer-Encoding",
}

// GenerateDKIMKey creates an RSA key for signing a domain's email, writes it to file as PEM, and returns the public key
// as the base64 text that goes in the p= tag of the DNS record
func GenerateDKIMKey(file string) (string, error) {
	key, err := rsa.GenerateKey(rand.Reader, dkimKeyBits)

	if err != nil {
		return "", err
	}

	if err = os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return "", err
	}

	data := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	if err = os.WriteFile(file, data, 0o600); err != nil {
		return "", err
	}

	public, err := x509.MarshalPKIXPublicKey(&key.PublicKey)

	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(public), nil
}

// LoadDKIMKey reads a private key written by GenerateDKIMKey
func LoadDKIMKey(file string) (crypto.Signer, error) {
	data, err := os.ReadFile(file)

	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)

	if block == nil {
		return nil, fmt.Errorf("%s is not a PEM file", file)
	}

	switch block.Type {
	case "RSA PRIVATE KEY":
		return x509.ParsePKCS1PrivateKey(block.Bytes)
	case "PRIVATE KEY":
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)

		if err != nil {
			return nil, err
		}

		signer, ok := key.(crypto.Signer)

		if !ok {
			return nil, errors.New("the DKIM key cannot sign")
		}

		return signer, nil
	default:
		return nil, fmt.Errorf("%s holds a %q, not a private key", file, block.Type)
	}
}

// SignDKIM adds a DKIM-Signature header to a message, signed for domain with the key published under selector
func SignDKIM(raw []byte, domain, selector string, key crypto.Signer) ([]byte, error) {
	signer, err := dkim.NewSigner(&dkim.SignOptions{
		Domain:                 domain,
		Selector:               selector,
		Signer:                 key,
		HeaderCanonicalization: dkim.CanonicalizationRelaxed,
		BodyCanonicalization:   dkim.CanonicalizationRelaxed,
		HeaderKeys:             signedHeaders,
	})

	if err != nil {
		return nil, err
	}

	if _, err = signer.Write(raw); err != nil {
		signer.Close()

		return nil, err
	}

	if err = signer.Close(); err != nil {
		return nil, err
	}

	var signed bytes.Buffer

	signed.WriteString(signer.Signature())
	signed.Write(raw)

	return signed.Bytes(), nil
}
