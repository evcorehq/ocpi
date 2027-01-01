// Package settings reads the settings of the core program from environment
// variables.
//
// The list is closed (docs/adr/0021). No setting changes the behaviour of the
// protocol.
package settings

import (
	"cmp"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
)

// The environment variables of the core program.
//
//nolint:gosec // these are only the names
const (
	envDatabaseURL           = "OCPI_DATABASE_URL"
	envPublicURL             = "OCPI_PUBLIC_URL"
	envTokenKey              = "OCPI_TOKEN_KEY"
	envGatewayToken          = "OCPI_GATEWAY_TOKEN"
	envModulesToken          = "OCPI_MODULES_TOKEN"
	envAPIToken              = "OCPI_API_TOKEN"
	envModulesFile           = "OCPI_MODULES_FILE"
	envAllowPrivateAddresses = "OCPI_ALLOW_PRIVATE_ADDRESSES"
	envListenAddress         = "OCPI_LISTEN_ADDRESS"
	envAPIListenAddress      = "OCPI_API_LISTEN_ADDRESS"
	envLogLevel              = "OCPI_LOG_LEVEL"
)

// The addresses of the two listeners when their settings are empty.
const (
	DefaultListenAddress    = ":8180"
	DefaultAPIListenAddress = ":8181"
)

const (
	// keySize is the size of the key for AES-256, in bytes.
	keySize = 32
	// minTokenLength is the shortest API token: 128 random bits in
	// hexadecimal.
	minTokenLength = 32
	// maxPublicURL leaves room for the path of a module: an OCPI URL has at
	// most 255 characters (OCPI 2.3.0 Edition 2, Types, URL).
	maxPublicURL = 200
)

var (
	// ErrMissing means that a required setting is empty.
	ErrMissing = errors.New("the setting is required")
	// ErrInvalid means that the core does not accept the value of a setting.
	ErrInvalid = errors.New("the setting is not valid")
)

// Core has the settings of the core program.
type Core struct {
	// DatabaseURL is the connection URL of PostgreSQL. It can hold a
	// password.
	DatabaseURL Secret[string]
	// PublicURL is the https URL that other platforms use, without a slash at
	// the end.
	PublicURL string
	// TokenKey encrypts the tokens of other platforms.
	TokenKey Secret[[keySize]byte]
	// GatewayToken and ModulesToken name the callers of the Core API.
	GatewayToken Secret[string]
	ModulesToken Secret[string]
	// APIToken names the CSMS, which calls the connections service.
	APIToken Secret[string]
	// ModulesFile is the path of the module configuration. Empty: no module.
	ModulesFile string
	// AllowPrivateAddresses lets the core call a platform at a loopback or
	// private address.
	AllowPrivateAddresses bool
	// ListenAddress serves Versions and Credentials.
	ListenAddress string
	// APIListenAddress serves the Core API and the connections service.
	APIListenAddress string
	// LogLevel is the lowest level that the core logs.
	LogLevel slog.Level
}

// Load reads the settings through lookup, which is os.LookupEnv in the program.
//
// The error names every wrong setting, and never a value. Each one is an
// [ErrMissing] or an [ErrInvalid].
func Load(lookup func(name string) (string, bool)) (Core, error) {
	from := reader{lookup: lookup, problems: nil}

	core := Core{
		DatabaseURL:           NewSecret(from.required(envDatabaseURL)),
		PublicURL:             from.publicURL(),
		TokenKey:              from.tokenKey(),
		GatewayToken:          from.token(envGatewayToken),
		ModulesToken:          from.token(envModulesToken),
		APIToken:              from.token(envAPIToken),
		ModulesFile:           from.optional(envModulesFile),
		AllowPrivateAddresses: from.allowPrivateAddresses(),
		ListenAddress: cmp.Or(
			from.optional(envListenAddress), DefaultListenAddress,
		),
		APIListenAddress: cmp.Or(
			from.optional(envAPIListenAddress), DefaultAPIListenAddress,
		),
		LogLevel: from.logLevel(),
	}
	from.different(core)

	err := errors.Join(from.problems...)
	if err != nil {
		return Core{}, err
	}

	return core, nil
}

// reader reads settings and keeps what is wrong with them.
type reader struct {
	lookup   func(string) (string, bool)
	problems []error
}

func (r *reader) optional(name string) string {
	value, _ := r.lookup(name)

	return strings.TrimSpace(value)
}

// required returns a setting, and keeps an error when it is empty.
func (r *reader) required(name string) string {
	value := r.optional(name)
	if value == "" {
		r.problems = append(r.problems, fmt.Errorf("%s: %w", name, ErrMissing))
	}

	return value
}

// refuse keeps an error that says what the setting must be.
func (r *reader) refuse(name, want string) {
	r.problems = append(
		r.problems, fmt.Errorf("%s: %w: want %s", name, ErrInvalid, want),
	)
}

// publicURL reads the public URL. The errors of the package url hold the URL,
// so they are left out.
func (r *reader) publicURL() string {
	given := r.required(envPublicURL)
	if given == "" {
		return ""
	}

	value := strings.TrimRight(given, "/")

	public, err := url.Parse(value)
	if err != nil || public.Scheme != "https" || public.Hostname() == "" ||
		public.User != nil || strings.ContainsAny(value, "?#") ||
		len(value) > maxPublicURL {
		r.refuse(envPublicURL, fmt.Sprintf(
			"an https URL of at most %d characters, without user, query "+
				"and fragment", maxPublicURL,
		))
	}

	return value
}

func (r *reader) tokenKey() Secret[[keySize]byte] {
	var key [keySize]byte

	value := r.required(envTokenKey)
	if value == "" {
		return NewSecret(key)
	}

	content, err := hex.DecodeString(value)
	if err != nil || len(content) != keySize {
		r.refuse(envTokenKey, fmt.Sprintf("%d bytes in hexadecimal", keySize))
	}

	copy(key[:], content)

	return NewSecret(key)
}

// token reads the secret of a caller of the private address.
func (r *reader) token(name string) Secret[string] {
	value := r.required(name)
	if value == "" {
		return NewSecret(value)
	}

	invisible := func(char rune) bool { return char <= ' ' || char > '~' }
	if len(value) < minTokenLength || strings.ContainsFunc(value, invisible) {
		r.refuse(name, fmt.Sprintf(
			"at least %d visible ASCII characters", minTokenLength,
		))
	}

	return NewSecret(value)
}

// different checks that the tokens differ: the core knows its caller by the
// token.
func (r *reader) different(core Core) {
	names := map[string]string{}

	for _, token := range []struct{ name, value string }{
		{envGatewayToken, core.GatewayToken.Value()},
		{envModulesToken, core.ModulesToken.Value()},
		{envAPIToken, core.APIToken.Value()},
	} {
		other, isUsed := names[token.value]
		if isUsed && token.value != "" {
			r.refuse(token.name, "another value than "+other)
		}

		names[token.value] = token.name
	}
}

func (r *reader) allowPrivateAddresses() bool {
	switch r.optional(envAllowPrivateAddresses) {
	case "", "false":
		return false
	case "true":
		return true
	default:
		r.refuse(envAllowPrivateAddresses, "true or false")

		return false
	}
}

func (r *reader) logLevel() slog.Level {
	switch r.optional(envLogLevel) {
	case "", "info":
		return slog.LevelInfo
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		r.refuse(envLogLevel, "debug, info, warn or error")

		return slog.LevelInfo
	}
}
