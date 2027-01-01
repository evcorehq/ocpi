//go:build !unit && !functional

package handshake_test

import (
	"crypto/rand"
	"errors"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/evcorehq/ocpi/internal/handshake"
	"github.com/evcorehq/ocpi/internal/peer"
	"github.com/evcorehq/ocpi/internal/postgres"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi/internal/tokens"
	"github.com/evcorehq/testkit/testdb"
)

// wantUpdate is the message of a test whose update got another error.
const wantUpdate = "Update: %v, want %v"

// newToken is the advice after a registration without a valid answer.
const newToken = "give a new token"

// Two cores register, renew from both sides, and end the connection: the use
// cases of the Credentials module (OCPI 2.3.0 Edition 2, Credentials).
func TestHandshake_TwoCores(t *testing.T) {
	t.Parallel()

	receiver, sender := newCore(t, "RCV"), newCore(t, "SND")
	invitation := must[handshake.Invitation](t)(
		receiver.sender.Invite(t.Context()),
	)
	atSender := must[registry.Connection](t)(sender.sender.Register(
		t.Context(), invitation.VersionsURL, invitation.Token,
	))

	wantPartner(t, sender, "RCV")
	wantPartner(t, receiver, "SND")

	if receiver.works(t, invitation.Token.Value()) {
		t.Error("CREDENTIALS_TOKEN_A works after the registration")
	}

	must[registry.Connection](t)(
		sender.sender.Update(t.Context(), atSender.ID),
	)
	must[registry.Connection](t)(
		receiver.sender.Update(t.Context(), invitation.Connection.ID),
	)

	// The new tokens work in both directions: an update reads the versions of
	// the other platform first.
	must[registry.Connection](t)(
		sender.sender.Update(t.Context(), atSender.ID),
	)

	isConfirmed, failure, err := sender.sender.Delete(
		t.Context(), atSender.ID,
	)
	if !isConfirmed || failure != nil || err != nil {
		t.Errorf("Delete = %t, %v, %v", isConfirmed, failure, err)
	}

	sender.wantNoConnection(t)
	receiver.wantNoConnection(t)
}

// wantPartner checks that the core has one connection, with the party.
func wantPartner(t *testing.T, core core, partyID string) {
	t.Helper()

	for _, connection := range core.list(t) {
		for _, role := range connection.Roles {
			if connection.Status == registry.StatusRegistered &&
				role.Party.PartyId().Value() == partyID {
				return
			}
		}
	}

	t.Errorf("no registered connection has the party %s", partyID)
}

// Without own roles no handshake works, so nothing starts.
func TestSender_NeedsRoles(t *testing.T) {
	t.Parallel()

	core := instanceOn(t, testdb.Pool(t))
	platform := newPlatform(t)

	_, err := core.sender.Invite(t.Context())
	if !errors.Is(err, handshake.ErrNoRoles) {
		t.Errorf("Invite: %v, want %v", err, handshake.ErrNoRoles)
	}

	_, err = core.sender.Register(
		t.Context(), platform.versionsURL, tokenOf(t, tokenA),
	)
	if !errors.Is(err, handshake.ErrNoRoles) {
		t.Errorf("Register: %v, want %v", err, handshake.ErrNoRoles)
	}

	core.wantNoConnection(t)

	for _, method := range platform.methods {
		t.Errorf("the platform got a %s", method)
	}
}

// The other platform calls us while our POST runs, and another instance of the
// core gets that call.
func TestRegister_AnotherInstanceAnswers(t *testing.T) {
	t.Parallel()

	database := testdb.Pool(t)
	first, second := instanceOn(t, database), instanceOn(t, database)
	platform := newPlatform(t)

	err := first.store.SetOwnRoles(
		t.Context(), credentialsOf(t, theParty).Roles,
	)
	if err != nil {
		t.Fatal(err)
	}

	isKnown := false
	platform.answer = func(
		writer http.ResponseWriter, request *http.Request,
	) {
		//nolint:contextcheck // the context of the test
		for _, token := range platform.received {
			isKnown = second.works(t, token)
		}

		accept(writer, request)
	}

	first.registerWith(t, platform)

	if !isKnown {
		t.Error("the second instance does not know the token of the POST")
	}
}

