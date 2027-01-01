package connections

import (
	"context"
	"errors"

	"github.com/evcorehq/ocpi/internal/handshake"
	"github.com/evcorehq/ocpi/internal/peer"
	"github.com/evcorehq/ocpi/internal/registry"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// meanings has the status code of each error, as the contract describes them.
// The first one that fits counts.
//
//nolint:gochecknoglobals // a table that nothing changes
var meanings = []struct {
	err  error
	code codes.Code
}{
	{registry.ErrUnknown, codes.NotFound},
	{registry.ErrRole, codes.InvalidArgument},
	{handshake.ErrNoRoles, codes.FailedPrecondition},
	{registry.ErrNotRegistered, codes.FailedPrecondition},
	{registry.ErrRenewing, codes.FailedPrecondition},
	{peer.ErrRefused, codes.Aborted},
	{peer.ErrNoAnswer, codes.Unavailable},
	{peer.ErrVersion, codes.Unavailable},
	{peer.ErrEndpoints, codes.Unavailable},
	{context.Canceled, codes.Canceled},
	{context.DeadlineExceeded, codes.DeadlineExceeded},
}

// invalid returns an INVALID_ARGUMENT that names the field.
func invalid(field string, cause error) error {
	return status.Errorf(codes.InvalidArgument, "%s: %v", field, cause)
}

// fail returns the gRPC error for err. The text of a fault of our own goes only
// to the log.
func (s *Service) fail(ctx context.Context, err error) error {
	for _, meaning := range meanings {
		if errors.Is(err, meaning.err) {
			//nolint:wrapcheck // this is the gRPC error for the caller
			return status.Error(meaning.code, err.Error())
		}
	}

	s.log.ErrorContext(ctx, "the connections service failed", "error", err)

	//nolint:wrapcheck // this is the gRPC error for the caller
	return status.Error(codes.Internal, "internal error")
}
