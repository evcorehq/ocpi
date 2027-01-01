//go:build e2e

// Package e2e has the end-to-end tests of the engine.
package e2e_test

import (
	"testing"

	"github.com/evcorehq/ocpi/internal/testutil"
	"github.com/evcorehq/ocpiapi/connections"
)

const registered = connections.ConnectionStatus_CONNECTION_STATUS_REGISTERED

// Scenario: M2 exit gate "two installs register with each other".
func TestHandshake_TwoInstalls(t *testing.T) {
	t.Parallel()

	sandbox := testutil.NewSandbox(t)
	one := sandbox.Start(t, testutil.HostOne, "ONE")
	other := sandbox.Start(t, testutil.HostOther, "OTH")

	invitation, err := other.CreateConnection(
		t.Context(), new(connections.CreateConnectionRequest),
	)
	if err != nil {
		t.Fatal(err)
	}

	joined, err := one.Register(t.Context(), &connections.RegisterRequest{
		VersionsUrl: invitation.GetVersionsUrl(),
		Token:       invitation.GetToken(),
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	// The other install got only CREDENTIALS_TOKEN_A until now.
	wantStatus(t, "register", one, other)
	wantAccepted(t, "register", one, 1)
	wantAccepted(t, "register", other, 0)

	renew(t, one)
	wantStatus(t, "renew", one, other)
	wantAccepted(t, "renew", one, 1)
	wantAccepted(t, "renew", other, 0)

	renew(t, other)
	wantStatus(t, "renew from the other side", one, other)
	wantAccepted(t, "renew from the other side", one, 0)
	wantAccepted(t, "renew from the other side", other, 1)

	deleted, err := one.DeleteConnection(
		t.Context(), &connections.DeleteConnectionRequest{
			ConnectionId: joined.GetConnection().GetConnectionId(),
		},
	)
	if err != nil || !deleted.GetPlatformUnregistered() {
		t.Errorf("unregister: %v, %v", deleted, err)
	}

	for _, install := range []*testutil.Install{one, other} {
		wantAccepted(t, "unregister", install, 0)

		if left := install.List(t); len(left) != 0 {
			t.Errorf("connections are left: %v", left)
		}
	}
}

// renew changes the tokens of the only connection of the install.
func renew(t *testing.T, install *testutil.Install) {
	t.Helper()

	_, err := install.UpdateCredentials(
		t.Context(), &connections.UpdateCredentialsRequest{
			ConnectionId: install.List(t)[0].GetConnectionId(),
		},
	)
	if err != nil {
		t.Fatalf("renew: %v", err)
	}
}

// wantStatus checks that both installs have one registered connection, with the
// party of the other one.
func wantStatus(t *testing.T, step string, one, other *testutil.Install) {
	t.Helper()

	for party, install := range map[string]*testutil.Install{
		"OTH": one, "ONE": other,
	} {
		list := install.List(t)
		if len(list) != 1 || list[0].GetStatus() != registered ||
			list[0].GetRoles()[0].GetPartyId() != party {
			t.Errorf("%s: want the party %s, got %v", step, party, list)
		}
	}
}

// wantAccepted checks how many of the tokens that the install ever got still
// work.
func wantAccepted(
	t *testing.T, step string, install *testutil.Install, want int,
) {
	t.Helper()

	if got := install.Accepted(t); got != want {
		t.Errorf("%s: %s accepts %d tokens of %d, want %d",
			step, install.URL, got, len(install.Tokens()), want)
	}
}
