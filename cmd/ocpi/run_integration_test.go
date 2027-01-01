//go:build !unit && !functional

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/evcorehq/testkit/testdb"
	"github.com/jackc/pgx/v5/stdlib"
)

var errDriver = errors.New("the driver is not pgx")

//nolint:gosec // names and tokens of a test
const (
	envDatabase   = "OCPI_DATABASE_URL"
	envTokenKey   = "OCPI_TOKEN_KEY"
	envAddress    = "OCPI_LISTEN_ADDRESS"
	envAPIAddress = "OCPI_API_LISTEN_ADDRESS"

	scheme = "http://"
	// one result fits in the channel of a goroutine.
	one = 1
	// noAnswer is the code of a request without an answer.
	noAnswer = 0

	// ownerOnly lets only the owner read and change a file.
	ownerOnly = 0o600

	aKey         = "000102030405060708090a0b0c0d0e0f"
	gatewayToken = "the-token-of-the-gateway-" + aKey
	modulesToken = "the-token-of-the-modules-" + aKey
	apiToken     = "the-token-of-the-csms-----" + aKey

	aRole = `{"role":"CPO","partyId":"TNM","countryCode":"NL",` +
		`"businessDetails":{"name":"A"}}`
)

// program is a running core.
type program struct {
	// stop is the signal. end also waits, and returns the result of run.
	stop context.CancelFunc
	end  func() error
	// public and api are the URLs of the two addresses.
	public, api string
	lookup      func(name string) (string, bool)
}

// environment returns settings for a database of its own, as os.LookupEnv
// does. The changes win.
func environment(
	t *testing.T, changes map[string]string,
) func(name string) (string, bool) {
	t.Helper()

	values := map[string]string{
		envDatabase:          databaseURL(t),
		"OCPI_PUBLIC_URL":    "https://ocpi.example",
		envTokenKey:          aKey + aKey,
		"OCPI_GATEWAY_TOKEN": gatewayToken,
		"OCPI_MODULES_TOKEN": modulesToken,
		"OCPI_API_TOKEN":     apiToken,
		envAddress:           "127.0.0.1:0",
		envAPIAddress:        "127.0.0.1:0",
	}
	maps.Copy(values, changes)

	return func(name string) (string, bool) {
		value, isSet := values[name]

		return value, isSet
	}
}

// databaseURL returns the URL of a new database.
func databaseURL(t *testing.T) string {
	t.Helper()

	conn, err := testdb.Pool(t).Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close() //nolint:errcheck // the test ends after this

	var address url.URL

	err = conn.Raw(func(driver any) error {
		raw, isPgx := driver.(*stdlib.Conn)
		if !isPgx {
			return errDriver
		}

		config := raw.Conn().Config()
		//nolint:exhaustruct_v5 // the other fields keep their defaults
		address = url.URL{
			Scheme: "postgres",
			User:   url.UserPassword(config.User, config.Password),
			Host:   fmt.Sprintf("%s:%d", config.Host, config.Port),
			Path:   config.Database, RawQuery: "sslmode=disable",
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return address.String()
}

// start runs the program until its addresses are open.
func start(t *testing.T, changes map[string]string) program {
	t.Helper()

	ctx, stop := context.WithCancel(t.Context())
	reader, writer := io.Pipe()
	lookup := environment(t, changes)
	ended := make(chan error, one)
	end := sync.OnceValue(func() error {
		stop()

		return <-ended
	})

	// The database goes away only after the end of the core.
	t.Cleanup(func() { _ = end() })

	go func() {
		err := run(ctx, lookup, writer)
		_ = writer.Close()

		ended <- err
	}()

	lines := bufio.NewScanner(reader)
	for lines.Scan() {
		//nolint:tagliatelle // the names in the log
		var line struct {
			Message string `json:"msg"`
			Public  string `json:"listen_address"`
			API     string `json:"api_listen_address"`
		}

		_ = json.Unmarshal(lines.Bytes(), &line)

		if line.Message == "core ready" {
			go func() { _, _ = io.Copy(io.Discard, reader) }()

			return program{
				stop: stop, end: end, lookup: lookup,
				public: scheme + line.Public, api: scheme + line.API,
			}
		}
	}

	var none program

	t.Fatalf("the core did not start: %v", end())

	return none
}

// answer is the answer to a request, or the error of the client.
type answer struct {
	code int
	text string
	err  error
}

// call sends a request with a bearer token, and returns the status code and the
// body.
func call(
	t *testing.T, method, address, token string, body io.Reader,
) (int, string) {
	t.Helper()

	got := send(t.Context(), method, address, token, body)
	if got.err != nil {
		t.Fatal(got.err)
	}

	return got.code, got.text
}

// send is call for a goroutine, which can't stop the test.
func send(
	ctx context.Context, method, address, token string, body io.Reader,
) answer {
	request, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return answer{code: noAnswer, text: "", err: err}
	}

	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Expect", "100-continue")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return answer{code: noAnswer, text: "", err: err}
	}
	defer response.Body.Close() //nolint:errcheck // the test ends after this

	text, err := io.ReadAll(response.Body)

	return answer{code: response.StatusCode, text: string(text), err: err}
}

// Each part of the program answers on its address.
func TestRun_Serves(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "modules.conf")

	err := os.WriteFile(
		file, []byte("locations SENDER http://locations:8080\n"), ownerOnly,
	)
	if err != nil {
		t.Fatal(err)
	}

	core := start(t, map[string]string{"OCPI_MODULES_FILE": file})

	code, text := call(t, http.MethodPut, core.api+"/v1/roles", apiToken,
		strings.NewReader(`{"roles":[`+aRole+`]}`))
	if code != http.StatusOK {
		t.Fatalf("set the roles: %d %s", code, text)
	}

	code, text = call(t, http.MethodPost, core.api+"/v1/connections", apiToken,
		strings.NewReader("{}"))

	var invitation struct {
		Token       string `json:"token"`
		VersionsURL string `json:"versionsUrl"`
	}

	err = json.Unmarshal([]byte(text), &invitation)
	if code != http.StatusOK || err != nil || invitation.Token == "" ||
		invitation.VersionsURL != "https://ocpi.example/ocpi/versions" {
		t.Fatalf("make a connection: %d %s", code, text)
	}

	code, text = call(t, http.MethodPost, core.api+"/v0/token-checks",
		gatewayToken, strings.NewReader(`{"token":"`+invitation.Token+`"}`))
	if code != http.StatusOK || !strings.Contains(text, `"registered":false`) {
		t.Errorf("check the token: %d %s", code, text)
	}

	code, _ = call(t, http.MethodGet, core.public+"/ocpi/versions", "",
		http.NoBody)
	if code != http.StatusUnauthorized {
		t.Errorf("read the versions without a token: %d", code)
	}

	core.wantStop(t)
}

