package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marquiz/mythtv-webui/internal/auth"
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
	srv.Handler().ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/api/mode", nil))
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

func TestAllowedHosts(t *testing.T) {
	t.Setenv("ALLOWED_HOSTS", "guide.example, tv.example")
	cfg, err := configFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	srv, _, err := newApp(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for host, want := range map[string]int{"guide.example": 200, "tv.example": 200, "evil.example": 403} {
		w := httptest.NewRecorder()
		srv.Handler().ServeHTTP(w, httptest.NewRequest("GET", "http://"+host+"/api/mode", nil))
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", host, w.Code, want)
		}
	}

	for _, value := range []string{"https://guide.example", "guide.example:8080", "*.example"} {
		t.Setenv("ALLOWED_HOSTS", value)
		if _, err := configFromEnv(); err == nil || !strings.Contains(err.Error(), "ALLOWED_HOSTS") {
			t.Errorf("%s: got error %v, want one naming ALLOWED_HOSTS", value, err)
		}
	}
}

func TestBackendForLog(t *testing.T) {
	cfg := config{mode: "live", backendURL: "http://guide:secret@mythtv.example:6544"}
	if got := backendForLog(cfg); got != "http://guide:xxxxx@mythtv.example:6544" {
		t.Errorf("got %s", got)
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
			srv.Handler().ServeHTTP(w, httptest.NewRequest("GET", "http://localhost/api/upcoming", nil))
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

func TestLoginConfig(t *testing.T) {
	settings := map[string]string{
		"OIDC_ISSUER_URL":    "https://idp.example/",
		"OIDC_CLIENT_ID":     "guide",
		"OIDC_CLIENT_SECRET": "secret",
		"OIDC_REDIRECT_URL":  "https://guide.example/auth/callback",
	}
	if cfg, err := configFromEnv(); err != nil || cfg.login != nil {
		t.Errorf("nothing set: got %+v, %v", cfg.login, err)
	}
	for name, value := range settings {
		t.Setenv(name, value)
	}
	cfg, err := configFromEnv()
	if err != nil || cfg.login == nil || cfg.login.ClientSecret != "secret" {
		t.Errorf("all set: got %+v, %v", cfg.login, err)
	}
	for name, value := range settings {
		t.Setenv(name, "")
		if _, err := configFromEnv(); err == nil || !strings.Contains(err.Error(), name+" is missing") {
			t.Errorf("without %s: got error %v", name, err)
		}
		t.Setenv(name, value)
	}
}

func TestRequireLogin(t *testing.T) {
	t.Setenv("REQUIRE_LOGIN", "true")
	if _, err := configFromEnv(); err == nil || !strings.Contains(err.Error(), "REQUIRE_LOGIN") {
		t.Errorf("without a login: got error %v", err)
	}
	t.Setenv("OIDC_ISSUER_URL", "https://idp.example/")
	t.Setenv("OIDC_CLIENT_ID", "guide")
	t.Setenv("OIDC_CLIENT_SECRET", "secret")
	t.Setenv("OIDC_REDIRECT_URL", "https://guide.example/auth/callback")
	if cfg, err := configFromEnv(); err != nil || cfg.login == nil {
		t.Errorf("with a login: got %+v, %v", cfg.login, err)
	}
	t.Setenv("REQUIRE_LOGIN", "yes please")
	if _, err := configFromEnv(); err == nil {
		t.Error("not a boolean: no error")
	}
}

// With a login configured, no part of the API works without a session, and
// nothing is sent to MythTV or the provider.
func TestLoginRequired(t *testing.T) {
	requests := make(chan string, 100)
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.URL.Path
	}))
	defer other.Close()

	cfg := config{mode: "live", backendURL: other.URL, writesEnabled: true,
		refreshInterval: time.Hour, backendTimeout: time.Second,
		login: &auth.Config{IssuerURL: other.URL, ClientID: "guide", ClientSecret: "secret",
			RedirectURL: "https://guide.example/auth/callback"}}
	srv, _, err := newApp(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/api/mode", 401},
		{"GET", "/api/guide", 401},
		{"GET", "/api/programmes/1/2026-12-25T10:00:00Z", 401},
		{"GET", "/api/upcoming", 401},
		{"GET", "/api/rule-options", 401},
		{"POST", "/api/rules", 401},
		{"DELETE", "/api/rules/1", 401},
		{"GET", "/api/unknown", 401},
		{"GET", "/healthz", 200},
	} {
		w := httptest.NewRecorder()
		srv.Handler().ServeHTTP(w, httptest.NewRequest(tc.method, "https://guide.example"+tc.path, nil))
		if w.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, w.Code, tc.want)
		}
		if tc.want == 401 && !strings.Contains(w.Body.String(), `"error":"login required"`) {
			t.Errorf("%s %s: got %s", tc.method, tc.path, w.Body)
		}
	}
	if len(requests) > 0 {
		t.Errorf("unexpected request to %s", <-requests)
	}
}

// The login's error page gets the security headers too.
func TestLoginPageHeaders(t *testing.T) {
	cfg := config{mode: "live", backendURL: "http://mythtv.example", refreshInterval: time.Hour, backendTimeout: time.Second,
		login: &auth.Config{IssuerURL: "https://idp.example/", ClientID: "guide", ClientSecret: "secret",
			RedirectURL: "https://guide.example/auth/callback"}}
	srv, _, err := newApp(cfg)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, httptest.NewRequest("GET", "https://guide.example/auth/callback", nil))
	if w.Code != 400 || !strings.Contains(w.Body.String(), "Login failed") {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
	for _, name := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy", "Strict-Transport-Security"} {
		if w.Header().Get(name) == "" {
			t.Errorf("no %s", name)
		}
	}
}

// Slow and idle clients are disconnected.
func TestSlowClients(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			http.Error(w, "too slow", http.StatusBadRequest)
		}
	})
	srv := newHTTPServer("", h)
	if srv.ReadTimeout <= 0 || srv.IdleTimeout <= 0 {
		t.Fatalf("no timeouts: %+v", srv)
	}
	srv.ReadTimeout = 100 * time.Millisecond
	srv.IdleTimeout = 100 * time.Millisecond
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go srv.Serve(l)
	defer srv.Close()

	for name, tc := range map[string]struct{ request, status string }{
		"slow body": {"POST / HTTP/1.1\r\nHost: guide.example\r\nContent-Length: 10\r\n\r\nabc", "400"},
		"idle":      {"GET / HTTP/1.1\r\nHost: guide.example\r\n\r\n", "200"},
	} {
		conn, err := net.Dial("tcp", l.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(10 * time.Second))
		io.WriteString(conn, tc.request)
		// ReadAll returns without an error only when the server closes.
		reply, err := io.ReadAll(conn)
		if err != nil {
			t.Errorf("%s: the connection was not closed: %v", name, err)
		}
		if !strings.HasPrefix(string(reply), "HTTP/1.1 "+tc.status) {
			t.Errorf("%s: got %q", name, reply)
		}
	}
}
