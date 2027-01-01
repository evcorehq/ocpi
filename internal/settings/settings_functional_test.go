//go:build !unit && !integration

package settings_test

import (
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi/internal/settings"
)

// The required settings.
//
//nolint:gosec // these are only the names
const (
	envDatabaseURL  = "OCPI_DATABASE_URL"
	envPublicURL    = "OCPI_PUBLIC_URL"
	envTokenKey     = "OCPI_TOKEN_KEY"
	envGatewayToken = "OCPI_GATEWAY_TOKEN"
	envModulesToken = "OCPI_MODULES_TOKEN"
	envAPIToken     = "OCPI_API_TOKEN"
)

//nolint:gosec // these secrets are only for the tests
const (
	databaseURL = "postgres://user:hidden-password@db/ocpi"
	publicURL   = "https://ocpi.example.com"
	tokenKey    = "000102030405060708090a0b0c0d0e0f" +
		"101112131415161718191a1b1c1d1e1f"
	gatewayToken = "gateway-0123456789-0123456789-01"
	modulesToken = "modules-0123456789-0123456789-01"
	apiToken     = "api-token-0123456789-0123456789-"
	// oneByte is the length of a byte in hexadecimal.
	oneByte = 2
	// tooLong leaves no room for the path of a module.
	tooLong = 200

	loadFailed = "Load: %v"
)

// required returns the settings that have no default.
func required() map[string]string {
	return map[string]string{
		envDatabaseURL:  databaseURL,
		envPublicURL:    publicURL,
		envTokenKey:     tokenKey,
		envGatewayToken: gatewayToken,
		envModulesToken: modulesToken,
		envAPIToken:     apiToken,
	}
}

// with returns the required settings with one more, or with one changed.
func with(name, value string) map[string]string {
	values := required()
	values[name] = value

	return values
}

func load(values map[string]string) (settings.Core, error) {
	//nolint:wrapcheck // the tests check this error
	return settings.Load(func(name string) (string, bool) {
		value, isSet := values[name]

		return value, isSet
	})
}

func TestLoad_Defaults(t *testing.T) {
	t.Parallel()

	got, err := load(with(envPublicURL, " "+publicURL+"/ "))
	if err != nil {
		t.Fatalf(loadFailed, err)
	}

	key := got.TokenKey.Value()

	want := settings.Core{
		DatabaseURL:           settings.NewSecret(databaseURL),
		PublicURL:             publicURL,
		TokenKey:              got.TokenKey,
		GatewayToken:          settings.NewSecret(gatewayToken),
		ModulesToken:          settings.NewSecret(modulesToken),
		APIToken:              settings.NewSecret(apiToken),
		ModulesFile:           "",
		AllowPrivateAddresses: false,
		ListenAddress:         ":8180",
		APIListenAddress:      ":8181",
		LogLevel:              slog.LevelInfo,
	}
	if got != want {
		t.Errorf("Load = %+v, want %+v", got, want)
	}

	if text := hex.EncodeToString(key[:]); text != tokenKey {
		t.Errorf("key = %s, want %s", text, tokenKey)
	}
}

func TestLoad_AllSettings(t *testing.T) {
	t.Parallel()

	values := required()
	maps.Copy(values, map[string]string{
		envPublicURL:                   publicURL + "/roaming",
		"OCPI_MODULES_FILE":            "/etc/ocpi/modules.conf",
		"OCPI_ALLOW_PRIVATE_ADDRESSES": "true",
		"OCPI_LISTEN_ADDRESS":          "127.0.0.1:1",
		"OCPI_API_LISTEN_ADDRESS":      "127.0.0.1:2",
		"OCPI_LOG_LEVEL":               "debug",
	})

	got, err := load(values)
	if err != nil {
		t.Fatalf(loadFailed, err)
	}

	if got.PublicURL != publicURL+"/roaming" ||
		got.ModulesFile != "/etc/ocpi/modules.conf" ||
		!got.AllowPrivateAddresses ||
		got.ListenAddress != "127.0.0.1:1" ||
		got.APIListenAddress != "127.0.0.1:2" ||
		got.LogLevel != slog.LevelDebug {
		t.Errorf("Load = %+v", got)
	}
}

