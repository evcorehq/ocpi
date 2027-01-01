package peer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/evcorehq/ocpi/internal/messageid"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/message"
	"github.com/evcorehq/ocpi230types"
)

// call is one request. It implements [message.Request].
type call struct {
	name     string
	method   string
	endpoint ocpi230types.URL
	token    ocpi230http.CredentialsToken
	body     json.RawMessage
	// secret is the token in the body, or token again.
	secret ocpi230http.CredentialsToken
}

// Method returns the HTTP method.
func (c call) Method() string { return c.method }

// URL returns the endpoint: Versions and Credentials have no other URL.
func (call) URL(endpoint ocpi230types.URL) (string, error) {
	return endpoint.Value(), nil
}

// Body returns our credentials, or nil.
func (c call) Body() json.RawMessage { return c.body }

// noAnswer returns an [ErrNoAnswer] with the cause as text. A platform can
// repeat a token in its answer, so the text leaves the tokens out.
func (c call) noAnswer(cause error) error {
	text := cause.Error()

	for _, token := range []string{c.token.Value(), c.secret.Value()} {
		if token == "" {
			continue
		}

		for _, form := range []string{
			token,
			base64.StdEncoding.EncodeToString([]byte(token)),
			// The form of a token in an error that quotes the answer.
			strings.TrimPrefix(
				strings.TrimSuffix(strconv.Quote(token), `"`), `"`,
			),
		} {
			text = strings.ReplaceAll(text, form, "[token]")
		}
	}

	return fmt.Errorf("%s: %w: %s", c.name, ErrNoAnswer, text)
}

// send sends the request and returns an answer that reports success.
func (c Client) send(
	ctx context.Context, sent call,
) (message.Response, error) {
	var none message.Response

	err := CheckURL(sent.endpoint)
	if err != nil {
		return none, sent.noAnswer(err)
	}

	timeout := ChangeTimeout
	if sent.method == http.MethodGet {
		timeout = readTimeout
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	answer, err := c.roundTrip(ctx, sent)
	if err != nil {
		return none, sent.noAnswer(err)
	}

	if answer.CheckSuccess() != nil {
		return none, RefusedError{
			Request:    sent.name,
			HTTPStatus: answer.HTTPStatus,
			OcpiStatus: answer.Body.StatusCode,
		}
	}

	return answer, nil
}

// roundTrip sends the request and reads the whole answer.
func (c Client) roundTrip(
	ctx context.Context, sent call,
) (message.Response, error) {
	var (
		none    message.Response
		routing ocpi230http.Routing
	)

	headers := message.Headers{IDs: messageid.New(), Routing: routing}

	request, err := message.NewRequest(ctx, message.RequestFields{
		Endpoint: sent.endpoint, Token: sent.token,
		Headers: headers, Request: sent,
	})
	if err != nil {
		return none, fmt.Errorf("create the request: %w", err)
	}

	received, err := c.http.Do(request)
	if err != nil {
		return none, fmt.Errorf("send: %w", err)
	}

	defer func() { _ = received.Body.Close() }()

	received.Body = http.MaxBytesReader(nil, received.Body, maxAnswer)

	answer, err := message.ReadResponse(received, headers)
	if err != nil {
		return none, fmt.Errorf(
			"read the answer with HTTP status %d: %w", received.StatusCode, err,
		)
	}

	return answer, nil
}
