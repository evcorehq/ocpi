// Package registry has the rules of the connections to other platforms: which
// roles and endpoints a connection can have, and which connection belongs to a
// party.
//
// It knows no HTTP and no SQL. docs/data-model.md describes the model.
package registry

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/evcorehq/ocpi230http"
)

// none is the length of an empty list.
const none = 0

// Status is the state of a connection.
type Status string

const (
	// StatusPending means that the registration is not complete.
	StatusPending Status = "PENDING"
	// StatusRegistered means that both platforms can call each other.
	StatusRegistered Status = "REGISTERED"
)

var (
	// ErrUnknown means that there is no such connection, or that no
	// connection has the token.
	ErrUnknown = errors.New("unknown connection or token")
	// ErrRegistered means that a platform registers for the second time.
	ErrRegistered = errors.New("the platform is already registered")
	// ErrNotRegistered means that the operation needs a registered platform.
	ErrNotRegistered = errors.New("the platform is not registered")
	// ErrRenewing means that another renewal of the credentials is running.
	ErrRenewing = errors.New("a renewal is running")
	// ErrRole means that a country code or a party ID has a wrong form, or
	// that a party has the same role twice.
	ErrRole = errors.New("the role is not valid")
)

// Connection is the registration with one other platform.
type Connection struct {
	// ID is the UUID that the core gave to the connection.
	ID     string
	Status Status
	// VersionsURL is the versions endpoint of the platform. Empty while it is
	// not known.
	VersionsURL string
	// OcpiVersion is the version of the connection. Empty while it is not
	// known.
	OcpiVersion ocpi230http.VersionNumber
	// Hub is the Hub party of the platform. Nil: it is not a Hub.
	Hub       *ocpi230http.Party
	Roles     []ocpi230http.CredentialsRole
	Endpoints []ocpi230http.Endpoint
	CreatedAt time.Time
}

// Position is a place in the list of connections: after the connection with
// this time and this ID. The zero value is the start of the list.
type Position struct {
	CreatedAt time.Time
	ID        string
}

// TokenHash is the hash of one of our own tokens.
type TokenHash = [32]byte

// Registration is what a successful POST or PUT of the Credentials module
// changes at once.
type Registration struct {
	ConnectionID string
	// Used is the hash of our token that the change depends on. Without that
	// token, somebody else changed the connection first.
	Used TokenHash
	// Platform has the credentials of the other platform. Its token is the one
	// that we send from now on.
	Platform ocpi230http.Credentials
	// Version is the OCPI version that both platforms use.
	Version ocpi230http.VersionNumber
	// Endpoints are those of the other platform, from [Endpoints].
	Endpoints []ocpi230http.Endpoint
	// Incoming is the hash of our token that the other platform sends from now
	// on.
	Incoming TokenHash
}

// Route is what a call to one interface of a party needs, next to the token of
// the connection.
type Route struct {
	ConnectionID string
	Version      ocpi230http.VersionNumber
	Endpoint     ocpi230http.Endpoint
}

// Best returns the connections to use for the party, the oldest one first. They
// are the direct ones, or those with a Hub when there is no direct one. The
// candidates must all have the party. A pending connection is never there.
func Best(
	candidates []Connection, party ocpi230http.Party,
) []Connection {
	var direct, behindHub []Connection

	for _, candidate := range candidates {
		switch {
		case candidate.Status != StatusRegistered:
		case candidate.Hub == nil || candidate.Hub.Equal(party):
			direct = append(direct, candidate)
		default:
			behindHub = append(behindHub, candidate)
		}
	}

	best := direct
	if len(best) == none {
		best = behindHub
	}

	slices.SortFunc(best, func(one, other Connection) int {
		return cmp.Or(
			one.CreatedAt.Compare(other.CreatedAt),
			cmp.Compare(one.ID, other.ID),
		)
	})

	return best
}

// The forms of ISO 3166 alpha-2 and ISO 15118, which the spec names (OCPI 2.3.0
// Edition 2, Credentials, CredentialsRole class).
var (
	countryPattern = regexp.MustCompile(`^[A-Za-z]{2}$`)
	partyPattern   = regexp.MustCompile(`^[A-Za-z0-9]{3}$`)
)

// CheckRoles returns an [ErrRole] for a party whose country code is not two
// letters, or whose party ID is not three letters or digits. It also returns
// one for a party that has the same role twice.
func CheckRoles(roles []ocpi230http.CredentialsRole) error {
	for index, role := range roles {
		fault := faultOf(role, roles[:index])
		if fault != "" {
			return fmt.Errorf("roles[%d]: %w: %s", index, ErrRole, fault)
		}
	}

	return nil
}

// faultOf returns what is wrong with the role, or an empty text.
func faultOf(
	role ocpi230http.CredentialsRole, before []ocpi230http.CredentialsRole,
) string {
	isSame := func(other ocpi230http.CredentialsRole) bool {
		return role.Role == other.Role && role.Party.Equal(other.Party)
	}

	switch {
	case !countryPattern.MatchString(role.Party.CountryCode().Value()):
		return "want a country code of two letters"
	case !partyPattern.MatchString(role.Party.PartyId().Value()):
		return "want a party ID of three letters or digits"
	case slices.ContainsFunc(before, isSame):
		return "the party has this role twice"
	default:
		return ""
	}
}

// Endpoints returns the endpoints to store from the list of a platform. The
// credentials endpoint gets the role SENDER, because its role "is not relevant"
// (OCPI 2.3.0 Edition 2, Versions module, Endpoint class). Of an interface that
// is there twice, only the first one stays.
func Endpoints(listed []ocpi230http.Endpoint) []ocpi230http.Endpoint {
	type key struct {
		identifier ocpi230http.ModuleID
		role       ocpi230http.InterfaceRole
	}

	var (
		kept []ocpi230http.Endpoint
		seen = map[key]bool{}
	)

	for _, endpoint := range listed {
		if endpoint.Identifier == ocpi230http.ModuleIDCredentials {
			endpoint.Role = ocpi230http.InterfaceRoleSender
		}

		found := key{endpoint.Identifier, endpoint.Role}
		if !seen[found] {
			seen[found] = true

			kept = append(kept, endpoint)
		}
	}

	return kept
}
