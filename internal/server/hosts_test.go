package server

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCheckHost(t *testing.T) {
	srv := New(Config{AllowedHosts: []string{"guide.example", "tv.example"}})
	srv.Handle("/", SPAHandler(fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}}))
	for host, want := range map[string]int{
		"guide.example":          200,
		"guide.example:8080":     200,
		"Guide.Example":          200,
		"tv.example":             200,
		"localhost:8080":         200,
		"guide":                  200,
		"192.0.2.1":              200,
		"192.0.2.1:8080":         200,
		"[2001:db8::1]":          200,
		"[2001:db8::1]:8080":     200,
		"evil.example":           403,
		"evil.example:8080":      403,
		"guide.example.evil":     403,
		"evil.guide.example":     403,
		"192.0.2.1.evil.example": 403,
	} {
		for _, path := range []string{"/", "/api/mode", "/healthz"} {
			r := httptest.NewRequest("GET", path, nil)
			r.Host = host
			w := httptest.NewRecorder()
			srv.Handler().ServeHTTP(w, r)
			if w.Code != want {
				t.Errorf("%s%s: got %d, want %d", host, path, w.Code, want)
			}
			if want == 403 && !strings.Contains(w.Body.String(), "ALLOWED_HOSTS") {
				t.Errorf("%s%s: got %s", host, path, w.Body)
			}
		}
	}
}
