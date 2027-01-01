// Package tokens makes, hashes and encrypts credentials tokens.
//
// The core makes each token that another platform sends to us, and keeps only
// its hash. It must send the tokens of other platforms, so it keeps those
// encrypted (docs/adr/0020).
package tokens

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	"github.com/evcorehq/ocpi230http"
)

// KeySize is the size of the key of a [Sealer], for AES-256.
const KeySize = 32

// randomSize is the number of random bytes in a token. In hexadecimal they
// have 64 characters, the maximum of the spec (OCPI 2.3.0 Edition 2,
// Credentials, Credentials object).
const randomSize = 32

// ErrSealed is the error of [Sealer.Open] for a text that the sealer did not
// make for the connection.
var ErrSealed = errors.New("the encrypted token does not open")

// New makes a token from 32 bytes of random, which is crypto/rand.Reader in
// the program.
func New(random io.Reader) (ocpi230http.CredentialsToken, error) {
	var content [randomSize]byte

	_, err := io.ReadFull(random, content[:])
	if err != nil {
		return ocpi230http.CredentialsToken{},
			fmt.Errorf("random bytes for a token: %w", err)
	}

	//nolint:wrapcheck // 64 characters in hexadecimal are always valid
	return ocpi230http.NewCredentialsToken(hex.EncodeToString(content[:]))
}

// Hash returns the SHA-256 of the token. A token of [New] has 256 random bits,
// so nobody can find it from a plain hash.
func Hash(token ocpi230http.CredentialsToken) [sha256.Size]byte {
	return sha256.Sum256([]byte(token.Value()))
}

// Sealer encrypts the tokens of other platforms with AES-256-GCM. Build it with
// [NewSealer]. It is safe for concurrent use.
type Sealer struct{ aead cipher.AEAD }

// NewSealer returns a sealer with the key.
func NewSealer(key [KeySize]byte) (Sealer, error) {
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return Sealer{}, fmt.Errorf("AES: %w", err)
	}

	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return Sealer{}, fmt.Errorf("GCM: %w", err)
	}

	return Sealer{aead: aead}, nil
}

// Seal encrypts the token for one connection. The result holds a random nonce,
// so it is different each time.
func (s Sealer) Seal(
	connectionID string, token ocpi230http.CredentialsToken,
) []byte {
	//nolint:gosec // the AEAD makes its own random nonce
	return s.aead.Seal(
		nil, nil, []byte(token.Value()), []byte(connectionID),
	)
}

// Open returns the token that Seal encrypted for the connection. Any other text
// gives [ErrSealed].
func (s Sealer) Open(
	connectionID string, sealed []byte,
) (ocpi230http.CredentialsToken, error) {
	text, err := s.aead.Open(nil, nil, sealed, []byte(connectionID))
	if err != nil {
		return ocpi230http.CredentialsToken{}, ErrSealed
	}

	token, err := ocpi230http.NewCredentialsToken(string(text))
	if err != nil {
		return ocpi230http.CredentialsToken{}, ErrSealed
	}

	return token, nil
}
