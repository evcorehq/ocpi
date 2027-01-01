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

// The advice for a request without a valid answer. The other platform can have
// accepted it.
const (
	afterRegister = "the other platform may have registered us: its operator " +
		"must check, remove the connection and give a new token"
	afterUpdate = "the other platform may use our new token already, and may " +
		"refuse our calls until it renews its credentials too"
)

// SenderStore keeps the connections for a [Sender].
type SenderStore interface {
	OwnRoles(ctx context.Context) ([]ocpi230http.CredentialsRole, error)
	Get(ctx context.Context, connectionID string) (registry.Connection, error)
	Token(
		ctx context.Context, connectionID string,
	) (ocpi230http.CredentialsToken, error)
	AddReceiver(
		ctx context.Context, hash registry.TokenHash,
	) (registry.Connection, error)
	AddSender(
		ctx context.Context,
		versionsURL ocpi230types.URL,
		token ocpi230http.CredentialsToken,
		hash registry.TokenHash,
	) (registry.Connection, error)
	Register(ctx context.Context, registration registry.Registration) error
	Update(ctx context.Context, registration registry.Registration) error
	Renew(
		ctx context.Context, connectionID string, hash registry.TokenHash,
	) error
	CancelRenewal(
		ctx context.Context, connectionID string, hash registry.TokenHash,
	) error
	Remove(ctx context.Context, connectionID string) error
}

// Sender sends the requests of the Credentials module. Build it with
// [NewSender].
type Sender struct {
	store       SenderStore
	client      peer.Client
	versionsURL ocpi230types.URL
	random      io.Reader
}

// NewSender returns a sender. The URL is that of our versions endpoint, and
// random makes the tokens: crypto/rand.Reader in the program.
func NewSender(
	store SenderStore,
	client peer.Client,
	versionsURL ocpi230types.URL,
	random io.Reader,
) Sender {
	return Sender{
		store: store, client: client, versionsURL: versionsURL, random: random,
	}
}

// Invitation is what another platform needs to register with us.
type Invitation struct {
	Connection registry.Connection
	// Token is the CREDENTIALS_TOKEN_A. We keep only its hash.
	Token       ocpi230http.CredentialsToken
	VersionsURL ocpi230types.URL
}

// Invite adds a connection for another platform that will register with us. It
// returns [ErrNoRoles] if we have no roles, because the registration would
// fail.
func (s Sender) Invite(ctx context.Context) (Invitation, error) {
	var none Invitation

	ours, err := s.newCredentials(ctx)
	if err != nil {
		return none, err
	}

	connection, err := s.store.AddReceiver(ctx, tokens.Hash(ours.Token))
	if err != nil {
		return none, fmt.Errorf("save the connection: %w", err)
	}

	return Invitation{
		Connection: connection, Token: ours.Token, VersionsURL: ours.Url,
	}, nil
}

// Register registers us with the platform that gave us the URL and the token.
// It returns:
//   - [ErrNoRoles] if we have no roles.
//   - the errors of the package peer if the platform refuses, or gives no valid
//     answer.
//
// After each of them we have no connection, unless the error also has a
// [FaultError] and names the connection that is left. An error of our database
// can also come after the registration: then the list of connections shows it.
func (s Sender) Register(
	ctx context.Context,
	versionsURL ocpi230types.URL,
	token ocpi230http.CredentialsToken,
) (registry.Connection, error) {
	var none registry.Connection

	ours, err := s.newCredentials(ctx)
	if err != nil {
		return none, err
	}

	details, err := s.client.Discover(ctx, versionsURL, token)
	if err != nil {
		return none, fmt.Errorf("read the endpoints: %w", err)
	}

	// From here the other platform can change too, so an operator who leaves
	// does not stop this in the middle.
	ctx = context.WithoutCancel(ctx)

	// Saved before the POST: the platform calls us before it answers, and any
	// instance of the core can get that call.
	added, err := s.store.AddSender(
		ctx, versionsURL, token, tokens.Hash(ours.Token),
	)
	if err != nil {
		return none, fmt.Errorf("save the connection: %w", err)
	}

	err = s.post(ctx, added.ID, details, token, ours)
	if err != nil {
		return none, errors.Join(err, s.remove(ctx, added.ID))
	}

	return s.get(ctx, added.ID)
}