// After a POST without an answer we have no connection, and the error tells the
// operator what to do.
func TestRegister_Fails(t *testing.T) {
	t.Parallel()

	core, platform := newCore(t, theParty), newPlatform(t)

	for name, test := range map[string]struct {
		answer http.HandlerFunc
		want   error
		advice string
	}{
		"lost":    {lose, peer.ErrNoAnswer, newToken},
		"refused": {refuse, peer.ErrRefused, ""},
		"a wrong party": {
			func(writer http.ResponseWriter, request *http.Request) {
				respond(writer, request, success+
					`"data":{"token":"a","url":"https://$HOST","roles":[{`+
					`"role":"CPO","party_id":"T-M","country_code":"NL",`+
					`"business_details":{"name":"A"}}]},`)
			}, peer.ErrNoAnswer, newToken,
		},
		"no versions at the URL in its credentials": {
			acceptWith("/gone"), peer.ErrNoAnswer, newToken,
		},
		"the operator removes the connection": {
			func(writer http.ResponseWriter, request *http.Request) {
				//nolint:contextcheck // the context of the test
				for _, connection := range core.list(t) {
					_ = core.store.Remove(t.Context(), connection.ID)
				}

				accept(writer, request)
			}, peer.ErrNoAnswer, "another change of the connection came first",
		},
	} {
		platform.answer = test.answer

		_, err := core.sender.Register(
			t.Context(), platform.versionsURL, tokenOf(t, tokenA),
		)
		if !errors.Is(err, test.want) ||
			!strings.Contains(err.Error(), test.advice) {
			t.Errorf("%s: %v, want %v and %q",
				name, err, test.want, test.advice)
		}

		wantNoToken(t, err, append(platform.received, tokenA)...)
		core.wantNoConnection(t)
	}
}

// The platform can answer with another versions URL than the one that its
// operator gave us. The endpoints that we keep are those of that URL.
func TestRegister_AnotherURL(t *testing.T) {
	t.Parallel()

	core, platform := newCore(t, theParty), newPlatform(t)
	platform.answer = acceptWith(movedPath)

	registered := core.registerWith(t, platform)
	wantMoved(t, registered)
	wantMoved(t, must[registry.Connection](t)(
		core.sender.Update(t.Context(), registered.ID),
	))
}

// wantMoved checks that the connection has the second versions endpoint.
func wantMoved(t *testing.T, connection registry.Connection) {
	t.Helper()

	for _, endpoint := range connection.Endpoints {
		if !strings.HasSuffix(endpoint.Url.Value(), movedCredentials) {
			t.Errorf("the endpoint is %s", endpoint.Url)
		}
	}

	if !strings.HasSuffix(connection.VersionsURL, movedPath) {
		t.Errorf("the versions URL is %s", connection.VersionsURL)
	}
}

func wantNoToken(t *testing.T, err error, sent ...string) {
	t.Helper()

	for _, token := range sent {
		if strings.Contains(err.Error(), token) {
			t.Errorf("the error has a token: %v", err)
		}
	}
}

// When the answer to our PUT is lost, the platform can use either of our
// tokens. Both work until a later PUT succeeds.
func TestUpdate_LostAnswer(t *testing.T) {
	t.Parallel()

	database := testdb.Pool(t)
	core, platform := instanceOn(t, database), newPlatform(t)

	err := core.store.SetOwnRoles(
		t.Context(), credentialsOf(t, theParty).Roles,
	)
	if err != nil {
		t.Fatal(err)
	}

	connectionID := core.registerWith(t, platform).ID
	update := func(answer http.HandlerFunc, want error) {
		platform.answer = answer

		_, err := core.sender.Update(t.Context(), connectionID)
		if !errors.Is(err, want) {
			t.Errorf(wantUpdate, err, want)
		}

		// The next update must not wait for the token of this one.
		_, err = database.ExecContext(t.Context(), `
			UPDATE credentials_token
			SET created_at = created_at - interval '2 minutes'`)
		if err != nil {
			t.Fatal(err)
		}
	}

	update(lose, peer.ErrNoAnswer)
	wantWorking(t, core, platform, true, true)

	update(refuse, peer.ErrRefused)
	wantWorking(t, core, platform, true, true, false)

	update(accept, nil)
	wantWorking(t, core, platform, false, false, false, true)
}

// wantWorking checks which of the tokens that the platform received work.
func wantWorking(t *testing.T, core core, platform *platform, want ...bool) {
	t.Helper()

	if len(platform.received) != len(want) {
		t.Fatalf("the platform received %d tokens, want %d",
			len(platform.received), len(want))
	}

	for index, token := range platform.received {
		if got := core.works(t, token); got != want[index] {
			t.Errorf("token %d works: %t, want %t", index, got, want[index])
		}
	}
}

