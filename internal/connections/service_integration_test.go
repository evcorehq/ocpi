//go:build !unit && !functional

package connections_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi/internal/registry"
	api "github.com/evcorehq/ocpiapi/connections"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
)

const (
	unknownID = "00000000-0000-4000-8000-000000000000"
	aToken    = "a-token-of-another-platform"

	alicesParty = "ALI"
	bobsParty   = "BOB"

	pageSize = 2
	two      = 2
	three    = pageSize + 1
	tooLarge = 1001
)

// Our roles come back as the operator gave them.
func TestSetRoles_RoundTrip(t *testing.T) {
	t.Parallel()

	core := newCore(t)
	want := []*api.CredentialsRole{full(), short()}

	set := must[*api.SetRolesResponse](t)(core.SetRoles(
		t.Context(), &api.SetRolesRequest{Roles: want},
	))
	got := must[*api.GetRolesResponse](t)(core.GetRoles(
		t.Context(), new(api.GetRolesRequest),
	))

	if !proto.Equal(set, &api.SetRolesResponse{Roles: want}) {
		t.Errorf("SetRoles returns %v, want %v", set, want)
	}

	if !proto.Equal(got, &api.GetRolesResponse{Roles: want}) {
		t.Errorf("GetRoles returns %v, want %v", got, want)
	}
}

// Two cores register, renew and unregister. Each step shows in both of them.
func TestService_TwoCores(t *testing.T) {
	t.Parallel()

	alice, bob := twoCores(t)
	joined := alice.join(t, bob)

	if joined.GetStatus() !=
		api.ConnectionStatus_CONNECTION_STATUS_REGISTERED ||
		joined.GetOcpiVersion() != "2.3.0" ||
		joined.GetCreateTime().AsTime().IsZero() {
		t.Errorf("the connection is %v", joined)
	}

	if joined.GetRoles()[none].GetPartyId() != bobsParty ||
		joined.GetEndpoints()[none].GetIdentifier() != "credentials" {
		t.Errorf("the lists of the connection are wrong: %v", joined)
	}

	request := &api.UpdateCredentialsRequest{
		ConnectionId: joined.GetConnectionId(),
	}
	updated := must[*api.UpdateCredentialsResponse](t)(
		alice.UpdateCredentials(t.Context(), request),
	)
	read := must[*api.GetConnectionResponse](t)(alice.GetConnection(
		t.Context(), &api.GetConnectionRequest{
			ConnectionId: joined.GetConnectionId(),
		},
	))

	if !proto.Equal(updated.GetConnection(), read.GetConnection()) {
		t.Errorf("read %v, want %v", read, updated)
	}

	deleted := must[*api.DeleteConnectionResponse](t)(
		alice.DeleteConnection(t.Context(), &api.DeleteConnectionRequest{
			ConnectionId: joined.GetConnectionId(),
		}),
	)
	if !deleted.GetPlatformUnregistered() || deleted.GetFailure() != "" {
		t.Errorf("the other platform was not told: %v", deleted)
	}

	alice.wantNoConnection(t)
	bob.wantNoConnection(t)
}

// A platform that forgot us does not keep the connection alive.
func TestDeleteConnection_NoAnswer(t *testing.T) {
	t.Parallel()

	alice, bob := twoCores(t)
	joined := alice.join(t, bob)
	bob.forget(t)

	deleted := must[*api.DeleteConnectionResponse](t)(
		alice.DeleteConnection(t.Context(), &api.DeleteConnectionRequest{
			ConnectionId: joined.GetConnectionId(),
		}),
	)
	if deleted.GetPlatformUnregistered() || deleted.GetFailure() == "" {
		t.Errorf("the response says nothing of the failure: %v", deleted)
	}

	alice.wantNoConnection(t)
}

// Nobody was registered, so there is no failure to report.
func TestDeleteConnection_Pending(t *testing.T) {
	t.Parallel()

	core := withRole(t, alicesParty)

	deleted := must[*api.DeleteConnectionResponse](t)(
		core.DeleteConnection(t.Context(), &api.DeleteConnectionRequest{
			ConnectionId: core.invite(t).GetConnection().GetConnectionId(),
		}),
	)
	if deleted.GetPlatformUnregistered() || deleted.GetFailure() != "" {
		t.Errorf("the response is %v, want an empty one", deleted)
	}
}

// Only CreateConnection shows a token.
func TestListConnections_NoTokens(t *testing.T) {
	t.Parallel()

	alice, bob := twoCores(t)
	joined := alice.join(t, bob)
	pending := alice.invite(t)

	outgoing, err := alice.store.Token(t.Context(), joined.GetConnectionId())
	if err != nil {
		t.Fatal(err)
	}

	page := alice.page(t, none, "")
	if len(page.GetConnections()) != pageSize {
		t.Fatalf("want two connections, got %v", page)
	}

	for _, message := range []proto.Message{
		page, joined, pending.GetConnection(),
	} {
		text := prototext.Format(message)
		if strings.Contains(text, outgoing.Value()) ||
			strings.Contains(text, pending.GetToken()) {
			t.Errorf("the response has a token: %s", text)
		}
	}
}

