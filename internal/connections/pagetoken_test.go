//go:build !functional && !integration

package connections_test

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/evcorehq/ocpi/internal/connections"
	"github.com/evcorehq/ocpi/internal/registry"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	connectionID = "0194207b-0000-4000-8000-000000000001"

	// micros is a moment in 2027, with microseconds.
	micros = 1_798_794_487_654_321
)

// A page starts after the last connection of the page before, to the
// microsecond that PostgreSQL stores.
func TestPageToken_RoundTrip(t *testing.T) {
	t.Parallel()

	want := registry.Position{
		CreatedAt: time.UnixMicro(micros),
		ID:        connectionID,
	}

	got, err := connections.ParsePageToken(connections.PageToken(want))
	if err != nil {
		t.Fatal(err)
	}

	if !got.CreatedAt.Equal(want.CreatedAt) || got.ID != want.ID {
		t.Errorf("the position is %+v, want %+v", got, want)
	}
}

func TestParsePageToken_Empty(t *testing.T) {
	t.Parallel()

	got, err := connections.ParsePageToken("")
	if err != nil || !got.CreatedAt.IsZero() || got.ID != "" {
		t.Errorf("got %+v and the error %v, want the start", got, err)
	}
}

func TestParsePageToken_Wrong(t *testing.T) {
	t.Parallel()

	for name, text := range map[string]string{
		"no Base64":    "%",
		"no space":     encoded("2027-01-01T00:00:00Z"),
		"no time":      encoded("yesterday " + connectionID),
		"another zone": encoded("2027-01-01T00:00:00+01:00 " + connectionID),
		"a year before 0": encoded(
			"0000-01-01T00:00:00+01:00 " + connectionID,
		),
		"no UUID": encoded("2027-01-01T00:00:00Z 1"),
		"two IDs": encoded(
			"2027-01-01T00:00:00Z " + connectionID + " " + connectionID,
		),
	} {
		got, err := connections.ParsePageToken(text)
		if err == nil {
			t.Errorf("%s: got %+v, want an error", name, got)
		}
	}
}

// A token from outside never stops the program, and one that is accepted is
// a token of ours.
func FuzzParsePageToken(f *testing.F) {
	f.Add("")
	f.Add(encoded("2027-01-01T00:00:00.5Z " + connectionID))
	f.Add(encoded("yesterday " + connectionID))

	f.Fuzz(func(t *testing.T, text string) {
		got, err := connections.ParsePageToken(text)
		if err != nil {
			wantInvalid(t, err)
		}

		if err != nil || text == "" {
			wantStart(t, got)

			return
		}

		if again := connections.PageToken(got); again != text {
			t.Errorf("%q gives %+v, which has the token %q", text, got, again)
		}
	})
}

func encoded(text string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(text))
}

// wantInvalid checks the status of a wrong request.
func wantInvalid(t *testing.T, err error) {
	t.Helper()

	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("got %v, want %v", err, codes.InvalidArgument)
	}
}

// wantStart checks that the position is the zero value.
func wantStart(t *testing.T, got registry.Position) {
	t.Helper()

	var start registry.Position
	if got != start {
		t.Errorf("the position is %+v, want the zero value", got)
	}
}
