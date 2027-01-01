//go:build !unit && !functional

package connections_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// cause is the error of a closed database.
const cause = "database is closed"

// platform starts another platform, and returns the URL of its versions
// endpoint. Its credentials endpoint is the handler.
func platform(t *testing.T, credentials http.HandlerFunc) string {
	t.Helper()

	mux := http.NewServeMux()
	mux.Handle("/versions", send(`{"status_code":1000,"data":[`+
		`{"version":"2.3.0","url":"https://$HOST/details"}],`))
	mux.Handle("/details", send(`{"status_code":1000,"data":{`+
		`"version":"2.3.0","endpoints":[{"identifier":"credentials",`+
		`"role":"SENDER","url":"https://$HOST/credentials"}]},`))
	mux.Handle("/credentials", credentials)

	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)

	return server.URL + "/versions"
}

// accept answers with the credentials of a party.
func accept(partyID string) http.HandlerFunc {
	return send(`{"status_code":1000,"data":{"token":"` + aToken + `",` +
		`"url":"https://$HOST/versions","roles":[{"role":"CPO",` +
		`"party_id":"` + partyID + `","country_code":"NL",` +
		`"business_details":{"name":"A"}}]},`)
}

// send answers with the start of a body and a timestamp. $HOST is the address
// of the platform.
func send(start string) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		for _, name := range []string{"X-Request-ID", "X-Correlation-ID"} {
			writer.Header().Set(name, request.Header.Get(name))
		}

		writer.Header().Set("Content-Type", "application/json")

		//nolint:gosec // the client of the test shows no HTML
		_, _ = io.WriteString(writer, strings.ReplaceAll(
			start, "$HOST", request.Host,
		)+`"timestamp":"2027-01-01T00:00:00Z"}`)
	}
}
