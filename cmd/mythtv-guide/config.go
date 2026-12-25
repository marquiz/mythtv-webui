package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// config is read from the environment.
type config struct {
	backendURL      string
	mode            string // live or replay
	fixturesDir     string
	replayShift     bool
	writesEnabled   bool
	refreshInterval time.Duration
	nativeURL       string
	backendTimeout  time.Duration
	listenAddr      string
}

func configFromEnv() (config, error) {
	cfg := config{
		backendURL:  env("BACKEND_URL", "http://localhost:6544"),
		mode:        env("MODE", "live"),
		fixturesDir: env("FIXTURES_DIR", "fixtures"),
		nativeURL:   os.Getenv("NATIVE_UI_URL"),
		listenAddr:  env("LISTEN_ADDR", ":8080"),
	}
	if cfg.mode != "live" && cfg.mode != "replay" {
		return cfg, fmt.Errorf("MODE must be live or replay, not %q", cfg.mode)
	}
	var err error
	if cfg.replayShift, err = boolEnv("REPLAY_SHIFT", true); err != nil {
		return cfg, err
	}
	if cfg.writesEnabled, err = boolEnv("WRITES_ENABLED", false); err != nil {
		return cfg, err
	}
	if cfg.refreshInterval, err = durationEnv("REFRESH_INTERVAL", 5*time.Minute); err != nil {
		return cfg, err
	}
	if cfg.backendTimeout, err = durationEnv("BACKEND_TIMEOUT", 8*time.Second); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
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
