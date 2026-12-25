package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/marquiz/mythtv-webui/internal/guide"
)

func TestReplayIsReadOnly(t *testing.T) {
	dir := t.TempDir()
	guideJSON := `{"ProgramGuide": {"Channels": [{"ChanId": 1, "ChanNum": "1", "Visible": true, "Programs": []}]}}`
	if err := os.WriteFile(filepath.Join(dir, "guide-2026-12-25.json"), []byte(guideJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := config{
		mode: "replay", fixturesDir: dir, replayShift: true, writesEnabled: true,
		refreshInterval: time.Hour, backendTimeout: time.Second,
		// Replay must not use the backend at all.
		backendURL: "http://192.0.2.1:6544",
	}
	srv, snap, err := newApp(cfg, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go snap.Run(ctx)
	app := httptest.NewServer(srv.Handler())
	defer app.Close()

	resp, err := http.Get(app.URL + "/api/mode")
	if err != nil {
		t.Fatal(err)
	}
	var mode guide.Mode
	json.NewDecoder(resp.Body).Decode(&mode)
	resp.Body.Close()
	if mode.Mode != "replay" || mode.WritesEnabled || len(mode.Actions) != 0 {
		t.Errorf("unexpected mode %+v", mode)
	}

	for _, path := range []string{"/api/recordings", "/api/skips"} {
		resp, err := http.Post(app.URL+path, "application/json", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("POST %s: got %d, want 403", path, resp.StatusCode)
		}
	}
}
