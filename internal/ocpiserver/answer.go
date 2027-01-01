package ocpiserver

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/evcorehq/ocpi/internal/handshake"
	"github.com/evcorehq/ocpi/internal/peer"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/message"
	"github.com/evcorehq/ocpi230types"
)

// The methods for the header Allow. A platform that is registered cannot use
// POST, and one that is not cannot use PUT and DELETE.
const (
	allowedPending    = "GET, POST"
	allowedRegistered = "GET, PUT, DELETE"
)

// result is an answer without its headers.
type result struct {
	http int
	ocpi ocpi230http.StatusCode
	data json.RawMessage
	// text is the status message, for the other platform.
	text string
	// allow is the header Allow of an HTTP 405.
	allow string
	// cause is the error for our log.
	cause error
}

// level returns the log level: a fault of ours is an error, and a registration
// that fails is worth a look.
func (r result) level() slog.Level {
	switch {
	case r.ocpi == ocpi230http.StatusCodeServerError:
		return slog.LevelError
	case r.cause != nil:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}

func success(status int, data json.RawMessage) result {
	return result{
		http: status, ocpi: ocpi230http.StatusCodeSuccess, data: data,
		text: "", allow: "", cause: nil,
	}
}

// failure is an answer whose text is the error.
func failure(status int, code ocpi230http.StatusCode, cause error) result {
	return result{
		http: status, ocpi: code, data: nil,
		text: cause.Error(), allow: "", cause: cause,
	}
}

// unauthorized gives no reason, because the caller is not known.
func unauthorized(cause error) result {
	return result{
		http: http.StatusUnauthorized, ocpi: ocpi230http.StatusCodeClientError,
		data: nil, text: "a valid credentials token is required", allow: "",
		cause: cause,
	}
}

// fault is an error of ours. Only the log has its text.
func fault(status int, cause error) result {
	return result{
		http: status, ocpi: ocpi230http.StatusCodeServerError, data: nil,
		text: "internal error", allow: "", cause: cause,
	}
}

func notAllowed(allow string) result {
	return result{
		http: http.StatusMethodNotAllowed,
		ocpi: ocpi230http.StatusCodeClientError, data: nil,
		text: "method not allowed", allow: allow, cause: nil,
	}
}

func notFound() result {
	return result{
		http: http.StatusNotFound, ocpi: ocpi230http.StatusCodeClientError,
		data: nil, text: "there is no such endpoint", allow: "", cause: nil,
	}
}

// wrong is the answer to a request that we cannot read. "When the request
// syntax is not valid", the spec uses an HTTP 400, and for a wrong value the
// OCPI status 2001 (OCPI 2.3.0 Edition 2, Status codes).
func wrong(cause error) result {
	var tooLarge *http.MaxBytesError

	switch {
	case errors.As(cause, &tooLarge):
		return failure(http.StatusRequestEntityTooLarge,
			ocpi230http.StatusCodeClientError, cause)
	case errors.Is(cause, ocpi230http.ErrInvalidJSON), !isValidation(cause):
		return failure(http.StatusBadRequest,
			ocpi230http.StatusCodeClientError, cause)
	default:
		return failure(http.StatusOK,
			ocpi230http.StatusCodeInvalidParameters, cause)
	}
}

// isValidation reports whether the error is about a value of the request.
func isValidation(cause error) bool {
	var invalid *ocpi230types.ValidationError

	return errors.As(cause, &invalid)
}

func allowed(status registry.Status) string {
	if status == registry.StatusRegistered {
		return allowedRegistered
	}

	return allowedPending
}

// answer returns our credentials, or the answer to the error.
func answer(status int, ours ocpi230http.Credentials, err error) result {
	if err != nil {
		return refusal(err)
	}

	data, err := ocpi230http.Encode(ours)
	if err != nil {
		return fault(http.StatusOK, err)
	}

	return success(status, data)
}

// refusal is the answer to an error of the handshake.
func refusal(err error) result {
	switch {
	case errors.Is(err, registry.ErrRegistered):
		return notAllowed(allowedRegistered)
	case errors.Is(err, registry.ErrNotRegistered):
		return notAllowed(allowedPending)
	case errors.Is(err, registry.ErrUnknown):
		// Another request made the token invalid in the meantime.
		return unauthorized(err)
	}

	for _, known := range []struct {
		cause error
		code  ocpi230http.StatusCode
	}{
		{handshake.ErrCredentials, ocpi230http.StatusCodeInvalidParameters},
		{peer.ErrVersion, ocpi230http.StatusCodeUnsupportedVersion},
		{peer.ErrEndpoints, ocpi230http.StatusCodeNoMatchingEndpoints},
		{peer.ErrNoAnswer, ocpi230http.StatusCodeClientAPIUnusable},
		{peer.ErrRefused, ocpi230http.StatusCodeClientAPIUnusable},
	} {
		if errors.Is(err, known.cause) {
			return failure(http.StatusOK, known.code, err)
		}
	}

	return fault(http.StatusOK, err)
}

// write sends the result with the message IDs.
func (s *Server) write(
	writer http.ResponseWriter, ids ocpi230http.MessageIDs, sent result,
) {
	var (
		routing ocpi230http.Routing
		page    ocpi230http.PageResponse
	)

	header := writer.Header()
	// Credentials hold a token.
	header.Set("Cache-Control", "no-store")

	if sent.http == http.StatusUnauthorized {
		header.Set("WWW-Authenticate", "Token")
	}

	if sent.allow != "" {
		header.Set("Allow", sent.allow)
	}

	err := message.Response{
		HTTPStatus: sent.http,
		Headers:    message.Headers{IDs: ids, Routing: routing},
		Page:       page,
		Location:   nil,
		Body: ocpi230http.Response{
			Data:          sent.data,
			StatusCode:    sent.ocpi,
			StatusMessage: statusMessage(sent.text),
			Timestamp:     timestamp(s.now()),
			Unknown:       nil,
		},
	}.Write(writer)
	if err != nil {
		s.log.Warn("the answer was not sent", "error", err)
	}
}

// maxText is the number of characters that a status message has at most.
const maxText = 1000

// statusMessage returns nil for an empty text. An error with several lines
// becomes one line, because OCPI allows only printable characters.
func statusMessage(text string) *ocpi230types.String {
	const space = ' '

	printable := []rune(strings.Map(func(char rune) rune {
		if unicode.IsPrint(char) {
			return char
		}

		return space
	}, text))

	content, err := ocpi230types.NewString(
		string(printable[:min(len(printable), maxText)]),
	)
	if text == "" || err != nil {
		return nil
	}

	return &content
}

// timestamp returns the time in seconds. This form is always valid.
func timestamp(now time.Time) ocpi230types.DateTime {
	value, _ := ocpi230types.NewDateTime(now.UTC().Format(time.RFC3339))

	return value
}