// Update sends our present roles and endpoints with a new token to the
// platform. It returns:
//   - [registry.ErrUnknown] if there is no such connection.
//   - [registry.ErrNotRegistered] if the connection is not complete.
//   - [registry.ErrRenewing] if another update is running.
//   - [ErrNoRoles] if we have no roles.
//   - the errors of the package peer, also with a [FaultError].
func (s Sender) Update(
	ctx context.Context, connectionID string,
) (registry.Connection, error) {
	var none registry.Connection

	token, details, err := s.discover(ctx, connectionID)
	if err != nil {
		return none, err
	}

	ours, err := s.newCredentials(ctx)
	if err != nil {
		return none, err
	}

	// The deadline starts before the token is saved. So a core that was paused
	// does not send the PUT when another one can have started.
	ctx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx), peer.ChangeTimeout,
	)
	defer cancel()

	err = s.store.Renew(ctx, connectionID, tokens.Hash(ours.Token))
	if err != nil {
		return none, fmt.Errorf("save the new token: %w", err)
	}

	err = s.put(ctx, connectionID, details, token, ours)
	if err != nil {
		return none, err
	}

	return s.get(ctx, connectionID)
}

// Delete tells a registered platform that we unregister, and removes the
// connection in any case. It returns true if the platform confirmed, and else
// an error in failure, which can have a [FaultError]. It is nil for a pending
// connection.
//
//nolint:nonamedreturns // two errors need names
func (s Sender) Delete(
	ctx context.Context, connectionID string,
) (isConfirmed bool, failure, err error) {
	connection, err := s.get(ctx, connectionID)
	if err != nil {
		return false, nil, err
	}

	ctx = context.WithoutCancel(ctx)

	if connection.Status == registry.StatusRegistered {
		failure = s.sendDelete(ctx, connection)
		isConfirmed = failure == nil
	}

	err = s.store.Remove(ctx, connectionID)
	if err != nil {
		err = fmt.Errorf("remove the connection: %w", err)
	}

	return isConfirmed, failure, err
}

// post sends our credentials and saves those of the platform.
func (s Sender) post(
	ctx context.Context,
	connectionID string,
	details peer.Details,
	token ocpi230http.CredentialsToken,
	ours ocpi230http.Credentials,
) error {
	theirs, err := s.client.Post(ctx, details.Credentials, token, ours)
	if err != nil {
		return advise(err, afterRegister)
	}

	return advise(s.save(
		ctx, connectionID, details, ours.Token, theirs, s.store.Register,
	), afterRegister)
}

// remove removes a connection that did not complete.
func (s Sender) remove(ctx context.Context, connectionID string) error {
	err := s.store.Remove(ctx, connectionID)
	if err != nil && !errors.Is(err, registry.ErrUnknown) {
		return fmt.Errorf(
			"remove the connection %s: %w",
			connectionID,
			FaultError{Cause: err},
		)
	}

	return nil
}

// save completes a POST or a PUT. The platform accepted our credentials, so
// every error is a [peer.ErrNoAnswer]: both sides can differ now.
func (s Sender) save(
	ctx context.Context,
	connectionID string,
	details peer.Details,
	ours ocpi230http.CredentialsToken,
	theirs ocpi230http.Credentials,
	write func(ctx context.Context, registration registry.Registration) error,
) error {
	err := check(theirs)
	if err != nil {
		return fmt.Errorf("%w: %w", peer.ErrNoAnswer, err)
	}

	// The endpoints that we keep belong to the URL that we keep.
	if theirs.Url.Value() != details.Versions.Value() {
		details, err = s.client.Discover(ctx, theirs.Url, theirs.Token)
		if err != nil {
			// Only a text, because the platform did not refuse our request.
			return fmt.Errorf(
				"%w: the URL in its credentials: %s",
				peer.ErrNoAnswer, err.Error(),
			)
		}
	}

	hash := tokens.Hash(ours)

	err = write(ctx, registry.Registration{
		ConnectionID: connectionID,
		Used:         hash,
		Platform:     theirs,
		Version:      ocpi230http.VersionNumber230,
		Endpoints:    registry.Endpoints(details.Endpoints),
		Incoming:     hash,
	})
	if errors.Is(err, registry.ErrUnknown) {
		return fmt.Errorf(
			"%w: another change of the connection came first", peer.ErrNoAnswer,
		)
	}

	if err != nil {
		return fmt.Errorf(
			"%w: save its answer: %w", peer.ErrNoAnswer, FaultError{Cause: err},
		)
	}

	return nil
}