// A second update waits for the first one.
func TestUpdate_Refuses(t *testing.T) {
	t.Parallel()

	core, platform := newCore(t, theParty), newPlatform(t)
	connectionID := core.registerWith(t, platform).ID
	waiting := must[handshake.Invitation](t)(core.sender.Invite(t.Context()))
	platform.answer = lose

	for _, test := range []struct {
		connectionID string
		want         error
	}{
		{unknownID, registry.ErrUnknown},
		{waiting.Connection.ID, registry.ErrNotRegistered},
		{connectionID, peer.ErrNoAnswer},
		{connectionID, registry.ErrRenewing},
	} {
		_, err := core.sender.Update(t.Context(), test.connectionID)
		if !errors.Is(err, test.want) {
			t.Errorf(wantUpdate, err, test.want)
		}
	}

	err := core.store.SetOwnRoles(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}

	_, err = core.sender.Update(t.Context(), connectionID)
	if !errors.Is(err, handshake.ErrNoRoles) {
		t.Errorf(wantUpdate, err, handshake.ErrNoRoles)
	}
}

// The connection goes in every case, and the failure says what the platform
// answered.
func TestDelete(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		answer http.HandlerFunc
		want   error
	}{{lose, peer.ErrNoAnswer}, {refuse, peer.ErrRefused}} {
		core, platform := newCore(t, theParty), newPlatform(t)
		connectionID := core.registerWith(t, platform).ID
		platform.answer = test.answer

		isConfirmed, failure, err := core.sender.Delete(
			t.Context(), connectionID,
		)
		if isConfirmed || !errors.Is(failure, test.want) || err != nil {
			t.Errorf("Delete = %t, %v, %v, want %v",
				isConfirmed, failure, err, test.want)
		}

		core.wantNoConnection(t)
	}
}

// With another OCPI_TOKEN_KEY we can't call a platform that registered before.
// The operator can still remove it.
func TestSender_AnotherKey(t *testing.T) {
	t.Parallel()

	database := testdb.Pool(t)
	core, platform := instanceOn(t, database), newPlatform(t)

	err := core.store.SetOwnRoles(t.Context(), credentialsOf(t, theParty).Roles)
	if err != nil {
		t.Fatal(err)
	}

	connectionID := core.registerWith(t, platform).ID
	sealer := must[tokens.Sealer](t)(
		tokens.NewSealer([tokens.KeySize]byte{'x'}),
	)
	sender := handshake.NewSender(
		postgres.New(database, sealer),
		peer.New(peer.Config{RootCAs: nil, AllowPrivateAddresses: true}),
		core.versionsURL, rand.Reader,
	)

	_, err = sender.Update(t.Context(), connectionID)
	if !errors.Is(err, tokens.ErrSealed) {
		t.Errorf(wantUpdate, err, tokens.ErrSealed)
	}

	_, failure, err := sender.Delete(t.Context(), connectionID)
	if !errors.Is(failure, tokens.ErrSealed) || err != nil {
		t.Errorf("Delete = %v, %v, want %v", failure, err, tokens.ErrSealed)
	}

	core.wantNoConnection(t)
}

// A platform that never registered gets no request.
func TestDelete_Pending(t *testing.T) {
	t.Parallel()

	core := newCore(t, theParty)
	waiting := must[handshake.Invitation](t)(core.sender.Invite(t.Context()))

	isConfirmed, failure, err := core.sender.Delete(
		t.Context(), waiting.Connection.ID,
	)
	if isConfirmed || failure != nil || err != nil {
		t.Errorf("Delete = %t, %v, %v", isConfirmed, failure, err)
	}

	_, _, err = core.sender.Delete(t.Context(), waiting.Connection.ID)
	if !errors.Is(err, registry.ErrUnknown) {
		t.Errorf("a second Delete: %v, want %v", err, registry.ErrUnknown)
	}
}

// Without random bytes there is no token, so nothing starts.
func TestSender_NeedsRandomBytes(t *testing.T) {
	t.Parallel()

	core, platform := newCore(t, theParty), newPlatform(t)
	fault := errors.New("no random bytes") //nolint:err113 // only for this test
	client := peer.New(peer.Config{RootCAs: nil, AllowPrivateAddresses: true})

	_, err := handshake.NewSender(
		core.store, client, core.versionsURL, iotest.ErrReader(fault),
	).Register(t.Context(), platform.versionsURL, tokenOf(t, tokenA))
	if !errors.Is(err, fault) {
		t.Errorf("Register: %v, want %v", err, fault)
	}
}
