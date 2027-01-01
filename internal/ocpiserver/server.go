// Package ocpiserver serves the Versions and Credentials modules of OCPI 2.3.0
// to other platforms.
//
// Every answer has the response format of OCPI and the message IDs of its
// request. An answer never has a routing header, because those "SHALL NOT be
// used" with these two modules (OCPI 2.3.0 Edition 2, Transport and format,
// Message Routing Headers).
package ocpiserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/evcorehq/ocpi/internal/handshake"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpicontract"
)

// The paths after the public URL.
const (
	versionsPath    = "/ocpi/versions"
	detailsPath     = "/ocpi/2.3.0"
	credentialsPath = detailsPath + "/credentials"
)

// Credentials answers the Credentials module. [handshake.Receiver] implements
// it.
type Credentials interface {
	Authenticate(
		ctx context.Context, token ocpi230http.CredentialsToken,
	) (handshake.Caller, error)
	Get(
		ctx context.Context, caller handshake.Caller,
	) (ocpi230http.Credentials, error)
	Post(
		ctx context.Context,
		caller handshake.Caller,
		theirs ocpi230http.Credentials,
	) (ocpi230http.Credentials, error)
	Put(
		ctx context.Context,
		caller handshake.Caller,
		theirs ocpi230http.Credentials,
	) (ocpi230http.Credentials, error)
	Delete(ctx context.Context, caller handshake.Caller) error
}

// Config has the parts of a [Server].
type Config struct {
	Credentials Credentials
	// PublicURL is the URL that other platforms use, without a slash at its
	// end.
	PublicURL string
	Modules   []ocpicontract.ModuleInterface
	Log       *slog.Logger
	Now       func() time.Time
}

// Server is the handler for other platforms. Build it with [New].
type Server struct {
	credentials Credentials
	versions    json.RawMessage
	details     json.RawMessage
	log         *slog.Logger
	now         func() time.Time
}

// New returns a server. It returns an error if the public URL is too long for
// the URL of an endpoint. It logs each custom module that it leaves out.
func New(config Config) (*Server, error) {
	details, err := detailsOf(config)
	if err != nil {
		return nil, err
	}

	detailsURL, err := ocpi230types.NewURL(config.PublicURL + detailsPath)
	if err != nil {
		return nil, fmt.Errorf("version details: %w", err)
	}

	versions, err := ocpi230http.EncodeList([]ocpi230http.Version{{
		Version: ocpi230http.VersionNumber230, Url: detailsURL,
	}})
	if err != nil {
		return nil, fmt.Errorf("versions: %w", err)
	}

	return &Server{
		credentials: config.Credentials,
		versions:    versions,
		details:     details,
		log:         config.Log,
		now:         config.Now,
	}, nil
}

// VersionsURL returns the URL of our versions endpoint.
func VersionsURL(publicURL string) (ocpi230types.URL, error) {
	address, err := ocpi230types.NewURL(publicURL + versionsPath)
	if err != nil {
		return address, fmt.Errorf("versions URL: %w", err)
	}

	return address, nil
}

// detailsOf returns the version details. The credentials endpoint has the role
// SENDER: "it is advised to set it to SENDER" (OCPI 2.3.0 Edition 2, Versions
// module, Endpoint class).
func detailsOf(config Config) (json.RawMessage, error) {
	address, err := ocpi230types.NewURL(config.PublicURL + credentialsPath)
	if err != nil {
		return nil, fmt.Errorf("credentials endpoint: %w", err)
	}

	endpoints := []ocpi230http.Endpoint{{
		Identifier: ocpi230http.ModuleIDCredentials,
		Role:       ocpi230http.InterfaceRoleSender,
		Url:        address,
	}}

	for _, module := range config.Modules {
		identifier := ocpi230http.ModuleID(module.Identifier)
		if !identifier.IsKnown() {
			config.Log.Warn("the version details leave out a custom module",
				"module", module.Identifier)

			continue
		}

		address, err = ocpi230types.NewURL(
			config.PublicURL + detailsPath + "/" + module.Identifier + "/" +
				strings.ToLower(module.Role),
		)
		if err != nil {
			return nil, fmt.Errorf("module %s: %w", module.Identifier, err)
		}

		endpoints = append(endpoints, ocpi230http.Endpoint{
			Identifier: identifier,
			Role:       ocpi230http.InterfaceRole(module.Role),
			Url:        address,
		})
	}

	text, err := ocpi230http.Encode(ocpi230http.VersionDetails{
		Version: ocpi230http.VersionNumber230, Endpoints: endpoints,
	})
	if err != nil {
		return nil, fmt.Errorf("version details: %w", err)
	}

	return text, nil
}

