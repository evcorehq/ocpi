package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/evcorehq/ocpi/internal/apiserver"
	"github.com/evcorehq/ocpi/internal/connections"
	"github.com/evcorehq/ocpi/internal/coreapi"
	"github.com/evcorehq/ocpi/internal/handshake"
	"github.com/evcorehq/ocpi/internal/migrations"
	"github.com/evcorehq/ocpi/internal/ocpiserver"
	"github.com/evcorehq/ocpi/internal/peer"
	"github.com/evcorehq/ocpi/internal/postgres"
	"github.com/evcorehq/ocpi/internal/settings"
	"github.com/evcorehq/ocpi/internal/tokens"
	"github.com/evcorehq/ocpicontract"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

const (
	// maxConnections is the most connections to the database. PostgreSQL allows
	// 100 by default, for all its clients.
	maxConnections = 40
	// maxIdleTime is how long a connection stays open without a query.
	maxIdleTime = time.Minute
)

var errDatabaseURL = errors.New(
	"OCPI_DATABASE_URL: want the connection URL of a PostgreSQL database",
)

// run starts the core, and returns when ctx is done or when it fails.
func run(
	ctx context.Context,
	lookup func(name string) (string, bool),
	logOutput io.Writer,
) error {
	config, err := settings.Load(lookup)
	if err != nil {
		return fmt.Errorf("settings: %w", err)
	}

	log := slog.New(slog.NewJSONHandler(logOutput, &slog.HandlerOptions{
		AddSource: false, Level: config.LogLevel, ReplaceAttr: nil,
	}))

	modules, err := readModules(config.ModulesFile)
	if err != nil {
		return err
	}

	database, err := openDatabase(config.DatabaseURL.Value())
	if err != nil {
		return err
	}
	defer database.Close() //nolint:errcheck // the process ends after this

	public, private, err := compose(ctx, config, modules, database, log)
	if err != nil {
		return err
	}

	err = migrations.Up(ctx, database)
	if err != nil {
		return fmt.Errorf("migrate the database: %w", err)
	}

	return serve(ctx, config, public, private, log)
}

// compose returns the handler for other platforms and the one of the APIs.
//
//nolint:nonamedreturns // two handlers need names
func compose(
	ctx context.Context,
	config settings.Core,
	modules []ocpicontract.ModuleInterface,
	database *sql.DB,
	log *slog.Logger,
) (public, private http.Handler, err error) {
	versionsURL, err := ocpiserver.VersionsURL(config.PublicURL)
	if err != nil {
		return nil, nil, fmt.Errorf("the versions URL: %w", err)
	}

	sealer, err := tokens.NewSealer(config.TokenKey.Value())
	if err != nil {
		return nil, nil, fmt.Errorf("the token key: %w", err)
	}

	store := postgres.New(database, sealer)
	client := peer.New(peer.Config{
		RootCAs:               nil,
		AllowPrivateAddresses: config.AllowPrivateAddresses,
	})

	public, err = ocpiserver.New(ocpiserver.Config{
		Credentials: handshake.NewReceiver(
			store, client, versionsURL, rand.Reader,
		),
		PublicURL: config.PublicURL, Modules: modules, Log: log, Now: time.Now,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("serve other platforms: %w", err)
	}

	private, err = apiserver.New(ctx, apiserver.Config{
		Connections: connections.New(
			store,
			handshake.NewSender(store, client, versionsURL, rand.Reader),
			log,
		),
		Token: config.APIToken.Value(),
		Core: coreapi.New(coreapi.Config{
			Store:        store,
			GatewayToken: config.GatewayToken.Value(),
			ModulesToken: config.ModulesToken.Value(),
			APIToken:     config.APIToken.Value(),
			Log:          log,
		}),
		Health: database.PingContext,
		Log:    log,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("serve the APIs: %w", err)
	}

	return public, private, nil
}

// readModules reads the module configuration. No path means no module.
func readModules(path string) ([]ocpicontract.ModuleInterface, error) {
	if path == "" {
		return nil, nil
	}

	file, err := os.Open(path) //nolint:gosec // the operator gives the path
	if err != nil {
		return nil, fmt.Errorf("the module configuration: %w", err)
	}
	defer file.Close() //nolint:errcheck // it was only read

	modules, err := ocpicontract.ParseConfig(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return modules, nil
}

// openDatabase opens the database with the pgx driver.
func openDatabase(address string) (*sql.DB, error) {
	config, err := pgx.ParseConfig(address)
	if err != nil {
		// Without the error of pgx, because its text can have the password.
		return nil, errDatabaseURL
	}

	database := stdlib.OpenDB(*config)
	database.SetMaxOpenConns(maxConnections)
	database.SetMaxIdleConns(maxConnections)
	database.SetConnMaxIdleTime(maxIdleTime)

	return database, nil
}
