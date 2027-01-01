package coreapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/evcorehq/ocpi/internal/registry"
)

var (
	errUnauthorized = errors.New("the bearer token is missing or unknown")
	errForbidden    = errors.New("the caller may not use this operation")
	errNoOperation  = errors.New("the Core API has no such operation")
	errBody         = errors.New("want a JSON object with a token")
)

// methodError means that the path has another method.
type methodError struct{ allowed string }

func (e methodError) Error() string { return "want the method " + e.allowed }

// answer is a complete answer.
type answer struct {
	code        int
	contentType string
	// name and value are one more header, if there is one.
	name, value string
	body        any
}

// nothing is the answer next to an error.
//
//nolint:gochecknoglobals // the zero value, which nothing changes
var nothing answer

// problem is the Problem of the contract (RFC 9457). The type about:blank means
// that the status says it all.
type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

func success(body any) answer {
	return answer{
		code: http.StatusOK, contentType: "application/json",
		name: "", value: "", body: body,
	}
}

// problemOf returns the answer for an error. The text of a fault of our own
// goes only to the log.
func (s *Server) problemOf(request *http.Request, err error) answer {
	code, text, name, value := http.StatusInternalServerError,
		"internal error", "", ""

	var wrongMethod methodError

	switch {
	case errors.Is(err, errUnauthorized):
		code, text = http.StatusUnauthorized, err.Error()
		name, value = "WWW-Authenticate", "Bearer"
	case errors.Is(err, errForbidden):
		code, text = http.StatusForbidden, err.Error()
	case errors.Is(err, errNoOperation):
		code, text = http.StatusNotFound, err.Error()
	case errors.Is(err, registry.ErrUnknown):
		code, text = http.StatusNotFound, "the core does not know it"
	case errors.Is(err, errBody):
		code, text = http.StatusBadRequest, err.Error()
	case errors.As(err, &wrongMethod):
		code, text = http.StatusMethodNotAllowed, err.Error()
		name, value = "Allow", wrongMethod.allowed
	default:
		s.log.LogAttrs(
			request.Context(), slog.LevelError, "the Core API failed",
			slog.String("method", request.Method), slog.Any("error", err),
		)
	}

	return answer{
		code: code, contentType: "application/problem+json",
		name: name, value: value,
		body: problem{
			Type: "about:blank", Title: http.StatusText(code),
			Status: code, Detail: text,
		},
	}
}

// write sends the answer. No cache may keep it, because it can hold a token.
func (a answer) write(writer http.ResponseWriter) {
	header := writer.Header()
	header.Set("Content-Type", a.contentType)
	header.Set("Cache-Control", "no-store")

	if a.name != "" {
		header.Set(a.name, a.value)
	}

	writer.WriteHeader(a.code)

	// The caller left if this fails, and the status is sent already.
	//nolint:errchkjson // text, numbers and lists of them
	_ = json.NewEncoder(writer).Encode(a.body)
}