// ServeHTTP checks the token first, for every path. So a caller without a token
// learns nothing.
func (s *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	ids, idsErr := messageIDs(request.Header)

	caller, result := s.authenticate(request)
	if result == nil {
		if idsErr != nil {
			result = new(wrong(idsErr))
		} else {
			result = new(s.route(writer, request, caller))
		}
	}

	s.write(writer, ids, *result)
	s.log.LogAttrs(
		request.Context(), result.level(), "request of another platform",
		slog.String("method", request.Method),
		slog.String("path", request.URL.Path),
		slog.Int("http_status", result.http),
		slog.Int("ocpi_status", int(result.ocpi)),
		slog.String("connection", caller.Connection.ID),
		slog.String("correlation_id", ids.CorrelationId()),
		slog.Any("error", result.cause),
	)
}

// authenticate returns the platform that sent the request, or the answer to a
// request without a valid token.
func (s *Server) authenticate(
	request *http.Request,
) (handshake.Caller, *result) {
	token, err := ocpi230http.ParseAuthorization(request.Header)
	if err != nil {
		var none handshake.Caller

		return none, new(unauthorized(err))
	}

	caller, err := s.credentials.Authenticate(request.Context(), token)

	switch {
	case err == nil:
		return caller, nil
	case errors.Is(err, registry.ErrUnknown):
		return caller, new(unauthorized(err))
	default:
		// The sender is not authenticated, so this is not the OCPI layer yet:
		// the HTTP status reports the fault too.
		return caller, new(fault(http.StatusInternalServerError, err))
	}
}

// route answers a request of a known platform.
func (s *Server) route(
	writer http.ResponseWriter, request *http.Request, caller handshake.Caller,
) result {
	switch request.URL.Path {
	case versionsPath:
		return onlyGet(request, s.versions)
	case detailsPath:
		return onlyGet(request, s.details)
	case credentialsPath:
		return s.serveCredentials(writer, request, caller)
	default:
		return notFound()
	}
}

func onlyGet(request *http.Request, data json.RawMessage) result {
	if request.Method != http.MethodGet {
		return notAllowed(http.MethodGet)
	}

	return success(http.StatusOK, data)
}

// serveCredentials answers the Credentials module.
func (s *Server) serveCredentials(
	writer http.ResponseWriter, request *http.Request, caller handshake.Caller,
) result {
	ctx := request.Context()

	// Before the body, because HTTP 405 does not depend on it.
	err := checkStatus(request.Method, caller.Connection.Status)
	if err != nil {
		return refusal(err)
	}

	switch request.Method {
	case http.MethodGet:
		ours, err := s.credentials.Get(ctx, caller)

		return answer(http.StatusOK, ours, err)
	case http.MethodPost:
		return change(writer, request, caller, http.StatusCreated,
			s.credentials.Post)
	case http.MethodPut:
		return change(writer, request, caller, http.StatusOK,
			s.credentials.Put)
	case http.MethodDelete:
		err := s.credentials.Delete(ctx, caller)
		if err != nil {
			return refusal(err)
		}

		return success(http.StatusOK, nil)
	default:
		return notAllowed(allowed(caller.Connection.Status))
	}
}

// checkStatus returns the error of a method that the platform can't use now.
func checkStatus(method string, status registry.Status) error {
	isRegistered := status == registry.StatusRegistered

	switch {
	case method == http.MethodPost && isRegistered:
		return registry.ErrRegistered
	case method == http.MethodPut && !isRegistered:
		return registry.ErrNotRegistered
	default:
		return nil
	}
}

// change reads the credentials of the platform and answers with ours.
func change(
	writer http.ResponseWriter,
	request *http.Request,
	caller handshake.Caller,
	status int,
	apply func(
		ctx context.Context,
		caller handshake.Caller,
		theirs ocpi230http.Credentials,
	) (ocpi230http.Credentials, error),
) result {
	theirs, err := readCredentials(writer, request)
	if err != nil {
		return wrong(err)
	}

	ours, err := apply(request.Context(), caller, theirs)

	return answer(status, ours, err)
}
