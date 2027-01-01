// Package apiserver serves the private APIs of the core on one address:
//
//   - the connections service of the evcorehq ocpiapi module, in gRPC, and as
//     REST under /v1/. It needs the bearer token of the CSMS.
//   - the Core API for the gateway and the modules, under /v0/. It checks its
//     callers itself.
//   - GET /healthz, without a token: 200 when the core can work.
package apiserver

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/evcorehq/ocpiapi/connections"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// maxBody is the largest body of a REST request, in bytes.
const maxBody = 1 << 20

// Config has the parts of the APIs.
type Config struct {
	Connections connections.ConnectionServiceServer
	// Token is the bearer token of the CSMS.
	Token string
	// Core serves the Core API.
	Core http.Handler
	// Health returns an error while the core can't work.
	Health func(ctx context.Context) error
	Log    *slog.Logger
}

// ErrNoToken means that the configuration has no token of the CSMS. An empty
// one would open the API to a caller that sends an empty one.
var ErrNoToken = errors.New("the token of the CSMS is empty")

// New returns the handler of the APIs. For gRPC, its server must speak HTTP/2.
// It returns [ErrNoToken] without a token.
func New(ctx context.Context, config Config) (http.Handler, error) {
	if config.Token == "" {
		return nil, ErrNoToken
	}

	rpc := grpc.NewServer()
	connections.RegisterConnectionServiceServer(rpc, config.Connections)

	rest := runtime.NewServeMux()

	err := connections.RegisterConnectionServiceHandlerServer(
		ctx, rest, config.Connections,
	)
	if err != nil {
		return nil, fmt.Errorf("serve the connections service: %w", err)
	}

	csms := newGuard(config.Token)
	mux := http.NewServeMux()
	mux.Handle("/v0/", config.Core)
	mux.Handle("GET /healthz", health(config))
	mux.Handle("/", csms.protect(
		http.MaxBytesHandler(rest, maxBody),
		func(writer http.ResponseWriter, request *http.Request) {
			runtime.DefaultHTTPErrorHandler(
				request.Context(), rest, new(runtime.JSONPb), writer, request,
				errUnauthenticated,
			)
		},
	))

	calls := csms.protect(rpc, refuseCall)

	return http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			if isGRPC(request) {
				calls.ServeHTTP(writer, request)

				return
			}

			mux.ServeHTTP(writer, request)
		},
	), nil
}

var errUnauthenticated = status.Error(
	codes.Unauthenticated, "the bearer token is missing or wrong",
)

func isGRPC(request *http.Request) bool {
	const http2 = 2

	return request.ProtoMajor == http2 && strings.HasPrefix(
		request.Header.Get("Content-Type"), "application/grpc",
	)
}

// health answers 200 or 503, without a reason: anybody can ask.
func health(config Config) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		err := config.Health(request.Context())
		if err != nil {
			config.Log.ErrorContext(
				request.Context(), "the core is not healthy", "error", err,
			)
			writer.WriteHeader(http.StatusServiceUnavailable)
		}
	}
}

// guard knows the token of a caller.
type guard struct{ hash [sha256.Size]byte }

func newGuard(token string) guard {
	return guard{hash: sha256.Sum256([]byte(token))}
}

// protect calls refuse in place of next for a request without the token.
func (g guard) protect(
	next http.Handler,
	refuse http.HandlerFunc,
) http.Handler {
	const isEqual = 1

	return http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			scheme, token, _ := strings.Cut(
				request.Header.Get("Authorization"), " ",
			)
			hash := sha256.Sum256([]byte(strings.TrimSpace(token)))

			if !strings.EqualFold(scheme, "Bearer") ||
				subtle.ConstantTimeCompare(hash[:], g.hash[:]) != isEqual {
				refuse(writer, request)

				return
			}

			next.ServeHTTP(writer, request)
		},
	)
}

// refuseCall answers a gRPC call that never reaches the service.
func refuseCall(writer http.ResponseWriter, _ *http.Request) {
	const decimal = 10

	refused := status.Convert(errUnauthenticated)
	header := writer.Header()
	header.Set("Content-Type", "application/grpc")
	header.Set("Grpc-Status", strconv.FormatUint(
		uint64(refused.Code()), decimal,
	))
	header.Set("Grpc-Message", refused.Message())
}

// Protocols returns what the server of the APIs must speak: HTTP/1, and HTTP/2
// without TLS for gRPC.
func Protocols() *http.Protocols {
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	return protocols
}
