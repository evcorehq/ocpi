// Command ocpi is the core program of the evcorehq OCPI engine.
//
// It reads its settings from environment variables (docs/adr/0021 lists them
// all), runs the database migrations and opens two addresses:
//
//   - OCPI_LISTEN_ADDRESS serves Versions and Credentials to other platforms.
//     A proxy with TLS must be in front of it.
//   - OCPI_API_LISTEN_ADDRESS serves the connections service and the Core API
//     (package apiserver). It is private.
//
// It stops on SIGINT or SIGTERM, after the end of the running requests.
//
// "ocpi healthcheck" asks a running core whether it can work, and exits 0 when
// it can. A container image without a shell uses it as its health check.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	const (
		exitFailure = 1
		commandArg  = 1
	)

	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)

	var err error
	if len(os.Args) > commandArg && os.Args[commandArg] == "healthcheck" {
		err = healthcheck(ctx, os.LookupEnv)
	} else {
		err = run(ctx, os.LookupEnv, os.Stderr)
	}

	stop()

	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "ocpi:", err)

		os.Exit(exitFailure)
	}
}
