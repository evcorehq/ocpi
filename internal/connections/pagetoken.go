package connections

import (
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/evcorehq/ocpi/internal/registry"
)

var (
	errPageToken = errors.New("want the next_page_token of a page")

	idPattern = regexp.MustCompile(
		`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`,
	)
)

// PageToken returns the page token of a position.
func PageToken(after registry.Position) string {
	return base64.RawURLEncoding.EncodeToString([]byte(
		after.CreatedAt.UTC().Format(time.RFC3339Nano) + " " + after.ID,
	))
}

// ParsePageToken returns the position of a page token. An empty text is the
// start of the list. Its error is an INVALID_ARGUMENT.
func ParsePageToken(text string) (registry.Position, error) {
	const field = "page_token"

	var start registry.Position

	if text == "" {
		return start, nil
	}

	plain, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		return start, invalid(field, errPageToken)
	}

	moment, connectionID, _ := strings.Cut(string(plain), " ")

	createdAt, err := time.Parse(time.RFC3339Nano, moment)
	if err != nil || !idPattern.MatchString(connectionID) {
		return start, invalid(field, errPageToken)
	}

	after := registry.Position{CreatedAt: createdAt, ID: connectionID}
	if PageToken(after) != text {
		return start, invalid(field, errPageToken)
	}

	return after, nil
}

// pageSize returns the number of connections of a page.
func pageSize(asked int32) (int32, error) {
	switch {
	case asked < none || asked > maxPageSize:
		//nolint:err113 // the text is for a person
		return none, invalid("page_size", fmt.Errorf(
			"want 0 to %d", maxPageSize,
		))
	case asked == none:
		return defaultPageSize, nil
	default:
		return asked, nil
	}
}
