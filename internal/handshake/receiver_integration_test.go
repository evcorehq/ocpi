//go:build !unit && !functional

package handshake_test

import (
	"context"
	"errors"
	"testing"
	"testing/iotest"

	"github.com/evcorehq/ocpi/internal/handshake"
	"github.com/evcorehq/ocpi/internal/peer"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/testkit/testdb"
)

// A POST registers the platform, a PUT gives it a new token, and a DELETE
// removes it. Each token works until the next one replaces it.
func TestReceiver_WholeLife(t *testing.T) {
	t.Parallel()

	receiver, other := newCore(t, theParty), newCore(t, otherParty)
	theirs := other.credentials(t)

	ours := must[ocpi230http.Credentials](t)(receiver.receiver.Post(
		t.Context(), receiver.pending(t), theirs,
	))
	registered := caller(t, receiver, ours.Token)

	changed := must[ocpi230http.Credentials](t)(receiver.receiver.Put(
		t.Context(), registered, theirs,
	))

	for _, old := range []ocpi230http.CredentialsToken{
		tokenOf(t, tokenA), ours.Token,
	} {
		_, err := receiver.receiver.Authenticate(t.Context(), old)
		if !errors.Is(err, registry.ErrUnknown) {
			t.Errorf("an old token: %v, want %v", err, registry.ErrUnknown)
		}
	}

	current := caller(t, receiver, changed.Token)
	got := must[ocpi230http.Credentials](t)(
		receiver.receiver.Get(t.Context(), current),
	)

	if got.Token.Value() != changed.Token.Value() ||
		got.Url.Value() != receiver.versionsURL.Value() {
		t.Errorf("Get: %v, want the credentials of the PUT", got)
	}

	err := receiver.receiver.Delete(t.Context(), current)
	if err != nil {
		t.Fatal(err)
	}

	_, err = receiver.receiver.Authenticate(t.Context(), changed.Token)
	if !errors.Is(err, registry.ErrUnknown) {
		t.Errorf("after the DELETE: %v, want %v", err, registry.ErrUnknown)
	}
}

// A POST needs a pending platform, and a PUT or a DELETE a registered one. Each
// refusal leaves the connection as it is.
func TestReceiver_Refuses(t *testing.T) {
	t.Parallel()

	core, other := newCore(t, theParty), newCore(t, otherParty)
	receiver := core.receiver
	ours := must[ocpi230http.Credentials](t)(receiver.Post(
		t.Context(), core.pending(t), other.credentials(t),
	))
	registered := caller(t, core, ours.Token)
	pending := core.pending(t)

	// The credentials of a platform that does not exist.
	gone := credentialsOf(t, theParty)
	wrong := credentialsOf(t, "T-M")

	for name, test := range map[string]struct {
		call func(
			ctx context.Context,
			caller handshake.Caller,
			theirs ocpi230http.Credentials,
		) (ocpi230http.Credentials, error)
		caller handshake.Caller
		theirs ocpi230http.Credentials
		want   error
	}{
		"POST, registered": {
			receiver.Post, registered, gone, registry.ErrRegistered,
		},
		"PUT, pending": {
			receiver.Put, pending, gone, registry.ErrNotRegistered,
		},
		"POST, wrong party": {
			receiver.Post, pending, wrong, handshake.ErrCredentials,
		},
		"PUT, no platform": {
			receiver.Put, registered, gone, peer.ErrNoAnswer,
		},
	} {
		_, err := test.call(t.Context(), test.caller, test.theirs)
		if !errors.Is(err, test.want) {
			t.Errorf("%s: %v, want %v", name, err, test.want)
		}
	}

	err := receiver.Delete(t.Context(), pending)
	if !errors.Is(err, registry.ErrNotRegistered) {
		t.Errorf("Delete: %v, want %v", err, registry.ErrNotRegistered)
	}

	// Both tokens still work.
	caller(t, core, tokenOf(t, tokenA))
	caller(t, core, ours.Token)
}

// Of two PUTs with one token, the second one that saves has lost: its token is
// not valid anymore.
func TestReceiver_LaterPutLoses(t *testing.T) {
	t.Parallel()

	receiver, other := newCore(t, theParty), newCore(t, otherParty)
	theirs := other.credentials(t)
	ours := must[ocpi230http.Credentials](t)(receiver.receiver.Post(
		t.Context(), receiver.pending(t), theirs,
	))
	first := caller(t, receiver, ours.Token)
	second := caller(t, receiver, ours.Token)

	must[ocpi230http.Credentials](t)(
		receiver.receiver.Put(t.Context(), first, theirs),
	)

	_, err := receiver.receiver.Put(t.Context(), second, theirs)
	if !errors.Is(err, registry.ErrUnknown) {
		t.Errorf("the second Put: %v, want %v", err, registry.ErrUnknown)
	}
}

// Without roles of our own there are no credentials to answer with, and the
// invitation stays as it is.
func TestReceiver_NeedsOwnRoles(t *testing.T) {
	t.Parallel()

	core := instanceOn(t, testdb.Pool(t))

	_, err := core.receiver.Post(
		t.Context(), core.pending(t), credentialsOf(t, otherParty),
	)
	if !errors.Is(err, handshake.ErrNoRoles) {
		t.Errorf("Post: %v, want %v", err, handshake.ErrNoRoles)
	}

	caller(t, core, tokenOf(t, tokenA))
}

// Without random bytes there is no token, so nothing starts.
func TestReceiver_NeedsRandomBytes(t *testing.T) {
	t.Parallel()

	core := newCore(t, theParty)
	fault := errors.New("no random bytes") //nolint:err113 // only for this test
	client := peer.New(peer.Config{RootCAs: nil, AllowPrivateAddresses: true})

	_, err := handshake.NewReceiver(
		core.store, client, core.versionsURL, iotest.ErrReader(fault),
	).Post(t.Context(), core.pending(t), credentialsOf(t, theParty))
	if !errors.Is(err, fault) {
		t.Errorf("Post: %v, want %v", err, fault)
	}
}
