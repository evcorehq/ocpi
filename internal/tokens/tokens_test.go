//go:build !functional && !integration

package tokens_test

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/evcorehq/ocpi/internal/tokens"
	"github.com/evcorehq/ocpi230http"
)

const (
	connectionA = "connection-a"
	connectionB = "connection-b"
	// keyA and keyB are the contents of two keys.
	keyA = 1
	keyB = 2
	// firstByte is in the nonce. The tag has the last 16 bytes.
	firstByte = 0
	tagSize   = 16
	// flipped is the bit that a test changes.
	flipped = 0x01
)

var errRandom = errors.New("no random bytes")

// 32 random bytes in hexadecimal have 64 characters, the maximum of the spec.
func TestNew(t *testing.T) {
	t.Parallel()

	const random = "\x00\x01\xfe\xff" + "0123456789abcdef" + "0123456789ab"

	token, err := tokens.New(strings.NewReader(random))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const want = "0001feff" + "30313233343536373839616263646566" +
		"303132333435363738396162"
	if got := token.Value(); got != want {
		t.Errorf("token = %s, want %s", got, want)
	}
}

func TestNew_NoRandomBytes(t *testing.T) {
	t.Parallel()

	_, err := tokens.New(iotest.ErrReader(errRandom))
	if !errors.Is(err, errRandom) {
		t.Errorf("New: error %v, want %v", err, errRandom)
	}
}

// The hash is the SHA-256 of the decoded token.
func TestHash(t *testing.T) {
	t.Parallel()

	got := tokens.Hash(token(t, "abc"))

	const want = "\xba\x78\x16\xbf\x8f\x01\xcf\xea\x41\x41\x40\xde" +
		"\x5d\xae\x22\x23\xb0\x03\x61\xa3\x96\x17\x7a\x9c" +
		"\xb4\x10\xff\x61\xf2\x00\x15\xad"
	if string(got[:]) != want {
		t.Errorf("Hash = %x", got)
	}
}

func TestSealer_Opens(t *testing.T) {
	t.Parallel()

	var (
		sealer = sealerWith(t, keyA)
		secret = token(t, "a-secret")
	)

	first, second := seal(t, sealer, secret), seal(t, sealer, secret)
	if bytes.Equal(first, second) {
		t.Error("two seals of one token are equal")
	}

	if bytes.Contains(first, []byte(secret.Value())) {
		t.Error("the sealed text holds the token")
	}

	got, err := sealer.Open(connectionA, first)
	if err != nil || !got.Equal(secret) {
		t.Errorf("Open = %v (%v), want the token", got, err)
	}
}

// A sealed token opens only for its own connection, with the same key and
// without a change. So a row that somebody copies to another connection does
// not send the token of one platform to another one.
func TestSealer_RefusesAnotherConnection(t *testing.T) {
	t.Parallel()

	sealer := sealerWith(t, keyA)
	sealed := seal(t, sealer, token(t, "a-secret"))

	// The nonce is at the start, and the authentication tag at the end.
	first, last := slices.Clone(sealed), slices.Clone(sealed)
	first[firstByte] ^= flipped
	last[len(last)-tagSize] ^= flipped

	var none ocpi230http.CredentialsToken

	tests := map[string]struct {
		sealer     tokens.Sealer
		connection string
		sealed     []byte
	}{
		"another connection": {sealer, connectionB, sealed},
		"another key": {
			sealerWith(t, keyB), connectionA, sealed,
		},
		"a changed byte":  {sealer, connectionA, last},
		"a changed nonce": {sealer, connectionA, first},
		"too short":       {sealer, connectionA, sealed[:tagSize]},
		"empty":           {sealer, connectionA, nil},
		"no token":        {sealer, connectionA, seal(t, sealer, none)},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := test.sealer.Open(test.connection, test.sealed)
			if !errors.Is(err, tokens.ErrSealed) || got.Value() != "" {
				t.Errorf("Open = %v (%v), want ErrSealed", got, err)
			}
		})
	}
}

// sealerWith returns a sealer whose key holds the same byte 32 times.
func sealerWith(t *testing.T, content byte) tokens.Sealer {
	t.Helper()

	key := [tokens.KeySize]byte(
		bytes.Repeat([]byte{content}, tokens.KeySize),
	)

	sealer, err := tokens.NewSealer(key)
	if err != nil {
		t.Fatal(err)
	}

	return sealer
}

func token(t *testing.T, text string) ocpi230http.CredentialsToken {
	t.Helper()

	made, err := ocpi230http.NewCredentialsToken(text)
	if err != nil {
		t.Fatal(err)
	}

	return made
}

func seal(
	t *testing.T, sealer tokens.Sealer, secret ocpi230http.CredentialsToken,
) []byte {
	t.Helper()

	return sealer.Seal(connectionA, secret)
}
