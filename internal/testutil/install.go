package testutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpiapi/connections"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// Install is a running install of the engine: its own database and its own
// core, from the compose.yaml of this repository.
type Install struct {
	connections.ConnectionServiceClient
	*Front

	// local is the URL of the public port on this host, without TLS.
	local string
}

// Start starts an install for the host, as the CPO NL-partyID. It stops with
// the test.
func (s *Sandbox) Start(t *testing.T, host, partyID string) *Install {
	t.Helper()

	front := s.Open(t, host)
	apiToken := secret(t)
	environment := append(
		os.Environ(),
		// Empty: the database of the compose file, never one of the developer.
		"OCPI_DATABASE_URL=",
		"OCPI_PUBLIC_URL="+front.URL,
		"OCPI_TOKEN_KEY="+secret(t),
		"OCPI_GATEWAY_TOKEN="+secret(t),
		"OCPI_MODULES_TOKEN="+secret(t),
		"OCPI_API_TOKEN="+apiToken,
		"OCPI_ALLOW_PRIVATE_ADDRESSES=true",
		"OCPI_LOG_LEVEL=debug",
		"OCPI_PORT=0",
		"OCPI_API_PORT=0",
		"OCPI_E2E_CA="+s.CAFile,
	)

	engine := project{
		// A name of its own, so that two runs on one host don't meet.
		name: "ocpi-e2e-" + strings.ToLower(partyID+"-"+rand.Text()),
		root: rootOf(t), environment: environment,
	}

	t.Cleanup(func() {
		// The context of the test is done here.
		ctx := context.WithoutCancel(t.Context())
		if t.Failed() {
			t.Logf("log of %s:\n%s", host, engine.compose(ctx, t, "logs", core))
		}

		engine.compose(ctx, t, "down", "--volumes", "--rmi", "local",
			"--timeout", "5")
	})

	engine.compose(t.Context(), t, "up", "--build", "--wait")

	if t.Failed() {
		t.FailNow()
	}

	install := &Install{
		ConnectionServiceClient: connect(
			t, engine.compose(t.Context(), t, "port", core, "8181"), apiToken,
		),
		Front: front,
		local: "http://" + engine.compose(t.Context(), t, "port", core, "8180"),
	}
	front.Serve(httputil.NewSingleHostReverseProxy(
		must[*url.URL](t)(url.Parse(install.local)),
	))
	install.setRole(t, partyID)

	return install
}

// project is a compose project of the files of this repository.
type project struct {
	name, root  string
	environment []string
}

// core is the name of the service in compose.yaml.
const core = "core"

// compose runs a command of docker compose, and returns its output.
func (p project) compose(
	ctx context.Context, t *testing.T, arguments ...string,
) string {
	t.Helper()

	//nolint:gosec // the arguments are those of this file
	command := exec.CommandContext(ctx, "docker", append([]string{
		"compose", "--project-name", p.name,
		"--file", filepath.Join(p.root, "compose.yaml"),
		"--file", filepath.Join(p.root, "e2e", "compose.e2e.yaml"),
	}, arguments...)...)
	command.Env = p.environment

	// The warnings of Docker are no part of the output.
	var faults strings.Builder

	command.Stderr = &faults

	output, err := command.Output()
	if err != nil {
		t.Errorf("docker compose %v: %v\n%s%s",
			arguments, err, output, faults.String())
	}

	return strings.TrimSpace(string(output))
}

// Accepted returns how many of the tokens that came in still open the
// versions.
func (i *Install) Accepted(t *testing.T) int {
	t.Helper()

	var accepted int

	//nolint:exhaustruct_v5 // the other fields keep their defaults
	client := &http.Client{Timeout: clientTimeout}

	for _, text := range i.Tokens() {
		request := must[*http.Request](t)(http.NewRequestWithContext(
			t.Context(), http.MethodGet, i.local+"/ocpi/versions", http.NoBody,
		))
		request.Header.Set("X-Request-ID", "1")
		request.Header.Set("X-Correlation-ID", "1")
		must[ocpi230http.CredentialsToken](t)(
			ocpi230http.NewCredentialsToken(text),
		).WriteAuthorization(request.Header)

		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}

		_ = response.Body.Close()

		switch response.StatusCode {
		case http.StatusOK:
			accepted++
		case http.StatusUnauthorized:
		default:
			t.Errorf("the versions answer %s", response.Status)
		}
	}

	return accepted
}

// List returns every connection of the install.
func (i *Install) List(t *testing.T) []*connections.Connection {
	t.Helper()

	page, err := i.ListConnections(
		t.Context(), new(connections.ListConnectionsRequest),
	)
	if err != nil {
		t.Fatal(err)
	}

	return page.GetConnections()
}

func (i *Install) setRole(t *testing.T, partyID string) {
	t.Helper()

	_, err := i.SetRoles(t.Context(), &connections.SetRolesRequest{
		Roles: []*connections.CredentialsRole{{
			Role: "CPO", CountryCode: "NL", PartyId: partyID,
			BusinessDetails: &connections.BusinessDetails{
				Name: partyID, Website: "", Logo: nil,
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

// connect returns a client of the connections service.
//
//nolint:ireturn // the generated client is an interface
func connect(
	t *testing.T, address, token string,
) connections.ConnectionServiceClient {
	t.Helper()

	conn := must[*grpc.ClientConn](t)(grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(func(
			ctx context.Context, method string, request, response any,
			conn *grpc.ClientConn, invoke grpc.UnaryInvoker,
			options ...grpc.CallOption,
		) error {
			return invoke(metadata.AppendToOutgoingContext(
				ctx, "authorization", "Bearer "+token,
			), method, request, response, conn, options...)
		}),
	))

	t.Cleanup(func() { _ = conn.Close() })

	return connections.NewConnectionServiceClient(conn)
}

func secret(t *testing.T) string {
	t.Helper()

	const size = 32

	random := make([]byte, size)
	_, _ = rand.Read(random)

	return hex.EncodeToString(random)
}

// rootOf returns the folder of compose.yaml.
func rootOf(t *testing.T) string {
	t.Helper()

	folder := must[string](t)(os.Getwd())

	for {
		_, err := os.Stat(filepath.Join(folder, "compose.yaml"))
		if err == nil {
			return folder
		}

		if folder == filepath.Dir(folder) {
			t.Fatal("no compose.yaml in the folders above the test")
		}

		folder = filepath.Dir(folder)
	}
}
