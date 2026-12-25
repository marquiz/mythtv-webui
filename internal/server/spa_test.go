package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"
	"testing/fstest"
	"time"
)

func TestSPAAndAPIShareOrigin(t *testing.T) {
	spa := fstest.MapFS{
		"index.html":             {Data: []byte(`<!doctype html><script type="module" src="/assets/index-abc123.js"></script>`)},
		"assets/index-abc123.js": {Data: []byte(`fetch("/api/mode")`)},
	}
	mt := httptest.NewServer(testBackend())
	defer mt.Close()
	srv := New(Config{Mode: "live", Data: testSnapshot(t, mt.URL, time.Second, true)})
	srv.Handle("/", SPAHandler(spa))
	app := httptest.NewServer(srv.Handler())
	defer app.Close()

	page := do(t, "GET", app.URL+"/")
	if page.status != 200 || page.header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("index: %d %v", page.status, page.header)
	}

	// The page refers to its script by path, so it loads from the page's origin.
	src := regexp.MustCompile(`src="([^"]+)"`).FindSubmatch(page.body)
	if src == nil {
		t.Fatal("no script in index.html")
	}
	scriptURL, err := url.Parse(app.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	scriptURL, _ = scriptURL.Parse(string(src[1]))
	appURL, _ := url.Parse(app.URL)
	if scriptURL.Host != appURL.Host || scriptURL.Scheme != appURL.Scheme {
		t.Errorf("script %s is not on the page's origin %s", scriptURL, app.URL)
	}
	script := do(t, "GET", scriptURL.String())
	if script.status != 200 || script.header.Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Errorf("asset: %d %v", script.status, script.header)
	}

	mode := do(t, "GET", app.URL+"/api/mode")
	if mode.status != 200 || mode.header.Get("Content-Type") != "application/json" {
		t.Errorf("mode: %d %v", mode.status, mode.header)
	}

	if r := do(t, "GET", app.URL+"/nonexistent"); r.status != http.StatusNotFound {
		t.Errorf("unknown file: %d", r.status)
	}
}

func TestSPANotBuilt(t *testing.T) {
	app := httptest.NewServer(SPAHandler(nil))
	defer app.Close()
	if r := do(t, "GET", app.URL+"/"); r.status != http.StatusNotFound {
		t.Errorf("got %d, want 404", r.status)
	}
}