// Each wrong setting stops the core. The error names the variable, never its
// value.
func TestLoad_Refuses(t *testing.T) {
	t.Parallel()

	const name = envPublicURL

	invalid := settings.ErrInvalid
	tests := map[string]struct {
		name  string
		value string
		want  error
	}{
		"no database":      {envDatabaseURL, "", settings.ErrMissing},
		"no public URL":    {name, " ", settings.ErrMissing},
		"no key":           {envTokenKey, "", settings.ErrMissing},
		"no gateway token": {envGatewayToken, "", settings.ErrMissing},
		"no modules token": {envModulesToken, "", settings.ErrMissing},
		"no API token":     {envAPIToken, "", settings.ErrMissing},
		"http":             {name, "http://a.example", invalid},
		"a query":          {name, publicURL + "?a=b", invalid},
		"an empty query":   {name, publicURL + "?", invalid},
		"only slashes":     {name, "///", invalid},
		"no host name":     {name, "https://:443", invalid},
		"a fragment":       {name, publicURL + "#a", invalid},
		"a user":           {name, "https://u:p@a.example", invalid},
		"no host":          {name, "https:///ocpi", invalid},
		"no URL":           {name, "https://%zz", invalid},
		"a long URL": {
			name, publicURL + strings.Repeat("a", tooLong), invalid,
		},
		"31 bytes":       {envTokenKey, tokenKey[oneByte:], invalid},
		"no hexadecimal": {envTokenKey, "xy" + tokenKey[oneByte:], invalid},
		"31 characters": {
			envGatewayToken,
			strings.TrimPrefix(gatewayToken, "g"),
			invalid,
		},
		"a space":          {envModulesToken, "a " + modulesToken, invalid},
		"two equal tokens": {envAPIToken, gatewayToken, invalid},
		"another switch": {
			"OCPI_ALLOW_PRIVATE_ADDRESSES", "yes", invalid,
		},
		"another level": {"OCPI_LOG_LEVEL", "loud", invalid},
	}

	for title, test := range tests {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			var none settings.Core

			got, err := load(with(test.name, test.value))
			if !errors.Is(err, test.want) || got != none {
				t.Fatalf("Load = %+v (%v), want %v", got, err, test.want)
			}

			checkText(t, err.Error(), test.name, test.value)
		})
	}
}

// checkText checks that the text of an error names the setting, without its
// value.
func checkText(t *testing.T, text, name, value string) {
	t.Helper()

	if !strings.Contains(text, name) {
		t.Errorf("%q does not name %s", text, name)
	}

	value = strings.TrimSpace(value)
	if value != "" && strings.Contains(text, value) {
		t.Errorf("%q holds the value", text)
	}
}

// Every wrong setting is in the error, so the operator corrects them at once.
func TestLoad_NamesEveryWrongSetting(t *testing.T) {
	t.Parallel()

	_, err := load(nil)
	if err == nil {
		t.Fatal("Load: no error")
	}

	for name := range required() {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("%q does not name %s", err, name)
		}
	}
}

// Printing the settings shows no secret.
func TestCore_HidesSecrets(t *testing.T) {
	t.Parallel()

	got, err := load(required())
	if err != nil {
		t.Fatalf(loadFailed, err)
	}

	var logged strings.Builder

	slog.New(slog.NewTextHandler(&logged, nil)).Info("start",
		"all", got, "token", got.APIToken, "key", got.TokenKey)

	text := fmt.Sprintf("%v %+v %#v %s", got, got, got, got.APIToken) +
		logged.String()
	secrets := required()
	// The key is decoded, so its bytes can show too.
	key := got.TokenKey.Value()
	secrets["the bytes of the key"] = fmt.Sprintf("%v", key[:])
	secrets["the key in Go syntax"] = strings.Trim(
		fmt.Sprintf("%#v", key[:]), "[]byte{}",
	)

	for name, secret := range secrets {
		if name != envPublicURL && strings.Contains(text, secret) {
			t.Errorf("the text shows %s", name)
		}
	}
}
