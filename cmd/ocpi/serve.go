package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/evcorehq/ocpi/internal/apiserver"
	"github.com/evcorehq/ocpi/internal/settings"
)

// The limits of a request. An answer can take as long as a registration with a
// slow platform.
const (
	headerTimeout = 10 * time.Second
	readTimeout   = 30 * time.Second
	writeTimeout  = 3 * time.Minute
	idleTimeout   = 2 * time.Minute
	// stopTimeout is how long the running requests get to end.
	stopTimeout = 30 * time.Second
)

const bothServers = 2

// serve opens both addresses, and serves until ctx is done or one of them
// fails.
func serve(
	ctx context.Context,
	config settings.Core,
	public, private http.Handler,
	log *slog.Logger,
) error {
	var network net.ListenConfig

	publicListener, err := network.Listen(ctx, "tcp", config.ListenAddress)
	if err != nil {
		return fmt.Errorf("listen for other platforms: %w", err)
	}

	privateListener, err := network.Listen(ctx, "tcp", config.APIListenAddress)
	if err != nil {
		return errors.Join(
			fmt.Errorf("listen for the APIs: %w", err), publicListener.Close(),
		)
	}

	forPlatforms, forAPIs := newServer(public, log), newServer(private, log)
	forAPIs.Protocols = apiserver.Protocols()

	ended := make(chan error, bothServers)

	go func() { ended <- forPlatforms.Serve(publicListener) }()
	go func() { ended <- forAPIs.Serve(privateListener) }()

	log.InfoContext(ctx, "core ready",
		"listen_address", publicListener.Addr().String(),
		"api_listen_address", privateListener.Addr().String(),
	)

	select {
	case <-ctx.Done():
	case err = <-ended:
		err = fmt.Errorf("serve: %w", err)
	}

	err = errors.Join(err, stop(
		context.WithoutCancel(ctx), forPlatforms, forAPIs,
	))

	log.InfoContext(ctx, "core stopped")

	return err
}

func newServer(handler http.Handler, log *slog.Logger) *http.Server {
	//nolint:exhaustruct_v5 // the other fields keep their defaults
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: headerTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}
}

// stop takes no new request, and waits for the running ones of both servers.
func stop(ctx context.Context, one, other *http.Server) error {
	ctx, cancel := context.WithTimeout(ctx, stopTimeout)
	defer cancel()

	stopped := make(chan error)

	go func() { stopped <- shutdown(ctx, other) }()

	err := shutdown(ctx, one)

	return errors.Join(err, <-stopped)
}

func shutdown(ctx context.Context, server *http.Server) error {
	err := server.Shutdown(ctx)
	if err != nil {
		return errors.Join(fmt.Errorf("stop: %w", err), server.Close())
	}

	return nil
}
