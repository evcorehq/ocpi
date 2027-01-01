package coreapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi/internal/tokens"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
)

// maxBody is enough for a token of 64 characters, also when JSON escapes each
// one.
const maxBody = 4096

// pathPattern has the forms of the contract. Country codes and party IDs are in
// upper case there.
var (
	partyPath = regexp.MustCompile(
		`^/v0/parties/([A-Z]{2})/([A-Z0-9]{3})$`,
	)
	endpointPath = regexp.MustCompile(
		`^/v0/parties/([A-Z]{2})/([A-Z0-9]{3})` +
			`/endpoints/([a-z0-9-]+)/(SENDER|RECEIVER)$`,
	)
)

// operation is one operation of the contract.
type operation struct {
	method string
	// least is the caller with the fewest rights that may use it.
	least caller
	run   func(server *Server, request *http.Request) (answer, error)
}

// operationOf returns the operation of a path.
func operationOf(path string) (operation, bool) {
	switch {
	case path == "/v0/token-checks":
		return operation{http.MethodPost, gateway, (*Server).checkToken}, true
	case partyPath.MatchString(path):
		return operation{http.MethodGet, modules, (*Server).getParty}, true
	case endpointPath.MatchString(path):
		return operation{http.MethodGet, gateway, (*Server).getEndpoint}, true
	default:
		var none operation

		return none, false
	}
}

// The bodies of the contract.
//
//nolint:tagliatelle // the names of the contract
type (
	partyBody struct {
		CountryCode string   `json:"country_code"`
		PartyID     string   `json:"party_id"`
		Roles       []string `json:"roles"`
		OcpiVersion string   `json:"ocpi_version"`
	}

	tokenCheckBody struct {
		IsRegistered bool        `json:"registered"`
		OcpiVersion  string      `json:"ocpi_version"`
		Parties      []partyBody `json:"parties"`
	}

	endpointBody struct {
		URL         string `json:"url"`
		Token       string `json:"token"`
		OcpiVersion string `json:"ocpi_version"`
	}
)

// checkToken finds the platform of a credentials token.
func (s *Server) checkToken(request *http.Request) (answer, error) {
	token, err := readToken(request)
	if err != nil {
		return nothing, err
	}

	connection, err := s.store.ByToken(request.Context(), tokens.Hash(token))
	if err != nil {
		return nothing, fmt.Errorf("check a token: %w", err)
	}

	result := tokenCheckBody{
		IsRegistered: connection.Status == registry.StatusRegistered,
		// A pending connection has no version yet, and this is the only one.
		OcpiVersion: string(ocpi230http.VersionNumber230),
		Parties:     []partyBody{},
	}

	if result.IsRegistered {
		result.OcpiVersion = string(connection.OcpiVersion)
		result.Parties = partiesOf(connection)
	}

	return success(result), nil
}

// getParty finds a party of another platform.
func (s *Server) getParty(request *http.Request) (answer, error) {
	const first = 0

	party, err := partyOf(partyPath.FindStringSubmatch(request.URL.Path))
	if err != nil {
		return nothing, err
	}

	connection, err := s.store.FindParty(request.Context(), party)
	if err != nil {
		return nothing, fmt.Errorf("find a party: %w", err)
	}

	return success(partiesOf(connection)[first]), nil
}

// getEndpoint finds an endpoint of a party, with the token for it.
func (s *Server) getEndpoint(request *http.Request) (answer, error) {
	const (
		identifierGroup = 3
		roleGroup       = 4
	)

	match := endpointPath.FindStringSubmatch(request.URL.Path)

	party, err := partyOf(match)
	if err != nil {
		return nothing, err
	}

	route, err := s.store.FindEndpoint(
		request.Context(), party,
		ocpi230http.ModuleID(match[identifierGroup]),
		ocpi230http.InterfaceRole(match[roleGroup]),
	)
	if err != nil {
		return nothing, fmt.Errorf("find an endpoint: %w", err)
	}

	token, err := s.store.Token(request.Context(), route.ConnectionID)
	if err != nil {
		return nothing, fmt.Errorf("read the token of an endpoint: %w", err)
	}

	return success(endpointBody{
		URL:         route.Endpoint.Url.Value(),
		Token:       token.Value(),
		OcpiVersion: string(route.Version),
	}), nil
}

// readToken reads the body of a token check. A text that can't be a credentials
// token belongs to nobody.
func readToken(
	request *http.Request,
) (ocpi230http.CredentialsToken, error) {
	var (
		none ocpi230http.CredentialsToken
		body struct {
			Token string `json:"token"`
		}
	)

	text, err := io.ReadAll(http.MaxBytesReader(nil, request.Body, maxBody))
	if err == nil {
		err = json.Unmarshal(text, &body)
	}

	if err != nil || body.Token == "" {
		// The cause can repeat the body, and so the token.
		return none, errBody
	}

	token, err := ocpi230http.NewCredentialsToken(body.Token)
	if err != nil {
		return none, registry.ErrUnknown
	}

	return token, nil
}

// partyOf reads the party of a path that matches one of the patterns.
func partyOf(match []string) (ocpi230http.Party, error) {
	const (
		countryGroup = 1
		partyGroup   = 2
	)

	country, countryErr := ocpi230types.NewCiString2(match[countryGroup])
	partyID, partyErr := ocpi230types.NewCiString3(match[partyGroup])
	party, err := ocpi230http.NewParty(
		ocpi230http.PartyFields{CountryCode: country, PartyId: partyID},
	)

	return party, errors.Join(countryErr, partyErr, err)
}

// partiesOf returns each party of the platform once, with all its roles. The
// contract wants upper case and sorted roles.
func partiesOf(connection registry.Connection) []partyBody {
	type key struct{ country, party string }

	var (
		parties = []partyBody{}
		places  = map[key]int{}
	)

	for _, role := range connection.Roles {
		party := key{
			country: strings.ToUpper(role.Party.CountryCode().Value()),
			party:   strings.ToUpper(role.Party.PartyId().Value()),
		}

		place, isKnown := places[party]
		if !isKnown {
			place = len(parties)
			places[party] = place
			parties = append(parties, partyBody{
				CountryCode: party.country, PartyID: party.party, Roles: nil,
				OcpiVersion: string(connection.OcpiVersion),
			})
		}

		parties[place].Roles = append(parties[place].Roles, string(role.Role))
	}

	for _, party := range parties {
		slices.Sort(party.Roles)
	}

	return parties
}
