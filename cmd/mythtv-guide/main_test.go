package main

import (
	"context"
	"encoding/json"
	"log/slog"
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
		mode: "replay", fixturesDir: dir, replayShift: true, writesEnabled: true, customExpressions: true,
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

	resp, err = http.Post(app.URL+"/api/rules", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("POST /api/rules: got %d, want 403", resp.StatusCode)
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

func TestLogLevelConfig(t *testing.T) {
	for value, want := range map[string]slog.Level{"": slog.LevelInfo, "debug": slog.LevelDebug, "warn": slog.LevelWarn} {
		t.Setenv("LOG_LEVEL", value)
		cfg, err := configFromEnv()
		if err != nil || cfg.logLevel != want {
			t.Errorf("%q: got %v, %v", value, cfg.logLevel, err)
		}
	}
	t.Setenv("LOG_LEVEL", "verbose")
	if _, err := configFromEnv(); err == nil || !strings.Contains(err.Error(), "LOG_LEVEL") {
		t.Errorf("got error %v, want one naming LOG_LEVEL", err)
	}
}

func TestCredentialsConfig(t *testing.T) {
	for _, tc := range []struct{ username, password, missing string }{
		{"", "", ""},
		{"guide", "secret", ""},
		{"guide", "", "BACKEND_PASSWORD is missing"},
		{"", "secret", "BACKEND_USERNAME is missing"},
	} {
		t.Setenv("BACKEND_USERNAME", tc.username)
		t.Setenv("BACKEND_PASSWORD", tc.password)
		cfg, err := configFromEnv()
		if tc.missing != "" {
			if err == nil || !strings.Contains(err.Error(), tc.missing) || strings.Contains(err.Error(), "secret") {
				t.Errorf("%+v: got error %v", tc, err)
			}
			continue
		}
		if err != nil || cfg.backendUsername != tc.username || cfg.backendPassword != tc.password {
			t.Errorf("%+v: got %+v, %v", tc, cfg, err)
		}
	}
}

// A wrong password is told to the user, and a right one is used.
func TestLoginToBackend(t *testing.T) {
	mt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/Myth/LoginUser" {
			var params map[string]string
			json.NewDecoder(r.Body).Decode(&params)
			token := ""
			if params["Password"] == "right" {
				token = "token"
			}
			json.NewEncoder(w).Encode(map[string]string{"String": token})
			return
		}
		if r.Header.Get("Authorization") != "token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"ProgramList": {"Programs": []}, "ProgramGuide": {"Channels": []}}`))
	}))
	defer mt.Close()

	for password, want := range map[string]int{"right": http.StatusOK, "wrong": http.StatusBadGateway} {
		cfg := config{mode: "live", backendURL: mt.URL, backendUsername: "guide", backendPassword: password,
			refreshInterval: time.Hour, backendTimeout: 5 * time.Second}
		srv, snap, err := newApp(cfg)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		go snap.Run(ctx)
		// Until the first load is done, the reply is another error.
		var w *httptest.ResponseRecorder
		for range 100 {
			w = httptest.NewRecorder()
			srv.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/upcoming", nil))
			if w.Code == want {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		cancel()
		if w.Code != want {
			t.Errorf("%s password: got %d %s", password, w.Code, w.Body)
		}
		if want != http.StatusOK && !strings.Contains(w.Body.String(), "refused the login") {
			t.Errorf("unexpected error %s", w.Body)
		}
	}
}
