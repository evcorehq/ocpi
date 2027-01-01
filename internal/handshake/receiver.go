// Package handshake registers this platform and another one with each other,
// with the Credentials module of OCPI 2.3.0.
//
// A [Receiver] answers the requests of another platform. It calls that
// platform while no transaction is open. Then it saves the result in one
// transaction, which checks again that the token and the status are still the
// same. So of two requests at once, one wins.
package handshake

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/evcorehq/ocpi/internal/peer"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi/internal/tokens"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
)

var (
	// ErrCredentials means that the credentials of the other platform have a
	// value that we don't accept.
	ErrCredentials = errors.New("the credentials are not valid")
	// ErrNoRoles means that nobody set our own roles. Credentials need at least
	// one.
	ErrNoRoles = errors.New("this platform has no roles yet")
)

// ReceiverStore keeps the connections for a [Receiver].
type ReceiverStore interface {
	ByToken(
		ctx context.Context, hash registry.TokenHash,
	) (registry.Connection, error)
	OwnRoles(ctx context.Context) ([]ocpi230http.CredentialsRole, error)
	Register(ctx context.Context, registration registry.Registration) error
	Update(ctx context.Context, registration registry.Registration) error
	Unregister(
		ctx context.Context, connectionID string, used registry.TokenHash,
	) error
}

// Receiver answers the Credentials module. Build it with [NewReceiver].
type Receiver struct {
	store       ReceiverStore
	client      peer.Client
	versionsURL ocpi230types.URL
	random      io.Reader
}

// NewReceiver returns a receiver. The URL is that of our versions endpoint, and
// random makes the tokens: crypto/rand.Reader in the program.
func NewReceiver(
	store ReceiverStore,
	client peer.Client,
	versionsURL ocpi230types.URL,
	random io.Reader,
) Receiver {
	return Receiver{
		store: store, client: client, versionsURL: versionsURL, random: random,
	}
}

// Caller is the platform that sent a request.
type Caller struct {
	Connection registry.Connection
	// token is the one that the platform sent.
	token ocpi230http.CredentialsToken
}

// Authenticate returns the platform that has the token, or
// [registry.ErrUnknown]. A token that is not CREDENTIALS_TOKEN_A can also
// belong to a pending connection: the one that we send in our own POST.
func (r Receiver) Authenticate(
	ctx context.Context, token ocpi230http.CredentialsToken,
) (Caller, error) {
	connection, err := r.store.ByToken(ctx, tokens.Hash(token))
	if err != nil {
		var none Caller

		return none, fmt.Errorf("find the token: %w", err)
	}

	return Caller{Connection: connection, token: token}, nil
}

// Get returns the credentials that the platform has now.
func (r Receiver) Get(
	ctx context.Context, caller Caller,
) (ocpi230http.Credentials, error) {
	return ourCredentials(ctx, r.store, r.versionsURL, caller.token)
}

// Post registers the platform and returns its credentials with a new token. It
// returns [registry.ErrRegistered] if the platform is registered already.
func (r Receiver) Post(
	ctx context.Context, caller Caller, theirs ocpi230http.Credentials,
) (ocpi230http.Credentials, error) {
	if caller.Connection.Status != registry.StatusPending {
		return ocpi230http.Credentials{}, registry.ErrRegistered
	}

	return r.accept(ctx, caller, theirs, r.store.Register)
}

// Put changes the credentials of the platform and returns those with a new
// token. It returns [registry.ErrNotRegistered] if the platform is not
// registered yet.
func (r Receiver) Put(
	ctx context.Context, caller Caller, theirs ocpi230http.Credentials,
) (ocpi230http.Credentials, error) {
	if caller.Connection.Status != registry.StatusRegistered {
		return ocpi230http.Credentials{}, registry.ErrNotRegistered
	}

	return r.accept(ctx, caller, theirs, r.store.Update)
}

// Delete ends the connection. It returns [registry.ErrNotRegistered] if the
// platform is not registered yet.
func (r Receiver) Delete(ctx context.Context, caller Caller) error {
	err := r.store.Unregister(
		ctx, caller.Connection.ID, tokens.Hash(caller.token),
	)
	if err != nil {
		return fmt.Errorf("end the connection: %w", err)
	}

	return nil
}

// accept reads the endpoints of the platform, and saves its credentials with a
// new token.
func (r Receiver) accept(
	ctx context.Context,
	caller Caller,
	theirs ocpi230http.Credentials,
	save func(ctx context.Context, registration registry.Registration) error,
) (ocpi230http.Credentials, error) {
	var none ocpi230http.Credentials

	err := check(theirs)
	if err != nil {
		return none, err
	}

	token, err := tokens.New(r.random)
	if err != nil {
		return none, fmt.Errorf("make a token: %w", err)
	}

	// Before the call, so that a core without roles changes nothing.
	ours, err := ourCredentials(ctx, r.store, r.versionsURL, token)
	if err != nil {
		return none, err
	}

	details, err := r.client.Discover(ctx, theirs.Url, theirs.Token)
	if err != nil {
		return none, fmt.Errorf("read the endpoints: %w", err)
	}

	err = save(ctx, registry.Registration{
		ConnectionID: caller.Connection.ID,
		Used:         tokens.Hash(caller.token),
		Platform:     theirs,
		Version:      ocpi230http.VersionNumber230,
		Endpoints:    registry.Endpoints(details.Endpoints),
		Incoming:     tokens.Hash(token),
	})
	if err != nil {
		return none, fmt.Errorf("save the registration: %w", err)
	}

	return ours, nil
}

// check returns an [ErrCredentials] for a URL that is not https, and for a
// party that the contract with the modules cannot hold.
func check(theirs ocpi230http.Credentials) error {
	err := peer.CheckURL(theirs.Url)
	if err != nil {
		return fmt.Errorf("%w: url: %w", ErrCredentials, err)
	}

	err = registry.CheckRoles(theirs.Roles)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrCredentials, err)
	}

	return nil
}

// ownRoles has our own roles.
type ownRoles interface {
	OwnRoles(ctx context.Context) ([]ocpi230http.CredentialsRole, error)
}

// ourCredentials returns our credentials with the token, or [ErrNoRoles].
func ourCredentials(
	ctx context.Context,
	store ownRoles,
	versionsURL ocpi230types.URL,
	token ocpi230http.CredentialsToken,
) (ocpi230http.Credentials, error) {
	const none = 0

	roles, err := store.OwnRoles(ctx)
	if err != nil {
		return ocpi230http.Credentials{}, fmt.Errorf("our roles: %w", err)
	}

	if len(roles) == none {
		return ocpi230http.Credentials{}, ErrNoRoles
	}

	return ocpi230http.Credentials{
		Token: token, Url: versionsURL, HubParty: nil, Roles: roles,
	}, nil
}
