package main

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/marquiz/mythtv-webui/internal/auth"
	"github.com/marquiz/mythtv-webui/internal/guide"
)

// config is read from the environment.
type config struct {
	backendURL string
	// The guide's MythTV account; empty for no login.
	backendUsername, backendPassword string
	mode                             string // live or replay
	fixturesDir                      string
	replayShift                      bool
	// replayNow, if set, is the server's clock at startup in replay mode.
	replayNow     time.Time
	writesEnabled bool
	// customExpressions allows rules with the user's own SQL.
	customExpressions bool
	refreshInterval   time.Duration
	nativeURL         string
	backendTimeout    time.Duration
	listenAddr        string
	// allowedHosts are the guide's hostnames, apart from the login's.
	allowedHosts []string
	logLevel     slog.Level
	// login is the OpenID Connect client; nil for no login.
	login *auth.Config
	// options tells where the UI shows the recording options.
	options guide.OptionLayout
}

func configFromEnv() (config, error) {
	cfg := config{
		backendURL:      env("BACKEND_URL", "http://localhost:6544"),
		backendUsername: os.Getenv("BACKEND_USERNAME"),
		backendPassword: os.Getenv("BACKEND_PASSWORD"),
		mode:            env("MODE", "live"),
		fixturesDir:     env("FIXTURES_DIR", "fixtures"),
		nativeURL:       os.Getenv("NATIVE_UI_URL"),
		listenAddr:      env("LISTEN_ADDR", ":8080"),
	}
	if cfg.mode != "live" && cfg.mode != "replay" {
		return cfg, fmt.Errorf("MODE must be live or replay, not %q", cfg.mode)
	}
	if cfg.backendUsername != "" && cfg.backendPassword == "" {
		return cfg, fmt.Errorf("BACKEND_USERNAME is set, but BACKEND_PASSWORD is missing")
	}
	if cfg.backendUsername == "" && cfg.backendPassword != "" {
		return cfg, fmt.Errorf("BACKEND_PASSWORD is set, but BACKEND_USERNAME is missing")
	}
	var err error
	if cfg.login, err = loginFromEnv(); err != nil {
		return cfg, err
	}
	requireLogin, err := boolEnv("REQUIRE_LOGIN", false)
	if err != nil {
		return cfg, err
	}
	if requireLogin && cfg.login == nil {
		return cfg, fmt.Errorf("REQUIRE_LOGIN is set, but the OIDC settings are missing")
	}
	if err = cfg.logLevel.UnmarshalText([]byte(env("LOG_LEVEL", "info"))); err != nil {
		return cfg, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error, not %q", os.Getenv("LOG_LEVEL"))
	}
	if cfg.allowedHosts, err = hostsEnv("ALLOWED_HOSTS"); err != nil {
		return cfg, err
	}
	if cfg.replayShift, err = boolEnv("REPLAY_SHIFT", true); err != nil {
		return cfg, err
	}
	if v := os.Getenv("REPLAY_NOW"); v != "" {
		if cfg.mode != "replay" {
			return cfg, fmt.Errorf("REPLAY_NOW is only allowed with MODE=replay")
		}
		if cfg.replayNow, err = time.Parse(time.RFC3339, v); err != nil {
			return cfg, fmt.Errorf("REPLAY_NOW: %q is not an ISO-8601 time", v)
		}
	}
	if cfg.writesEnabled, err = boolEnv("WRITES_ENABLED", false); err != nil {
		return cfg, err
	}
	if cfg.customExpressions, err = boolEnv("CUSTOM_EXPRESSIONS", false); err != nil {
		return cfg, err
	}
	if cfg.refreshInterval, err = durationEnv("REFRESH_INTERVAL", 5*time.Minute); err != nil {
		return cfg, err
	}
	if cfg.backendTimeout, err = durationEnv("BACKEND_TIMEOUT", 8*time.Second); err != nil {
		return cfg, err
	}
	cfg.options, err = guide.ParseOptionLayout(os.Getenv("RECORDING_OPTIONS_MAIN"), os.Getenv("RECORDING_OPTIONS_MORE"))
	if err != nil {
		return cfg, fmt.Errorf("RECORDING_OPTIONS_MAIN and RECORDING_OPTIONS_MORE: %w", err)
	}
	return cfg, nil
}

// loginFromEnv returns nil if no login is configured. A part of the settings
// is an error, so that a mistake does not leave the guide open.
func loginFromEnv() (*auth.Config, error) {
	login := auth.Config{
		IssuerURL:    os.Getenv("OIDC_ISSUER_URL"),
		ClientID:     os.Getenv("OIDC_CLIENT_ID"),
		ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("OIDC_REDIRECT_URL"),
	}
	if login == (auth.Config{}) {
		return nil, nil
	}
	var missing []string
	for _, name := range []string{"OIDC_ISSUER_URL", "OIDC_CLIENT_ID", "OIDC_CLIENT_SECRET", "OIDC_REDIRECT_URL"} {
		if os.Getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("the login needs all OIDC settings, but %s is missing", strings.Join(missing, ", "))
	}
	return &login, nil
}

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// hostsEnv reads a comma-separated list of hostnames.
func hostsEnv(name string) ([]string, error) {
	var hosts []string
	for host := range strings.SplitSeq(os.Getenv(name), ",") {
		host = strings.TrimSpace(host)
		if host == "" {
			continue
		}
		if strings.ContainsAny(host, ":/*") {
			return nil, fmt.Errorf("%s: %q must be only a hostname, e.g. guide.example", name, host)
		}
		hosts = append(hosts, host)
	}
	return hosts, nil
}

func boolEnv(name string, def bool) (bool, error) {
	v := os.Getenv(name)
	if v == "" {
		return def, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s: %q is not a boolean", name, v)
	}
	return b, nil
}

func durationEnv(name string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(name)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s: %q is not a positive duration, e.g. 5m", name, v)
	}
	return d, nil
}
