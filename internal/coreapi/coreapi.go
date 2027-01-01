// Package coreapi serves the Core API to the gateway and the modules, as the
// contract of the evcorehq ocpicontract module describes it.
//
// A caller is known by its bearer token. Every error is a problem document (RFC
// 9457), and none holds a credentials token.
package coreapi

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"

	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
)

// Store finds connections.
type Store interface {
	ByToken(
		ctx context.Context, hash registry.TokenHash,
	) (registry.Connection, error)
	FindParty(
		ctx context.Context, party ocpi230http.Party,
	) (registry.Connection, error)
	FindEndpoint(
		ctx context.Context,
		party ocpi230http.Party,
		identifier ocpi230http.ModuleID,
		role ocpi230http.InterfaceRole,
	) (registry.Route, error)
	Token(
		ctx context.Context, connectionID string,
	) (ocpi230http.CredentialsToken, error)
}

// Config has the parts of a [Server].
type Config struct {
	Store Store
	// The bearer tokens of the callers.
	GatewayToken string
	ModulesToken string
	// APIToken is the token of the CSMS. It opens no operation of this API.
	APIToken string
	Log      *slog.Logger
}

// caller is who sends a request.
type caller int

const (
	unknown caller = iota
	csms
	modules
	gateway
)

// Server is the handler of the Core API. Build it with [New].
type Server struct {
	store  Store
	tokens map[caller][sha256.Size]byte
	log    *slog.Logger
}

// New returns a server.
func New(config Config) *Server {
	return &Server{
		store: config.Store,
		tokens: map[caller][sha256.Size]byte{
			gateway: sha256.Sum256([]byte(config.GatewayToken)),
			modules: sha256.Sum256([]byte(config.ModulesToken)),
			csms:    sha256.Sum256([]byte(config.APIToken)),
		},
		log: config.Log,
	}
}

// ServeHTTP checks the caller first, for every path.
func (s *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	answer, err := s.route(request)
	if err != nil {
		answer = s.problemOf(request, err)
	}

	answer.write(writer)
}

// route finds the operation, and runs it for a caller that may use it.
func (s *Server) route(request *http.Request) (answer, error) {
	from := s.callerOf(request.Header)
	if from == unknown {
		return nothing, errUnauthorized
	}

	found, isFound := operationOf(request.URL.Path)
	if !isFound {
		return nothing, errNoOperation
	}

	// The role before the method: a caller without a right learns no more.
	if from < found.least {
		return nothing, errForbidden
	}

	if request.Method != found.method {
		return nothing, methodError{allowed: found.method}
	}

	return found.run(s, request)
}

// callerOf compares the token with each known one, in constant time.
func (s *Server) callerOf(header http.Header) caller {
	const isEqual = 1

	scheme, token, _ := strings.Cut(header.Get("Authorization"), " ")
	token = strings.TrimSpace(token)

	if token == "" || !strings.EqualFold(scheme, "Bearer") {
		return unknown
	}

	var (
		from = unknown
		hash = sha256.Sum256([]byte(token))
	)

	for known, want := range s.tokens {
		if subtle.ConstantTimeCompare(hash[:], want[:]) == isEqual {
			from = known
		}
	}

	return from
}
