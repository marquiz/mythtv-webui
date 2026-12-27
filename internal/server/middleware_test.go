package server

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLogRequests(t *testing.T) {
	tests := []struct {
		path   string
		status int
		level  string
	}{
		{"/healthz", 200, "DEBUG"},
		{"/healthz", 500, "INFO"},
		{"/api/guide", 200, "INFO"},
	}
	for _, tt := range tests {
		var log bytes.Buffer
		old := slog.Default()
		slog.SetDefault(slog.New(slog.NewJSONHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug})))
		h := logRequests(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tt.status)
		}))
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", tt.path, nil))
		slog.SetDefault(old)

		if !strings.Contains(log.String(), `"level":"`+tt.level+`"`) {
			t.Errorf("%s with %d: want level %s, got %s", tt.path, tt.status, tt.level, log.String())
		}
	}
}

func TestLoginCodeIsNotLogged(t *testing.T) {
	var log bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	defer slog.SetDefault(old)
	h := logRequests(http.NotFoundHandler())
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/auth/callback?code=secret", nil))
	if !strings.Contains(log.String(), "/auth/callback") || strings.Contains(log.String(), "secret") {
		t.Errorf("unexpected log %s", log.String())
	}
}