func TestListConnections_Pages(t *testing.T) {
	t.Parallel()

	core := withRole(t, alicesParty)

	want := make([]string, none, three)
	for range three {
		want = append(want, core.invite(t).GetConnection().GetConnectionId())
	}

	first := core.page(t, pageSize, "")
	second := core.page(t, pageSize, first.GetNextPageToken())

	got := make([]string, none, three)
	for _, connection := range append(
		first.GetConnections(), second.GetConnections()...,
	) {
		got = append(got, connection.GetConnectionId())
	}

	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("the pages have %v, want %v", got, want)
	}

	if len(first.GetConnections()) != pageSize ||
		second.GetNextPageToken() != "" {
		t.Errorf("the pages are %v and %v", first, second)
	}

	// A full last page is the last one too.
	if full := core.page(t, three, ""); full.GetNextPageToken() != "" {
		t.Errorf("the last page has a token: %v", full)
	}
}

// statusTest is a call, and the status that it must give.
type statusTest struct {
	code codes.Code
	text string
	call func(ctx context.Context) error
}

func wantStatus(t *testing.T, tests map[string]statusTest) {
	t.Helper()

	for name, test := range tests {
		err := test.call(t.Context())
		if status.Code(err) != test.code ||
			!strings.Contains(err.Error(), test.text) {
			t.Errorf("%s: got %v, want %v with %q",
				name, err, test.code, test.text)
		}
	}
}

// The error names the field that is wrong.
func TestService_InvalidArgument(t *testing.T) {
	t.Parallel()

	const field = "connection_id"

	ready := withRole(t, alicesParty)

	wantStatus(t, map[string]statusTest{
		"no roles": {
			codes.InvalidArgument, "roles",
			call(ready.SetRoles, new(api.SetRolesRequest)),
		},
		"an http URL": {
			codes.InvalidArgument, "versions_url",
			register(ready, "http://platform.example", aToken),
		},
		"no URL": {
			codes.InvalidArgument, "versions_url",
			register(ready, "", aToken),
		},
		"no token": {
			codes.InvalidArgument, "token",
			register(ready, "https://platform.example", ""),
		},
		"a negative page size": {
			codes.InvalidArgument, "page_size", list(ready, -pageSize, ""),
		},
		"a large page size": {
			codes.InvalidArgument, "page_size", list(ready, tooLarge, ""),
		},
		"read no connection": {
			codes.InvalidArgument, field, call(
				ready.GetConnection, new(api.GetConnectionRequest),
			),
		},
		"update no connection": {
			codes.InvalidArgument, field, update(ready, ""),
		},
		"delete no connection": {
			codes.InvalidArgument, field, call(
				ready.DeleteConnection, new(api.DeleteConnectionRequest),
			),
		},
		"a wrong page token": {
			codes.InvalidArgument, "page_token", list(ready, none, "x"),
		},
	})
}

// Each other row of the status table, and the faults that are ours.
func TestService_Errors(t *testing.T) {
	t.Parallel()

	empty, ready := newCore(t), withRole(t, alicesParty)
	pending := ready.invite(t).GetConnection().GetConnectionId()
	wantStatus(t, map[string]statusTest{
		"read an unknown connection": {
			codes.NotFound, "", call(
				ready.GetConnection,
				&api.GetConnectionRequest{ConnectionId: unknownID},
			),
		},
		"update an unknown connection": {
			codes.NotFound, "", update(ready, unknownID),
		},
		"delete an unknown connection": {
			codes.NotFound, "", call(
				ready.DeleteConnection,
				&api.DeleteConnectionRequest{ConnectionId: "no UUID"},
			),
		},
		"invite without own roles": {
			codes.FailedPrecondition, "roles", call(
				empty.CreateConnection, new(api.CreateConnectionRequest),
			),
		},
		"update a pending connection": {
			codes.FailedPrecondition, "", update(ready, pending),
		},
		"no answer": {
			codes.Unavailable, "GET versions",
			register(ready, answering(t, http.StatusOK, "hello"), aToken),
		},
		"a refusal": {
			codes.Aborted, "HTTP status 401 and OCPI status 2001",
			register(ready, answering(t, http.StatusUnauthorized,
				`{"status_code":2001,"timestamp":"2027-01-01T00:00:00Z"}`,
			), aToken),
		},
		"credentials with a wrong party": {
			codes.Unavailable, "party ID",
			register(ready, platform(t, accept("T-M")), aToken),
		},
	})
}

// A fault of our own goes only to the log.
func TestService_Internal(t *testing.T) {
	t.Parallel()

	core := withRole(t, alicesParty)
	_ = core.database.Close()

	err := list(core, none, "")(t.Context())
	if status.Code(err) != codes.Internal ||
		status.Convert(err).Message() != "internal error" {
		t.Errorf("got %v, want an internal error without a cause", err)
	}

	core.wantCause(t)
}

