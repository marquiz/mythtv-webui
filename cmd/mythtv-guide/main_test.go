package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marquiz/mythtv-webui/internal/guide"
	"github.com/marquiz/mythtv-webui/internal/mythtv"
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
	srv, snap, err := newApp(cfg)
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

func TestRecordingOptionsConfig(t *testing.T) {
	t.Setenv("RECORDING_OPTIONS_MAIN", "group,endLate")
	t.Setenv("RECORDING_OPTIONS_MORE", "none")
	cfg, err := configFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	srv, _, err := newApp(cfg)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/mode", nil))
	if want := `"options":{"main":["group","endLate"],"more":[]}`; !strings.Contains(w.Body.String(), want) {
		t.Errorf("got %s, want %s in it", w.Body, want)
	}

	t.Setenv("RECORDING_OPTIONS_MORE", "endlate")
	if _, err := configFromEnv(); err == nil || !strings.Contains(err.Error(), "endlate") {
		t.Errorf("got error %v, want one naming the option", err)
	}
}

func TestFixtureSetsLoad(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		t.Fatal(err)
	}
	for _, set := range []string{"synthetic", "dst-end"} {
		r, err := mythtv.NewReplay(filepath.Join("../../fixtures", set), loc, false, time.Now())
		if err != nil {
			t.Errorf("%s: %v", set, err)
			continue
		}
		chans, _ := r.ProgramGuide(context.Background(), time.Time{}, time.Date(3000, 1, 1, 0, 0, 0, 0, time.UTC))
		n := 0
		for _, c := range chans {
			n += len(c.Programs)
		}
		if n == 0 {
			t.Errorf("%s: no programmes", set)
		}
	}

	// The synthetic set has each special status.
	r, err := mythtv.NewReplay("../../fixtures/synthetic", loc, false, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	up, _ := r.UpcomingList(context.Background())
	want := map[mythtv.RecStatus]bool{mythtv.StatusConflict: true, mythtv.StatusDontRecord: true}
	types := map[mythtv.RecType]bool{}
	for _, p := range up {
		delete(want, p.Recording.Status)
		types[p.Recording.RecType] = true
	}
	if len(want) != 0 || !types[mythtv.RecTypeWeekly] || !types[mythtv.RecTypeAll] {
		t.Errorf("synthetic upcoming list lacks statuses %v or rule types (has %v)", want, types)
	}
}
