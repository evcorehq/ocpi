//go:build !unit && !functional

package postgres_test

import (
	"testing"

	"github.com/evcorehq/ocpi/internal/postgres"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi/internal/tokens"
	"github.com/evcorehq/ocpi230http"
)

// wantTokens checks that each token belongs to a connection.
func wantTokens(t *testing.T, store *postgres.Store, sent ...string) {
	t.Helper()

	for _, token := range sent {
		_, err := store.ByToken(t.Context(), hashOf(t, token))
		if err != nil {
			t.Errorf("ByToken(%s): %v", token, err)
		}
	}
}

func tokenOf(t *testing.T, text string) ocpi230http.CredentialsToken {
	t.Helper()

	return must[ocpi230http.CredentialsToken](t)(
		ocpi230http.NewCredentialsToken(text),
	)
}

func hashOf(t *testing.T, text string) registry.TokenHash {
	t.Helper()

	return tokens.Hash(tokenOf(t, text))
}

// registrationOf returns the registration of a platform with the roles. The
// platform used the token "used", and gets the token "incoming".
func registrationOf(
	t *testing.T,
	connectionID, used, incoming string,
	roles ...ocpi230http.CredentialsRole,
) registry.Registration {
	t.Helper()

	return registry.Registration{
		ConnectionID: connectionID,
		Used:         hashOf(t, used),
		Platform: ocpi230http.Credentials{
			Token:    tokenOf(t, theirToken),
			Url:      urlOf(t, versionsURL),
			HubParty: nil,
			Roles:    roles,
		},
		Version: ocpi230http.VersionNumber230,
		Endpoints: []ocpi230http.Endpoint{{
			Identifier: ocpi230http.ModuleIDCredentials,
			Role:       ocpi230http.InterfaceRoleSender,
			Url:        urlOf(t, "https://platform.example/credentials"),
		}, {
			Identifier: ocpi230http.ModuleIDLocations,
			Role:       ocpi230http.InterfaceRoleReceiver,
			Url:        urlOf(t, "https://platform.example/locations"),
		}},
		Incoming: hashOf(t, incoming),
	}
}

// pending adds a connection with the token as CREDENTIALS_TOKEN_A.
func pending(t *testing.T, store *postgres.Store, token string) string {
	t.Helper()

	return must[registry.Connection](t)(
		store.AddReceiver(t.Context(), hashOf(t, token)),
	).ID
}

// registered adds a connection with the roles. The platform sends the token.
func registered(
	t *testing.T,
	store *postgres.Store,
	token string,
	roles ...ocpi230http.CredentialsRole,
) string {
	t.Helper()

	first := "A-" + token
	connectionID := pending(t, store, first)

	err := store.Register(
		t.Context(), registrationOf(t, connectionID, first, token, roles...),
	)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	return connectionID
}