// The platform answers, and then our database fails. The operator learns what
// the platform did, and which connection is left.
func TestRegister_DatabaseFails(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		code   codes.Code
		text   string
		faults int
		answer http.HandlerFunc
	}{
		"refused": {
			codes.Aborted, "OCPI status 3001", one,
			send(`{"status_code":3001,`),
		},
		"accepted": {
			codes.Unavailable, "give a new token", two, accept("TNM"),
		},
	} {
		core := withRole(t, alicesParty)
		versionsURL := platform(t, func(
			writer http.ResponseWriter, request *http.Request,
		) {
			_ = core.database.Close()

			test.answer(writer, request)
		})

		err := register(core, versionsURL, aToken)(t.Context())
		if status.Code(err) != test.code ||
			!strings.Contains(err.Error(), test.text) ||
			!strings.Contains(err.Error(), "remove the connection ") ||
			strings.Contains(err.Error(), cause) {
			t.Errorf("%s: got %v", name, err)
		}

		if got := strings.Count(core.log.String(), cause); got != test.faults {
			t.Errorf("%s: the log has %d causes: %s", name, got, core.log)
		}
	}
}

// A token that we can't read stays a fault of our own.
func TestDeleteConnection_NoToken(t *testing.T) {
	t.Parallel()

	alice, bob := twoCores(t)
	joined := alice.join(t, bob)
	alice.spoilTokens(t)

	deleted := must[*api.DeleteConnectionResponse](t)(
		alice.DeleteConnection(t.Context(), &api.DeleteConnectionRequest{
			ConnectionId: joined.GetConnectionId(),
		}),
	)

	const want = "the token of the platform: a fault of our own, see the log"
	if deleted.GetFailure() != want {
		t.Errorf("the failure is %q, want %q", deleted.GetFailure(), want)
	}

	if alice.log.String() == "" {
		t.Error("the log has no cause")
	}
}

// A second renewal waits for the end of the first one.
func TestUpdateCredentials_Renewing(t *testing.T) {
	t.Parallel()

	alice, bob := twoCores(t)
	joined := alice.join(t, bob).GetConnectionId()

	var hash registry.TokenHash

	err := alice.store.Renew(t.Context(), joined, hash)
	if err != nil {
		t.Fatal(err)
	}

	err = update(alice, joined)(t.Context())
	if status.Code(err) != codes.FailedPrecondition {
		t.Errorf("got %v, want %v", err, codes.FailedPrecondition)
	}
}

// A caller that leaves is no fault of ours.
func TestService_CallerLeaves(t *testing.T) {
	t.Parallel()

	core := withRole(t, alicesParty)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := list(core, none, "")(ctx)
	if status.Code(err) != codes.Canceled || core.log.String() != "" {
		t.Errorf("got %v and the log %q", err, core.log)
	}
}

// answering starts a platform with one answer, and returns its URL.
func answering(t *testing.T, code int, body string) string {
	t.Helper()

	server := httptest.NewTLSServer(http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			for _, name := range []string{"X-Request-ID", "X-Correlation-ID"} {
				writer.Header().Set(name, request.Header.Get(name))
			}

			writer.Header().Set("Content-Type", "application/json")
			writer.WriteHeader(code)
			_, _ = writer.Write([]byte(body))
		},
	))
	t.Cleanup(server.Close)

	return server.URL
}

func (c core) wantNoConnection(t *testing.T) {
	t.Helper()

	for _, left := range c.page(t, none, "").GetConnections() {
		t.Errorf("the connection %v is left", left)
	}
}

func (c core) page(
	t *testing.T, size int32, token string,
) *api.ListConnectionsResponse {
	t.Helper()

	return must[*api.ListConnectionsResponse](t)(c.ListConnections(
		t.Context(),
		&api.ListConnectionsRequest{PageSize: size, PageToken: token},
	))
}

// call returns a call of the method that gives only its error.
func call[Request, Response any](
	method func(ctx context.Context, request *Request) (Response, error),
	request *Request,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		_, err := method(ctx, request)

		return err
	}
}

func register(
	core core, versionsURL, token string,
) func(ctx context.Context) error {
	return call(core.Register, &api.RegisterRequest{
		VersionsUrl: versionsURL, Token: token,
	})
}

func list(
	core core, size int32, token string,
) func(ctx context.Context) error {
	return call(core.ListConnections, &api.ListConnectionsRequest{
		PageSize: size, PageToken: token,
	})
}

func update(core core, id string) func(ctx context.Context) error {
	return call(
		core.UpdateCredentials, &api.UpdateCredentialsRequest{ConnectionId: id},
	)
}

// twoCores starts two platforms, each with one role.
//
//nolint:revive // the two results have no order
func twoCores(t *testing.T) (core, core) {
	t.Helper()

	return withRole(t, alicesParty), withRole(t, bobsParty)
}
