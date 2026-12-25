// Command mythtv-guide serves a web UI for the MythTV program guide.
//
// Usage:
//
//	mythtv-guide            serve the UI (configured from the environment)
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the container image has no zoneinfo

	"github.com/marquiz/mythtv-webui/internal/guide"
	"github.com/marquiz/mythtv-webui/internal/mythtv"
	"github.com/marquiz/mythtv-webui/internal/server"
	"github.com/marquiz/mythtv-webui/web"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("exiting", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := configFromEnv()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return serve(ctx, cfg)
}

func serve(ctx context.Context, cfg config) error {
	if cfg.writesEnabled {
		slog.Warn("WRITES_ENABLED is set, but writes are not implemented yet; staying read-only")
	}

	var reader mythtv.Reader
	switch cfg.mode {
	case "live":
		client, err := mythtv.NewClient(cfg.backendURL, cfg.backendTimeout)
		if err != nil {
			return err
		}
		reader = client
	default:
		return fmt.Errorf("MODE=%s is not supported yet", cfg.mode)
	}

	snap := guide.NewSnapshot(reader, guide.SnapshotConfig{
		GuideInterval:    cfg.refreshInterval,
		ScheduleInterval: time.Minute,
		Retry:            30 * time.Second,
	})
	go snap.Run(ctx)

	srv := server.New(server.Config{Mode: cfg.mode, NativeURL: cfg.nativeURL, Data: snap})
	srv.Handle("/", server.SPAHandler(web.SPA()))

	httpSrv := &http.Server{
		Addr:              cfg.listenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	errc := make(chan error, 1)
	go func() { errc <- httpSrv.ListenAndServe() }()
	slog.Info("listening", "addr", cfg.listenAddr, "mode", cfg.mode, "backend", cfg.backendURL,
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
