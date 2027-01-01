// Package connections serves the connections service of the evcorehq ocpiapi
// module: an operator sets our own roles, and connects us with other platforms.
//
// It maps the messages of the service to the packages handshake and postgres.
// Only CreateConnection returns a token.
package connections

import (
	"context"
	"log/slog"

	"github.com/evcorehq/ocpi/internal/handshake"
	"github.com/evcorehq/ocpi/internal/peer"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
	api "github.com/evcorehq/ocpiapi/connections"
)

// The limits of a page, from the comment of page_size.
const (
	defaultPageSize = 100
	maxPageSize     = 1000

	// one connection more than the page shows whether there is a next page.
	one = 1
)

// Store keeps our own roles and the connections.
type Store interface {
	SetOwnRoles(
		ctx context.Context, roles []ocpi230http.CredentialsRole,
	) error
	OwnRoles(ctx context.Context) ([]ocpi230http.CredentialsRole, error)
	Get(ctx context.Context, connectionID string) (registry.Connection, error)
	List(
		ctx context.Context, after registry.Position, limit int32,
	) ([]registry.Connection, error)
}

// Service implements the ConnectionServiceServer of the contract. Build it with
// [New].
type Service struct {
	api.UnimplementedConnectionServiceServer

	store  Store
	sender handshake.Sender
	log    *slog.Logger
}

// New returns a service. The log gets the cause of each INTERNAL error.
func New(store Store, sender handshake.Sender, log *slog.Logger) *Service {
	return &Service{
		UnimplementedConnectionServiceServer: api.
			UnimplementedConnectionServiceServer{},
		store: store, sender: sender, log: log,
	}
}

// SetRoles replaces our own roles.
func (s *Service) SetRoles(
	ctx context.Context, request *api.SetRolesRequest,
) (*api.SetRolesResponse, error) {
	roles, err := ParseRoles(request.GetRoles())
	if err != nil {
		return nil, err
	}

	err = s.store.SetOwnRoles(ctx, roles)
	if err != nil {
		return nil, s.fail(ctx, err)
	}

	return &api.SetRolesResponse{Roles: rolesOf(roles)}, nil
}

// GetRoles returns our own roles.
func (s *Service) GetRoles(
	ctx context.Context, _ *api.GetRolesRequest,
) (*api.GetRolesResponse, error) {
	roles, err := s.store.OwnRoles(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}

	return &api.GetRolesResponse{Roles: rolesOf(roles)}, nil
}

// CreateConnection makes a CREDENTIALS_TOKEN_A for another platform.
func (s *Service) CreateConnection(
	ctx context.Context, _ *api.CreateConnectionRequest,
) (*api.CreateConnectionResponse, error) {
	invitation, err := s.sender.Invite(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}

	return &api.CreateConnectionResponse{
		Connection:  connectionOf(invitation.Connection),
		Token:       invitation.Token.Value(),
		VersionsUrl: invitation.VersionsURL.Value(),
	}, nil
}

// Register registers us with another platform.
func (s *Service) Register(
	ctx context.Context, request *api.RegisterRequest,
) (*api.RegisterResponse, error) {
	versionsURL, err := ocpi230types.NewURL(request.GetVersionsUrl())
	if err == nil {
		err = peer.CheckURL(versionsURL)
	}

	if err != nil {
		return nil, invalid("versions_url", err)
	}

	token, err := ocpi230http.NewCredentialsToken(request.GetToken())
	if err != nil {
		return nil, invalid("token", err)
	}

	connection, err := s.sender.Register(ctx, versionsURL, token)
	if err != nil {
		return nil, s.fail(ctx, err)
	}

	return &api.RegisterResponse{Connection: connectionOf(connection)}, nil
}

// UpdateCredentials exchanges new tokens with the other platform.
func (s *Service) UpdateCredentials(
	ctx context.Context, request *api.UpdateCredentialsRequest,
) (*api.UpdateCredentialsResponse, error) {
	err := checkID(request.GetConnectionId())
	if err != nil {
		return nil, err
	}

	connection, err := s.sender.Update(ctx, request.GetConnectionId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}

	return &api.UpdateCredentialsResponse{
		Connection: connectionOf(connection),
	}, nil
}

// GetConnection returns one connection.
func (s *Service) GetConnection(
	ctx context.Context, request *api.GetConnectionRequest,
) (*api.GetConnectionResponse, error) {
	err := checkID(request.GetConnectionId())
	if err != nil {
		return nil, err
	}

	connection, err := s.store.Get(ctx, request.GetConnectionId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}

	return &api.GetConnectionResponse{
		Connection: connectionOf(connection),
	}, nil
}

// ListConnections returns one page of connections.
func (s *Service) ListConnections(
	ctx context.Context, request *api.ListConnectionsRequest,
) (*api.ListConnectionsResponse, error) {
	size, err := pageSize(request.GetPageSize())
	if err != nil {
		return nil, err
	}

	after, err := ParsePageToken(request.GetPageToken())
	if err != nil {
		return nil, err
	}

	found, err := s.store.List(ctx, after, size+one)
	if err != nil {
		return nil, s.fail(ctx, err)
	}

	next := ""

	if len(found) > int(size) {
		found = found[:size]
		last := found[size-one]
		next = PageToken(registry.Position{
			CreatedAt: last.CreatedAt, ID: last.ID,
		})
	}

	return &api.ListConnectionsResponse{
		Connections: each(found, connectionOf), NextPageToken: next,
	}, nil
}

// DeleteConnection unregisters us, and removes the connection.
func (s *Service) DeleteConnection(
	ctx context.Context, request *api.DeleteConnectionRequest,
) (*api.DeleteConnectionResponse, error) {
	err := checkID(request.GetConnectionId())
	if err != nil {
		return nil, err
	}

	isConfirmed, failure, err := s.sender.Delete(
		ctx, request.GetConnectionId(),
	)
	if err != nil {
		return nil, s.fail(ctx, err)
	}

	text := ""

	if failure != nil {
		s.logFault(ctx, failure)

		text = failure.Error()
	}

	return &api.DeleteConnectionResponse{
		PlatformUnregistered: isConfirmed, Failure: text,
	}, nil
}
