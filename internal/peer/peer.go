// Package peer calls the Versions and Credentials modules of another platform.
//
// The other platform chooses each URL that the core calls. So the client
// accepts only https, follows no redirect, reads at most 1 MiB, and refuses an
// address of our own network (docs/adr/0018).
package peer

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/message"
	"github.com/evcorehq/ocpi230types"
)

var (
	// ErrNoAnswer means that the other platform gave no valid answer. After a
	// POST or a PUT it can have accepted the request.
	ErrNoAnswer = errors.New("no valid answer from the other platform")
	// ErrRefused means that the other platform answered with an error. The
	// error is a [RefusedError].
	ErrRefused = errors.New("the other platform refused the request")
	// ErrVersion means that the other platform does not offer OCPI 2.3.0.
	ErrVersion = errors.New("the other platform does not offer OCPI 2.3.0")
	// ErrEndpoints means that the other platform lists no credentials endpoint.
	ErrEndpoints = errors.New(
		"the other platform lists no credentials endpoint",
	)

	errScheme  = errors.New("want an https URL with a host")
	errVersion = errors.New("the details are of another version")
)

// RefusedError is a valid answer that reports an error.
type RefusedError struct {
	// Request names the request, such as "POST credentials".
	Request    string
	HTTPStatus int
	OcpiStatus ocpi230http.StatusCode
}

// Error returns the request and both status codes.
func (e RefusedError) Error() string {
	return fmt.Sprintf("%s: %v with HTTP status %d and OCPI status %d",
		e.Request, ErrRefused, e.HTTPStatus, e.OcpiStatus)
}

// Unwrap returns [ErrRefused].
func (RefusedError) Unwrap() error { return ErrRefused }

// Details is what the other platform offers for OCPI 2.3.0.
type Details struct {
	// Versions is the URL of its versions endpoint.
	Versions ocpi230types.URL
	// Credentials is the URL of its Credentials module.
	Credentials ocpi230types.URL
	// Endpoints has every endpoint, as the platform lists it.
	Endpoints []ocpi230http.Endpoint
}

// Discover reads the versions of the other platform, and its details for OCPI
// 2.3.0. It returns [ErrVersion], [ErrEndpoints], [ErrRefused] or
// [ErrNoAnswer].
func (c Client) Discover(
	ctx context.Context,
	versions ocpi230types.URL,
	token ocpi230http.CredentialsToken,
) (Details, error) {
	var none Details

	detailsURL, err := c.version(ctx, call{
		name: "GET versions", method: http.MethodGet,
		endpoint: versions, token: token, body: nil, secret: token,
	})
	if err != nil {
		return none, err
	}

	endpoints, err := c.details(ctx, call{
		name: "GET version details", method: http.MethodGet,
		endpoint: detailsURL, token: token, body: nil, secret: token,
	})
	if err != nil {
		return none, err
	}

	for _, endpoint := range endpoints {
		if endpoint.Identifier == ocpi230http.ModuleIDCredentials {
			return Details{
				Versions:    versions,
				Credentials: endpoint.Url,
				Endpoints:   endpoints,
			}, nil
		}
	}

	return none, ErrEndpoints
}

// Post registers us with the other platform, and returns its credentials. It
// returns [ErrRefused] or [ErrNoAnswer]. Any other error is about our own
// credentials: then it sent no request.
func (c Client) Post(
	ctx context.Context,
	endpoint ocpi230types.URL,
	token ocpi230http.CredentialsToken,
	ours ocpi230http.Credentials,
) (ocpi230http.Credentials, error) {
	return c.exchange(ctx, http.MethodPost, endpoint, token, ours)
}

// Put changes our credentials at the other platform, and returns its own. It
// returns the same errors as Post.
func (c Client) Put(
	ctx context.Context,
	endpoint ocpi230types.URL,
	token ocpi230http.CredentialsToken,
	ours ocpi230http.Credentials,
) (ocpi230http.Credentials, error) {
	return c.exchange(ctx, http.MethodPut, endpoint, token, ours)
}

// Delete tells the other platform that the connection ends. It returns
// [ErrRefused] or [ErrNoAnswer].
func (c Client) Delete(
	ctx context.Context,
	endpoint ocpi230types.URL,
	token ocpi230http.CredentialsToken,
) error {
	_, err := c.send(ctx, call{
		name: "DELETE credentials", method: http.MethodDelete,
		endpoint: endpoint, token: token, body: nil, secret: token,
	})

	return err
}

// CheckURL returns an error if the URL is not https or has no host. The spec
// protects the interfaces "with SSL", and another scheme would show the token.
func CheckURL(address ocpi230types.URL) error {
	parsed, err := url.Parse(address.Value())
	if err != nil || parsed.Hostname() == "" ||
		!strings.EqualFold(parsed.Scheme, "https") {
		return errScheme
	}

	return nil
}

// version returns the URL of the details for OCPI 2.3.0. An entry with a fault
// does not hide the others.
func (c Client) version(
	ctx context.Context, sent call,
) (ocpi230types.URL, error) {
	var none ocpi230types.URL

	answer, err := c.send(ctx, sent)
	if err != nil {
		return none, err
	}

	listed, err := message.ListIn[ocpi230http.Version](answer)
	if err != nil {
		return none, sent.noAnswer(err)
	}

	for _, item := range listed {
		if item.Value.Version == ocpi230http.VersionNumber230 {
			return item.Value.Url, nil
		}
	}

	return none, ErrVersion
}

// details returns the endpoints for OCPI 2.3.0. Each one must be https.
func (c Client) details(
	ctx context.Context, sent call,
) ([]ocpi230http.Endpoint, error) {
	answer, err := c.send(ctx, sent)
	if err != nil {
		return nil, err
	}

	details, err := message.ObjectIn[ocpi230http.VersionDetails](answer)
	if err != nil {
		return nil, sent.noAnswer(err)
	}

	if details.Value.Version != ocpi230http.VersionNumber230 {
		return nil, sent.noAnswer(errVersion)
	}

	for _, endpoint := range details.Value.Endpoints {
		err = CheckURL(endpoint.Url)
		if err != nil {
			return nil, sent.noAnswer(fmt.Errorf(
				"endpoint %s: %w", endpoint.Identifier, err,
			))
		}
	}

	return details.Value.Endpoints, nil
}

// exchange sends our credentials and returns those of the other platform.
func (c Client) exchange(
	ctx context.Context,
	method string,
	endpoint ocpi230types.URL,
	token ocpi230http.CredentialsToken,
	ours ocpi230http.Credentials,
) (ocpi230http.Credentials, error) {
	var none ocpi230http.Credentials

	body, err := ocpi230http.Encode(ours)
	if err != nil {
		return none, fmt.Errorf("our credentials: %w", err)
	}

	sent := call{
		name: method + " credentials", method: method,
		endpoint: endpoint, token: token, body: body, secret: ours.Token,
	}

	answer, err := c.send(ctx, sent)
	if err != nil {
		return none, err
	}

	theirs, err := message.ObjectIn[ocpi230http.Credentials](answer)
	if err != nil {
		return none, sent.noAnswer(err)
	}

	err = CheckURL(theirs.Value.Url)
	if err != nil {
		return none, sent.noAnswer(fmt.Errorf("its versions URL: %w", err))
	}

	return theirs.Value, nil
}