// discover returns the token of a registered platform, and its endpoints now.
func (s Sender) discover(
	ctx context.Context, connectionID string,
) (ocpi230http.CredentialsToken, peer.Details, error) {
	var (
		token ocpi230http.CredentialsToken
		none  peer.Details
	)

	connection, err := s.get(ctx, connectionID)
	if err != nil {
		return token, none, err
	}

	if connection.Status != registry.StatusRegistered {
		return token, none, registry.ErrNotRegistered
	}

	token, err = s.store.Token(ctx, connectionID)
	if err != nil {
		return token, none, fmt.Errorf("the token of the platform: %w", err)
	}

	versionsURL, err := ocpi230types.NewURL(connection.VersionsURL)
	if err != nil {
		return token, none, fmt.Errorf("the versions URL: %w", err)
	}

	details, err := s.client.Discover(ctx, versionsURL, token)
	if err != nil {
		return token, none, fmt.Errorf("read the endpoints: %w", err)
	}

	return token, details, nil
}

// put sends our credentials and saves those of the platform. Without a valid
// answer both of our tokens stay, because the platform can use either.
func (s Sender) put(
	ctx context.Context,
	connectionID string,
	details peer.Details,
	token ocpi230http.CredentialsToken,
	ours ocpi230http.Credentials,
) error {
	theirs, err := s.client.Put(ctx, details.Credentials, token, ours)
	if errors.Is(err, peer.ErrNoAnswer) {
		return advise(err, afterUpdate)
	}

	if err != nil {
		return errors.Join(err, s.cancel(ctx, connectionID, ours.Token))
	}

	return advise(s.save(
		ctx, connectionID, details, ours.Token, theirs, s.store.Update,
	), afterUpdate)
}

// cancel removes the token of an update that the platform refused.
func (s Sender) cancel(
	ctx context.Context,
	connectionID string,
	token ocpi230http.CredentialsToken,
) error {
	err := s.store.CancelRenewal(ctx, connectionID, tokens.Hash(token))
	if err != nil {
		return fmt.Errorf("remove our new token: %w", FaultError{Cause: err})
	}

	return nil
}

func (s Sender) sendDelete(
	ctx context.Context, connection registry.Connection,
) error {
	token, err := s.store.Token(ctx, connection.ID)
	if err != nil {
		return fmt.Errorf(
			"the token of the platform: %w",
			FaultError{Cause: err},
		)
	}

	for _, endpoint := range connection.Endpoints {
		if endpoint.Identifier == ocpi230http.ModuleIDCredentials {
			//nolint:wrapcheck // the error names the request
			return s.client.Delete(ctx, endpoint.Url, token)
		}
	}

	return peer.ErrEndpoints
}

// newCredentials returns our credentials with a new token.
func (s Sender) newCredentials(
	ctx context.Context,
) (ocpi230http.Credentials, error) {
	token, err := tokens.New(s.random)
	if err != nil {
		return ocpi230http.Credentials{}, fmt.Errorf("make a token: %w", err)
	}

	return ourCredentials(ctx, s.store, s.versionsURL, token)
}

func (s Sender) get(
	ctx context.Context, connectionID string,
) (registry.Connection, error) {
	connection, err := s.store.Get(ctx, connectionID)
	if err != nil {
		return connection, fmt.Errorf("read the connection: %w", err)
	}

	return connection, nil
}

// advise adds the advice to a [peer.ErrNoAnswer].
func advise(err error, advice string) error {
	if errors.Is(err, peer.ErrNoAnswer) {
		return fmt.Errorf("%w. %s", err, advice)
	}

	return err
}