// A request that runs when the signal comes gets its answer.
func TestRun_StopsCleanly(t *testing.T) {
	t.Parallel()

	core := start(t, nil)
	body, writer := io.Pipe()
	answered := make(chan answer, one)

	go func() {
		answered <- send(
			t.Context(), http.MethodPut, core.api+"/v1/roles", apiToken, body,
		)
	}()

	// The client sends the body when the server asks for it.
	_, _ = io.WriteString(writer, `{"roles":[`)

	core.stop()
	waitUntilClosed(t, core)

	_, _ = io.WriteString(writer, aRole+`]}`)
	_ = writer.Close()

	if got := <-answered; got.err != nil || got.code != http.StatusOK {
		t.Errorf("the running request got %+v", got)
	}

	core.wantStop(t)
}

// wantStop stops the core, and checks that it ends without an error.
func (p program) wantStop(t *testing.T) {
	t.Helper()

	err := p.end()
	if err != nil {
		t.Errorf("run: %v", err)
	}
}

// waitUntilClosed waits until the core takes no new connection.
func waitUntilClosed(t *testing.T, core program) {
	t.Helper()

	const pause = 5 * time.Millisecond

	var dialer net.Dialer

	for {
		conn, err := dialer.DialContext(
			t.Context(), "tcp", strings.TrimPrefix(core.api, scheme),
		)
		if err != nil {
			return
		}

		_ = conn.Close()

		time.Sleep(pause)
	}
}

// The program says what is wrong, and shows no secret.
func TestRun_Fails(t *testing.T) {
	t.Parallel()

	taken := start(t, nil)
	address := strings.TrimPrefix(taken.api, scheme)

	for name, test := range map[string]struct {
		changes map[string]string
		text    string
	}{
		"a wrong setting": {
			map[string]string{envTokenKey: ""}, envTokenKey,
		},
		"no module file": {
			map[string]string{"OCPI_MODULES_FILE": "/missing"}, "/missing",
		},
		"a wrong database URL": {
			map[string]string{envDatabase: "postgres://a:secret@:x"},
			"database",
		},
		"a wrong database text": {
			map[string]string{
				envDatabase: "host=a user=a password = secret port=x",
			}, envDatabase,
		},
		"no database": {
			map[string]string{
				envDatabase: "postgres://127.0.0.1:1/a?password=secret",
			}, "database",
		},
		"a taken address": {
			map[string]string{envAddress: address},
			"other platforms",
		},
		"a taken API address": {
			map[string]string{envAPIAddress: address}, "APIs",
		},
	} {
		err := run(t.Context(), environment(t, test.changes), io.Discard)
		if err == nil || !strings.Contains(err.Error(), test.text) ||
			strings.Contains(err.Error(), "secret") {
			t.Errorf("%s: got %v, want an error with %s", name, err, test.text)
		}
	}
}

func TestHealthcheck(t *testing.T) {
	t.Parallel()

	core := start(t, nil)
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(core.api, scheme))

	for _, host := range []string{"", "0.0.0.0", "127.0.0.1"} {
		err := healthcheck(t.Context(), environment(t, map[string]string{
			envAPIAddress: net.JoinHostPort(host, port),
		}))
		if err != nil {
			t.Errorf("the host %q: %v", host, err)
		}
	}

	core.wantStop(t)

	err := healthcheck(t.Context(), environment(t, map[string]string{
		envAPIAddress: net.JoinHostPort("", port),
	}))
	if err == nil {
		t.Error("a core that stopped is healthy")
	}
}
