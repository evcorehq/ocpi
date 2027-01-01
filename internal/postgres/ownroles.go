package postgres

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpi/internal/postgres/gen"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
)

// SetOwnRoles replaces the roles of this platform.
func (s *Store) SetOwnRoles(
	ctx context.Context, roles []ocpi230http.CredentialsRole,
) error {
	err := registry.CheckRoles(roles)
	if err != nil {
		return fmt.Errorf("set our roles: %w", err)
	}

	return s.write(ctx, func(queries *gen.Queries) error {
		err := queries.LockOwnRoles(ctx)
		if err != nil {
			return fmt.Errorf("lock our roles: %w", err)
		}

		err = queries.DeleteOwnRoles(ctx)
		if err != nil {
			return fmt.Errorf("delete our roles: %w", err)
		}

		return failed(
			"add our roles", queries.AddOwnRoles(ctx, rolesJSON(roles)),
		)
	})
}

// OwnRoles returns the roles of this platform, in the order of [SetOwnRoles].
func (s *Store) OwnRoles(
	ctx context.Context,
) ([]ocpi230http.CredentialsRole, error) {
	rows, err := gen.New(s.database).ListOwnRoles(ctx)
	if err != nil {
		return nil, fmt.Errorf("list our roles: %w", err)
	}

	return each(rows, ownRoleOf)
}

// ownRoleOf reads a role of this platform.
func ownRoleOf(row gen.OwnRole) (ocpi230http.CredentialsRole, error) {
	return roleOf(gen.ConnectionRole{
		ConnectionID:  "",
		CountryCode:   row.CountryCode,
		PartyID:       row.PartyID,
		Role:          row.Role,
		Position:      row.Position,
		Name:          row.Name,
		Website:       row.Website,
		LogoUrl:       row.LogoUrl,
		LogoThumbnail: row.LogoThumbnail,
		LogoCategory:  row.LogoCategory,
		LogoType:      row.LogoType,
		LogoWidth:     row.LogoWidth,
		LogoHeight:    row.LogoHeight,
	})
}
