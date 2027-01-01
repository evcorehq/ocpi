//go:build !functional && !integration

package connections_test

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/evcorehq/ocpi/internal/connections"
	"github.com/evcorehq/ocpi/internal/registry"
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
		"no Base64": "%",
		"no space":  encoded("2027-01-01T00:00:00Z"),
		"no time":   encoded("yesterday " + connectionID),
		"no UUID":   encoded("2027-01-01T00:00:00Z 1"),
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

// A token from outside never stops the program, and one that is accepted names
// one position.
func FuzzParsePageToken(f *testing.F) {
	f.Add("")
	f.Add(encoded("2027-01-01T00:00:00.5Z " + connectionID))
	f.Add(encoded("2027-01-01T00:00:00+01:00 " + connectionID))

	f.Fuzz(func(t *testing.T, text string) {
		first, err := connections.ParsePageToken(text)
		if err != nil || text == "" {
			return
		}

		second, err := connections.ParsePageToken(connections.PageToken(first))
		if err != nil || second.ID != first.ID ||
			!second.CreatedAt.Equal(first.CreatedAt) {
			t.Errorf("%q gives %+v, then %+v, %v", text, first, second, err)
		}
	})
}

func encoded(text string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(text))
}
