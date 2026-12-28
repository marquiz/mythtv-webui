// Command mythtv-guide serves a web UI for the MythTV program guide.
//
// Usage:
//
//	mythtv-guide                     serve the UI (configured from the environment)
//	mythtv-guide capture -out DIR    save fixtures for replay from BACKEND_URL
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the container image has no zoneinfo

	"github.com/marquiz/mythtv-webui/internal/auth"
	"github.com/marquiz/mythtv-webui/internal/guide"
	"github.com/marquiz/mythtv-webui/internal/mythtv"
	"github.com/marquiz/mythtv-webui/internal/server"
	"github.com/marquiz/mythtv-webui/web"
)

func main() {
	setLogLevel(slog.LevelInfo) // until the configuration is read
	if err := run(); err != nil {
		slog.Error("exiting", "error", err)
		os.Exit(1)
	}
}

func setLogLevel(level slog.Level) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
}

func run() error {
	cfg, err := configFromEnv()
	if err != nil {
		return err
	}
	setLogLevel(cfg.logLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	args := os.Args[1:]
	if len(args) > 0 && args[0] == "capture" {
		return capture(ctx, cfg, args[1:])
	}
	if len(args) > 0 {
		return fmt.Errorf("unknown command %q", args[0])
	}
	return serve(ctx, cfg)
}

// newClient returns a client for the backend, with a login if configured.
func newClient(cfg config, timeout time.Duration) (*mythtv.Client, error) {
	client, err := mythtv.NewClient(cfg.backendURL, timeout)
	if err != nil {
		return nil, err
	}
	if cfg.backendUsername != "" {
		client.UseLogin(cfg.backendUsername, cfg.backendPassword)
	}
	return client, nil
}

// capture saves fixtures for replay mode from the live backend.
func capture(ctx context.Context, cfg config, args []string) error {
	fs := flag.NewFlagSet("capture", flag.ContinueOnError)
	out := fs.String("out", "", "directory to save the fixtures in")
	timeout := fs.Duration("timeout", 60*time.Second, "timeout of each MythTV call")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("capture: -out is required")
	}
	// Log every MythTV request, to show that only GETs are sent, and the
	// login if there is one.
	setLogLevel(slog.LevelDebug)
	client, err := newClient(cfg, *timeout)
	if err != nil {
		return err
	}
	return mythtv.Capture(ctx, client, *out, time.Local, time.Now())
}

// clock returns the server's clock: the real time, or with REPLAY_NOW the
// time running from that instant.
func clock(cfg config) func() time.Time {
	if cfg.replayNow.IsZero() {
		return time.Now
	}
	started := time.Now()
	return func() time.Time { return cfg.replayNow.Add(time.Since(started)) }
}

// newApp creates the server and the snapshot it serves; run the snapshot
// with snap.Run.
func newApp(cfg config) (*server.Server, *guide.Snapshot, error) {
	now := clock(cfg)
	var reader mythtv.Reader
	var writer mythtv.Writer // only in live mode with writes enabled
	switch cfg.mode {
	case "live":
		client, err := newClient(cfg, cfg.backendTimeout)
		if err != nil {
			return nil, nil, err
		}
		reader = client
		if cfg.writesEnabled {
			writer = mythtv.NewWriteClient(client)
		}
	case "replay":
		replay, err := mythtv.NewReplay(cfg.fixturesDir, time.Local, cfg.replayShift, now())
		if err != nil {
			return nil, nil, err
		}
		slog.Info("replaying fixtures", "dir", cfg.fixturesDir, "shift", cfg.replayShift, "data", replay.String())
		reader = replay
		if cfg.writesEnabled {
			slog.Warn("WRITES_ENABLED is ignored in replay mode")
		}
	}

	snap := guide.NewSnapshot(reader, guide.SnapshotConfig{
		GuideInterval:    cfg.refreshInterval,
		ScheduleInterval: time.Minute,
		Retry:            30 * time.Second,
		Now:              now,
	})
	srvCfg := server.Config{Mode: cfg.mode, NativeURL: cfg.nativeURL, Data: snap, Options: cfg.options,
		AllowedHosts: cfg.allowedHosts}
	if writer != nil {
		srvCfg.Scheduler = guide.NewScheduler(writer, snap, time.Second, cfg.customExpressions)
	}
	if cfg.login != nil {
		login, err := auth.New(*cfg.login)
		if err != nil {
			return nil, nil, fmt.Errorf("OIDC_REDIRECT_URL: %w", err)
		}
		srvCfg.Login = login.Handler
		srvCfg.AllowedHosts = append(srvCfg.AllowedHosts, login.Hostname())
	}
	srv := server.New(srvCfg)
	srv.Handle("/", server.SPAHandler(web.SPA()))
	return srv, snap, nil
}

// newHTTPServer returns a server that closes slow and idle connections. It has
// no WriteTimeout, as a write waits for MythTV.
func newHTTPServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
}

// backendForLog returns the backend's URL without its password.
func backendForLog(cfg config) string {
	if cfg.mode != "live" {
		return ""
	}
	u, err := url.Parse(cfg.backendURL)
	if err != nil {
		return ""
	}
	return u.Redacted()
}

func serve(ctx context.Context, cfg config) error {
	srv, snap, err := newApp(cfg)
	if err != nil {
		return err
	}
	go snap.Run(ctx)

	httpSrv := newHTTPServer(cfg.listenAddr, srv.Handler())
	errc := make(chan error, 1)
	go func() { errc <- httpSrv.ListenAndServe() }()
	slog.Info("listening", "addr", cfg.listenAddr, "mode", cfg.mode, "backend", backendForLog(cfg),
		"backend_login", cfg.backendUsername != "" && cfg.mode == "live",
		"writes", cfg.writesEnabled && cfg.mode == "live",
		"login_required", cfg.login != nil,
		"timezone", time.Now().Format("MST -07:00"))

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
