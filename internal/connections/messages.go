package connections

import (
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
	api "github.com/evcorehq/ocpiapi/connections"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// each converts every value.
func each[From, To any](values []From, convert func(From) To) []To {
	converted := make([]To, none, len(values))

	for _, value := range values {
		converted = append(converted, convert(value))
	}

	return converted
}

func connectionOf(connection registry.Connection) *api.Connection {
	state := api.ConnectionStatus_CONNECTION_STATUS_PENDING
	if connection.Status == registry.StatusRegistered {
		state = api.ConnectionStatus_CONNECTION_STATUS_REGISTERED
	}

	hub := ""
	if connection.Hub != nil {
		hub = connection.Hub.CountryCode().Value() +
			connection.Hub.PartyId().Value()
	}

	return &api.Connection{
		ConnectionId: connection.ID,
		Status:       state,
		VersionsUrl:  connection.VersionsURL,
		OcpiVersion:  string(connection.OcpiVersion),
		HubPartyId:   hub,
		Roles:        rolesOf(connection.Roles),
		Endpoints:    each(connection.Endpoints, endpointOf),
		CreateTime:   timestamppb.New(connection.CreatedAt),
	}
}

func endpointOf(endpoint ocpi230http.Endpoint) *api.Endpoint {
	return &api.Endpoint{
		Identifier: string(endpoint.Identifier),
		Role:       string(endpoint.Role),
		Url:        endpoint.Url.Value(),
	}
}

func rolesOf(roles []ocpi230http.CredentialsRole) []*api.CredentialsRole {
	return each(roles, func(
		role ocpi230http.CredentialsRole,
	) *api.CredentialsRole {
		return &api.CredentialsRole{
			Role:        string(role.Role),
			PartyId:     role.Party.PartyId().Value(),
			CountryCode: role.Party.CountryCode().Value(),
			BusinessDetails: &api.BusinessDetails{
				Name:    role.BusinessDetails.Name().Value(),
				Website: textOf(role.BusinessDetails.Website()),
				Logo:    imageOf(role.BusinessDetails.Logo()),
			},
		}
	})
}

func imageOf(image *ocpi230types.Image) *api.Image {
	if image == nil {
		return nil
	}

	return &api.Image{
		Url:       image.Url().Value(),
		Thumbnail: textOf(image.Thumbnail()),
		Category:  string(image.Category()),
		Type:      image.Type().Value(),
		Width:     pixelsOf(image.Width()),
		Height:    pixelsOf(image.Height()),
	}
}

// pixelsOf leaves out a number that the spec does not allow, int(5). Another
// platform can send one.
func pixelsOf(size *int) *int32 {
	if size == nil || *size < none || *size > maxPixels {
		return nil
	}

	return new(int32(*size))
}

func textOf(url *ocpi230types.URL) string {
	if url == nil {
		return ""
	}

	return url.Value()
}
