package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/evcorehq/ocpi/internal/settings"
)

var errNotHealthy = errors.New("the core is not healthy")

// healthcheck asks the core on this host, which has the same settings.
func healthcheck(
	ctx context.Context, lookup func(name string) (string, bool),
) error {
	const timeout = 3 * time.Second

	config, err := settings.Load(lookup)
	if err != nil {
		return fmt.Errorf("settings: %w", err)
	}

	host, port, err := net.SplitHostPort(config.APIListenAddress)
	if err != nil {
		return fmt.Errorf("the API address: %w", err)
	}

	address := net.ParseIP(host)
	if host == "" || address.IsUnspecified() {
		host = "localhost"
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet,
		"http://"+net.JoinHostPort(host, port)+"/healthz", http.NoBody,
	)
	if err != nil {
		return fmt.Errorf("the health check: %w", err)
	}

	// No proxy: the core is on this host.
	//nolint:exhaustruct_v5 // the other fields keep their defaults
	response, err := (&http.Transport{}).RoundTrip(request)
	if err != nil {
		return fmt.Errorf("the health check: %w", err)
	}

	_ = response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return errNotHealthy
	}

	return nil
}
