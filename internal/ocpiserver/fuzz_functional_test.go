//go:build !unit && !integration

package ocpiserver_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpi/internal/handshake"
	"github.com/evcorehq/ocpi/internal/ocpiserver"
	"github.com/evcorehq/ocpi230http"
)

// echo is a Credentials that accepts every platform and every credentials.
type echo struct{}

func (echo) Authenticate(
	context.Context, ocpi230http.CredentialsToken,
) (handshake.Caller, error) {
	var known handshake.Caller

	return known, nil
}

func (echo) Get(
	context.Context, handshake.Caller,
) (ocpi230http.Credentials, error) {
	return ocpi230http.Credentials{}, handshake.ErrCredentials
}

func (echo) Post(
	_ context.Context, _ handshake.Caller, theirs ocpi230http.Credentials,
) (ocpi230http.Credentials, error) {
	return theirs, nil
}

func (echo) Put(
	_ context.Context, _ handshake.Caller, theirs ocpi230http.Credentials,
) (ocpi230http.Credentials, error) {
	return theirs, nil
}

func (echo) Delete(context.Context, handshake.Caller) error { return nil }

// No header and no body causes a panic or an HTTP 5xx, and each answer is an
// OCPI response.
func FuzzCredentialsRequest(f *testing.F) {
	f.Add("POST", "Token YQ==", "1", "2", "application/json", `{"token":"a",`+
		`"url":"https://a.example","roles":[{"role":"CPO","party_id":"TNM",`+
		`"country_code":"NL","business_details":{"name":"a"}}]}`)
	f.Add("GET", "Token", "", "", "", "")
	f.Add("PUT", "token YQo=", "\x00", "é", "text/html", "[null]")

	server, err := ocpiserver.New(ocpiserver.Config{
		Credentials: echo{}, PublicURL: "https://ocpi.example", Modules: nil,
		Log: slog.New(slog.DiscardHandler), Now: time.Now,
	})
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(
		t *testing.T, method, authorization, messageID, traceID, media,
		body string,
	) {
		request := httptest.NewRequestWithContext(
			t.Context(), http.MethodPost, "/ocpi/2.3.0/credentials",
			strings.NewReader(body),
		)
		request.Method = method
		request.Header = http.Header{
			"Authorization":    {authorization},
			"X-Request-Id":     {messageID},
			"X-Correlation-Id": {traceID},
			"Content-Type":     {media},
		}

		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, request)

		_, err := ocpi230http.ParseResponse(recorder.Body.Bytes())
		if recorder.Code >= http.StatusInternalServerError || err != nil {
			t.Errorf("the answer is HTTP %d, %v", recorder.Code, err)
		}
	})
}
