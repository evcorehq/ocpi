//go:build e2e

// Package gocpi has the tests of the core against gocpi, an OCPI library that
// shares no code with this one.
package gocpi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/evcorehq/ocpi/internal/testutil"
	"github.com/evcorehq/ocpiapi/connections"
	"github.com/shiv3/gocpi/core"
	"github.com/shiv3/gocpi/handshake"
	"github.com/shiv3/gocpi/v221"
	"github.com/shiv3/gocpi/v230"
)

const (
	version         = "2.3.0"
	versionsPath    = "/ocpi/versions"
	detailsPath     = "/ocpi/2.3.0"
	credentialsPath = detailsPath + "/credentials"

	// tokenA is the first token that gocpi gives, and the next ones follow.
	tokenA = "gocpi-token-0"

	registered = connections.ConnectionStatus_CONNECTION_STATUS_REGISTERED
)

// platform is another platform that runs gocpi.
type platform struct {
	front *testutil.Front
	http  *http.Client

	mutex sync.Mutex
	// accepts is the token that the core must send.
	accepts string
	count   int
	// ours has the last credentials of the core. Empty: not registered.
	ours v221.Credentials
}

// newPlatform starts gocpi behind the name of the third platform.
func newPlatform(t *testing.T, sandbox *testutil.Sandbox) *platform {
	t.Helper()

	made := &platform{
		front: sandbox.Open(t, testutil.HostPeer), http: sandbox.Client(),
		accepts: tokenA,
	}
	server := core.NewServer(core.WithTokenStore(made))
	base := made.front.URL

	err := handshake.Mount(server.Mux(), handshake.ServerConfig{
		BaseURL:  base + "/ocpi",
		Versions: []v221.Version{{Version: version, URL: base + detailsPath}},
		Details: func(asked v221.VersionNumber) (v221.VersionDetails, bool) {
			return v221.VersionDetails{
				Version: asked,
				Endpoints: []v221.Endpoint{{
					Identifier: "credentials", Role: "SENDER",
					URL: base + credentialsPath,
				}},
			}, asked == version
		},
		OnRegister: made.exchange,
		OnUpdate:   made.exchange,
		OnDelete: func(context.Context) error {
			made.mutex.Lock()
			defer made.mutex.Unlock()

			made.ours, made.accepts = v221.Credentials{}, ""

			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	made.front.Serve(correct(server.Handler()))

	return made
}

// Lookup accepts one token, as the server of gocpi asks.
func (p *platform) Lookup(
	_ context.Context, token string,
) (core.Party, bool, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	return core.Party{CountryCode: "NL", PartyID: "GOC"},
		token == p.accepts, nil
}

// exchange keeps the credentials of the core, and answers with a new token.
func (p *platform) exchange(
	_ context.Context, ours v221.Credentials,
) (v221.Credentials, error) {
	theirs := p.renew()

	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.ours = ours

	return theirs, nil
}

// renew returns credentials with a new token, and accepts only that one.
func (p *platform) renew() v221.Credentials {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.count++
	p.accepts = strings.Replace(
		tokenA, "0", string(rune('0'+p.count)), 1,
	)

	var credentials v221.Credentials

	err := json.Unmarshal([]byte(`{"token":"`+p.accepts+`","url":"`+
		p.front.URL+versionsPath+`","roles":[{"role":"CPO",`+
		`"party_id":"GOC","country_code":"NL",`+
		`"business_details":{"name":"gocpi"}}]}`), &credentials)
	if err != nil {
		panic(err)
	}

	return credentials
}

// credentials returns the last credentials of the core.
func (p *platform) credentials() v221.Credentials {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	return p.ours
}

// send sends a request with the client of gocpi, and reads the answer with it.
func send[Data any](
	t *testing.T, platform *platform, method, url, token string, body any,
) Data {
	t.Helper()

	response, err := core.NewClient(
		core.WithToken(token), core.WithHTTPClient(platform.http),
	).Do(t.Context(), method, url, body)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}

	decoded, err := core.Decode[Data](response)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}

	return decoded.Data
}

// The timestamps of gocpi have nanoseconds.
var timestamp = regexp.MustCompile(
	`("timestamp":"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)\.\d+`,
)

// correct repairs two faults in the answers of gocpi, because the core refuses
// them (README.md): the missing X-Correlation-ID, and the long timestamps.
func correct(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			recorder := httptest.NewRecorder()
			next.ServeHTTP(recorder, request)

			header := writer.Header()
			for name, values := range recorder.Header() {
				header[name] = values
			}

			header.Set(
				"X-Correlation-ID", request.Header.Get("X-Correlation-ID"),
			)
			header.Del("Content-Length")
			writer.WriteHeader(recorder.Code)
			_, _ = writer.Write(
				timestamp.ReplaceAll(recorder.Body.Bytes(), []byte("$1")),
			)
		},
	)
}

// Scenario: M2 exit gate "one install does the same with gocpi", in both
// directions (ADR 0017). It has every request of OCPI 2.3.0
// Edition 2, Credentials module.
func TestHandshake_Gocpi(t *testing.T) {
	sandbox := testutil.NewSandbox(t)
	install := sandbox.Start(t, testutil.HostOne, "GOT")

	t.Run("gocpi registers", func(t *testing.T) {
		gocpiRegisters(t, install, newPlatform(t, sandbox))
	})
	t.Run("we register", func(t *testing.T) {
		weRegister(t, install, newPlatform(t, sandbox))
	})
}

func gocpiRegisters(
	t *testing.T, install *testutil.Install, platform *platform,
) {
	t.Helper()

	invitation, err := install.CreateConnection(
		t.Context(), new(connections.CreateConnectionRequest),
	)
	if err != nil {
		t.Fatal(err)
	}

	token := invitation.GetToken()
	versions := send[[]v230.Version](
		t, platform, http.MethodGet, invitation.GetVersionsUrl(), token, nil,
	)
	details := send[v230.VersionDetails](
		t, platform, http.MethodGet, versions[0].URL, token, nil,
	)
	endpoint := details.Endpoints[0].URL

	ours := send[v230.Credentials](
		t, platform, http.MethodPost, endpoint, token, platform.renew(),
	)
	wantRegistered(t, install, "POST")

	read := send[v230.Credentials](
		t, platform, http.MethodGet, endpoint, ours.Token, nil,
	)
	if read.Token != ours.Token || read.Roles[0].PartyID != "GOT" {
		t.Errorf("GET returns %+v, want %+v", read, ours)
	}

	wantAccepted(t, install, "POST", 1)

	updated := send[v230.Credentials](
		t, platform, http.MethodPut, endpoint, ours.Token, platform.renew(),
	)
	wantRegistered(t, install, "PUT")

	if updated.Token == ours.Token {
		t.Error("PUT returns the old token")
	}

	wantAccepted(t, install, "PUT", 0)
	send[[]v230.Version](
		t, platform, http.MethodGet, invitation.GetVersionsUrl(),
		updated.Token, nil,
	)
	wantAccepted(t, install, "PUT and GET", 1)

	send[json.RawMessage](
		t, platform, http.MethodDelete, endpoint, updated.Token, nil,
	)
	wantAccepted(t, install, "DELETE", 0)

	if left := install.List(t); len(left) != 0 {
		t.Errorf("connections are left: %v", left)
	}
}

func weRegister(
	t *testing.T, install *testutil.Install, platform *platform,
) {
	t.Helper()

	joined, err := install.Register(t.Context(), &connections.RegisterRequest{
		VersionsUrl: platform.front.URL + versionsPath, Token: tokenA,
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	wantRegistered(t, install, "register")

	first := platform.credentials()
	send[[]v230.Version](
		t, platform, http.MethodGet, first.URL, first.Token, nil,
	)
	wantAccepted(t, install, "register", 1)

	id := joined.GetConnection().GetConnectionId()

	_, err = install.UpdateCredentials(
		t.Context(), &connections.UpdateCredentialsRequest{ConnectionId: id},
	)
	if err != nil {
		t.Fatalf("renew: %v", err)
	}

	wantRegistered(t, install, "renew")

	if platform.credentials().Token == first.Token || first.Token == "" {
		t.Error("the core sent no new token")
	}

	wantAccepted(t, install, "renew", 0)

	versions := send[[]v230.Version](
		t, platform, http.MethodGet, platform.credentials().URL,
		platform.credentials().Token, nil,
	)
	if len(versions) != 1 {
		t.Errorf("the versions are %v", versions)
	}

	wantAccepted(t, install, "renew and GET", 1)

	deleted, err := install.DeleteConnection(
		t.Context(), &connections.DeleteConnectionRequest{ConnectionId: id},
	)
	if err != nil || !deleted.GetPlatformUnregistered() ||
		platform.credentials().Token != "" {
		t.Errorf("unregister: %v, %v", deleted, err)
	}

	wantAccepted(t, install, "unregister", 0)
}

// wantAccepted checks how many of the tokens that gocpi ever sent still work.
func wantAccepted(
	t *testing.T, install *testutil.Install, step string, want int,
) {
	t.Helper()

	if got := install.Accepted(t); got != want {
		t.Errorf("%s: the core accepts %d tokens, want %d", step, got, want)
	}
}

// wantRegistered checks the only connection of the install.
func wantRegistered(t *testing.T, install *testutil.Install, step string) {
	t.Helper()

	list := install.List(t)
	if len(list) != 1 || list[0].GetStatus() != registered ||
		list[0].GetRoles()[0].GetPartyId() != "GOC" {
		t.Fatalf("%s: the connections are %v", step, list)
	}
}
