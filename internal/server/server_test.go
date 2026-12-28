package server

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/marquiz/mythtv-webui/internal/guide"
	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

// readEndpoints are the only MythTV endpoints the read API may call.
var readEndpoints = map[string]bool{
	"/Guide/GetProgramGuide":   true,
	"/Guide/GetProgramDetails": true,
	"/Dvr/GetUpcomingList":     true,
}

// mythBackend is a fake MythTV that records every request it receives.
type mythBackend struct {
	channels []mythtv.Channel
	upcoming []mythtv.Program
	delay    time.Duration

	mu   sync.Mutex
	reqs []string
}

func (b *mythBackend) requests() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.reqs...)
}

// settled returns the number of requests once the snapshot's background
// loading has finished.
func (b *mythBackend) settled() int {
	n := -1
	for n != len(b.requests()) {
		n = len(b.requests())
		time.Sleep(50 * time.Millisecond)
	}
	return n
}

func (b *mythBackend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	b.reqs = append(b.reqs, r.Method+" "+r.URL.Path)
	b.mu.Unlock()
	if b.delay > 0 {
		select {
		case <-time.After(b.delay):
		case <-r.Context().Done():
			return
		}
	}
	q := r.URL.Query()
	var reply any
	switch r.URL.Path {
	case "/Guide/GetProgramGuide":
		start, _ := time.Parse(time.RFC3339, q.Get("StartTime"))
		end, _ := time.Parse(time.RFC3339, q.Get("EndTime"))
		var chans []mythtv.Channel
		for _, c := range b.channels {
			oc := c
			oc.Programs = []mythtv.Program{}
			for _, p := range c.Programs {
				if p.StartTime.Before(end) && p.EndTime.After(start) {
					oc.Programs = append(oc.Programs, p)
				}
			}
			chans = append(chans, oc)
		}
		reply = map[string]any{"ProgramGuide": map[string]any{"Channels": chans}}
	case "/Guide/GetProgramDetails":
		start, _ := time.Parse(time.RFC3339, q.Get("StartTime"))
		p := mythtv.Program{}
		for _, c := range b.channels {
			for _, cp := range c.Programs {
				if q.Get("ChanId") == jsonInt(c.ChanID) && cp.StartTime.Equal(start) {
					p = cp
					p.Channel = &mythtv.Channel{ChanID: c.ChanID}
				}
			}
		}
		if p.StartTime.IsZero() {
			// MythTV's reply for an unknown programme.
			w.Write([]byte(`{"Program": {"StartTime": null, "Title": null}}`))
			return
		}
		reply = map[string]any{"Program": p}
	case "/Dvr/GetUpcomingList":
		reply = map[string]any{"ProgramList": map[string]any{"Programs": b.upcoming}}
	default:
		w.WriteHeader(http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(reply)
}

func jsonInt(i int) string {
	data, _ := json.Marshal(i)
	return string(data)
}

var now = time.Date(2026, 12, 25, 16, 5, 0, 0, time.UTC) // 18:05 in Helsinki

func testBackend() *mythBackend {
	at := func(h, m int) time.Time { return time.Date(2026, 12, 25, h, m, 0, 0, time.UTC) }
	news := mythtv.Program{StartTime: at(16, 0), EndTime: at(16, 30), Title: "Evening News",
		Description: "The day's news.", Recording: &mythtv.Recording{Status: mythtv.StatusWillRecord}}
	movie := mythtv.Program{StartTime: at(16, 30), EndTime: at(18, 0), Title: "Movie (7)"}
	return &mythBackend{
		channels: []mythtv.Channel{
			{ChanID: 1001, ChanNum: "1", CallSign: "ONE", ChannelName: "Aurora One", Visible: true,
				Programs: []mythtv.Program{news, movie}},
			{ChanID: 1022, ChanNum: "3030", ChannelName: "info", Visible: true},
		},
		upcoming: []mythtv.Program{{
			StartTime: news.StartTime, EndTime: news.EndTime, Title: news.Title,
			Channel: &mythtv.Channel{ChanID: 1001},
			Recording: &mythtv.Recording{Status: mythtv.StatusRecording, StatusName: "Recording",
				RecordID: 12, RecType: mythtv.RecTypeSingle},
		}},
	}
}

// testSnapshot returns a snapshot of backend, loaded if load is set.
func testSnapshot(t *testing.T, backendURL string, timeout time.Duration, load bool) *guide.Snapshot {
	t.Helper()
	client, err := mythtv.NewClient(backendURL, timeout)
	if err != nil {
		t.Fatal(err)
	}
	snap := guide.NewSnapshot(client, guide.SnapshotConfig{
		GuideInterval: time.Hour, ScheduleInterval: time.Hour, Retry: time.Hour,
		Location: time.UTC,
		Now:      func() time.Time { return now },
	})
	if !load {
		return snap
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go snap.Run(ctx)
	deadline := time.Now().Add(5 * time.Second)
	for {
		_, err1 := snap.Guide(now, now.Add(time.Hour))
		_, err2 := snap.Upcoming()
		if err1 == nil && err2 == nil {
			return snap
		}
		if time.Now().After(deadline) {
			t.Fatal("snapshot did not load")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// testServer starts the app against backend.
func testServer(t *testing.T, backendURL string, timeout time.Duration, load bool) *httptest.Server {
	t.Helper()
	srv := New(Config{Mode: "live", NativeURL: "http://mythtv.example",
		Data: testSnapshot(t, backendURL, timeout, load)})
	app := httptest.NewServer(srv.Handler())
	t.Cleanup(app.Close)
	return app
}

type response struct {
	status int
	header http.Header
	body   []byte
}

func do(t *testing.T, method, url string) response {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response{status: resp.StatusCode, header: resp.Header, body: body}
}

func decode[T any](t *testing.T, r response) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(r.body, &v); err != nil {
		t.Fatalf("invalid JSON %q: %v", r.body, err)
	}
	return v
}

func wantError(t *testing.T, r response, status int, contains string) {
	t.Helper()
	if r.status != status {
		t.Errorf("got status %d, want %d (body %s)", r.status, status, r.body)
	}
	if ct := r.header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("got Content-Type %q, want application/json", ct)
	}
	e := decode[guide.ErrorReply](t, r)
	if e.Code == "" {
		t.Errorf("error %+v has no code", e)
	}
	if e.Error == "" || !strings.Contains(e.Error+" "+e.Detail, contains) {
		t.Errorf("error %+v does not mention %q", e, contains)
	}
}

func TestReadEndpoints(t *testing.T) {
	backend := testBackend()
	mt := httptest.NewServer(backend)
	defer mt.Close()
	app := testServer(t, mt.URL, time.Second, true)

	// Mode.
	r := do(t, "GET", app.URL+"/api/mode")
	mode := decode[guide.Mode](t, r)
	if r.status != 200 || mode.WritesEnabled || len(mode.Actions) != 0 || mode.Mode != "live" ||
		mode.NativeURL != "http://mythtv.example" {
		t.Errorf("unexpected mode %d %+v", r.status, mode)
	}

	// Guide: every programme overlapping the range, with status.
	r = do(t, "GET", app.URL+"/api/guide?from=2026-12-25T16:10:00Z&to=2026-12-25T17:00:00Z")
	g := decode[guide.GuideReply](t, r)
	if r.status != 200 || len(g.Channels) != 2 || len(g.Programmes) != 2 {
		t.Fatalf("unexpected guide %d %+v", r.status, g)
	}
	p := g.Programmes[0]
	if p.ChannelID != 1001 || p.Title != "Evening News" || p.Status != guide.StatusRecording ||
		!p.Start.Equal(time.Date(2026, 12, 25, 16, 0, 0, 0, time.UTC)) || p.End.IsZero() {
		t.Errorf("unexpected programme %+v", p)
	}
	if g.Programmes[1].Title != "Movie" || g.Programmes[1].Rating != "7" {
		t.Errorf("unexpected programme %+v", g.Programmes[1])
	}
	if g.UpdatedAt.IsZero() || g.Stale {
		t.Errorf("unexpected freshness %+v", g.Freshness)
	}

	// Guide requests are served from memory.
	before := backend.settled()
	do(t, "GET", app.URL+"/api/guide?from=2026-12-25T00:00:00Z&to=2026-12-26T00:00:00Z")
	if after := len(backend.requests()); after != before {
		t.Errorf("guide request called MythTV %d times", after-before)
	}

	// Details.
	r = do(t, "GET", app.URL+"/api/programmes/1001/2026-12-25T16:00:00Z")
	d := decode[guide.Details](t, r)
	if r.status != 200 || d.Description != "The day's news." || d.Title != "Evening News" {
		t.Errorf("unexpected details %d %+v", r.status, d)
	}
	wantError(t, do(t, "GET", app.URL+"/api/programmes/1001/2026-12-25T15:00:00Z"), 404, "not found")

	// Upcoming.
	r = do(t, "GET", app.URL+"/api/upcoming")
	up := decode[guide.UpcomingReply](t, r)
	if r.status != 200 || len(up.Recordings) != 1 || up.Recordings[0].RuleID != 12 || len(up.Conflicts) != 0 {
		t.Errorf("unexpected upcoming %d %+v", r.status, up)
	}

	// Health.
	if r := do(t, "GET", app.URL+"/healthz"); r.status != 200 {
		t.Errorf("healthz: %d", r.status)
	}

	// MythTV saw only GETs to the read endpoints.
	for _, req := range backend.requests() {
		method, path, _ := strings.Cut(req, " ")
		if method != "GET" || !readEndpoints[path] {
			t.Errorf("MythTV received %s", req)
		}
	}
}

func TestWritesAndMythTVPathsRefused(t *testing.T) {
	backend := testBackend()
	mt := httptest.NewServer(backend)
	defer mt.Close()
	app := testServer(t, mt.URL, time.Second, true)
	before := backend.settled()

	for _, tt := range []struct{ method, path string }{
		{"POST", "/api/rules"},
		{"DELETE", "/api/rules/9001"},
		{"GET", "/api/rule-options"},
		{"GET", "/api/rule-options?channelId=1001&start=2026-12-25T16:30:00Z"},
	} {
		wantError(t, do(t, tt.method, app.URL+tt.path), 403, "writes are disabled")
	}
	for _, tt := range []struct{ method, path string }{
		{"GET", "/api/Content/AddLiveStream"},
		{"GET", "/api/Myth/Proxy"},
		{"POST", "/api/Dvr/DeleteRecording"},
		{"GET", "/api/Dvr/GetUpcomingList"},
	} {
		r := do(t, tt.method, app.URL+tt.path)
		if r.status != 404 && r.status != 405 {
			t.Errorf("%s %s: got %d, want 404 or 405", tt.method, tt.path, r.status)
		}
	}
	wantError(t, do(t, "POST", app.URL+"/api/guide"), 405, "method not allowed")
	wantError(t, do(t, "GET", app.URL+"/api/rules"), 405, "method not allowed")

	if after := backend.requests(); len(after) != before {
		t.Errorf("MythTV received %v", after[before:])
	}
}

func TestInvalidParameters(t *testing.T) {
	mt := httptest.NewServer(testBackend())
	defer mt.Close()
	app := testServer(t, mt.URL, time.Second, true)

	tests := []struct{ path, param string }{
		{"/api/guide?to=2026-12-25T12:00:00Z", "from"},
		{"/api/guide?from=2026-12-25T10:00:00Z", "to"},
		{"/api/guide?from=yesterday&to=2026-12-25T12:00:00Z", "from"},
		{"/api/guide?from=2026-12-25T10:00:00Z&to=2026-12-25", "to"},
		{"/api/guide?from=2026-12-25T12:00:00Z&to=2026-12-25T10:00:00Z", "to"},
		{"/api/guide?from=2026-01-01T00:00:00Z&to=2026-12-25T00:00:00Z", "to"},
		{"/api/programmes/abc/2026-12-25T16:00:00Z", "channelId"},
		{"/api/programmes/1001/now", "start"},
	}
	for _, tt := range tests {
		wantError(t, do(t, "GET", app.URL+tt.path), 400, tt.param)
	}
}

func TestNoDataYet(t *testing.T) {
	mt := httptest.NewServer(testBackend())
	defer mt.Close()
	app := testServer(t, mt.URL, time.Second, false)

	wantError(t, do(t, "GET", app.URL+"/api/guide?from=2026-12-25T16:00:00Z&to=2026-12-25T17:00:00Z"), 503, "not loaded")
	wantError(t, do(t, "GET", app.URL+"/api/upcoming"), 503, "not loaded")
}

func TestBackendUnreachable(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	app := testServer(t, "http://"+addr, time.Second, false)

	r := do(t, "GET", app.URL+"/api/programmes/1001/2026-12-25T16:00:00Z")
	wantError(t, r, 502, "unreachable")
	if strings.Contains(string(r.body), addr) {
		t.Errorf("the backend's address is in the reply %s", r.body)
	}
}

func TestBackendTooSlow(t *testing.T) {
	backend := testBackend()
	backend.delay = 2 * time.Second
	mt := httptest.NewServer(backend)
	defer mt.Close()
	app := testServer(t, mt.URL, 50*time.Millisecond, false)

	begin := time.Now()
	wantError(t, do(t, "GET", app.URL+"/api/programmes/1001/2026-12-25T16:00:00Z"), 504, "in time")
	if d := time.Since(begin); d > time.Second {
		t.Errorf("request took %v", d)
	}
}

func TestGzip(t *testing.T) {
	mt := httptest.NewServer(testBackend())
	defer mt.Close()
	app := testServer(t, mt.URL, time.Second, true)

	req, _ := http.NewRequest("GET", app.URL+"/api/guide?from=2026-12-25T00:00:00Z&to=2026-12-26T00:00:00Z", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("response is not gzipped: %v", resp.Header)
	}
	zr, err := gzip.NewReader(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var g guide.GuideReply
	if err := json.NewDecoder(zr).Decode(&g); err != nil {
		t.Fatal(err)
	}
	if len(g.Channels) != 2 {
		t.Errorf("unexpected guide %+v", g)
	}
}

func TestErrorCodes(t *testing.T) {
	for _, tt := range []struct {
		err    error
		status int
		code   guide.ErrorCode
	}{
		{&mythtv.Error{Kind: mythtv.ErrUnreachable}, 502, guide.ErrorUnreachable},
		{&mythtv.Error{Kind: mythtv.ErrTimeout}, 504, guide.ErrorTimeout},
		{&mythtv.Error{Kind: mythtv.ErrBackend}, 502, guide.ErrorBackend},
		{&mythtv.Error{Kind: mythtv.ErrLogin}, 502, guide.ErrorBackendLogin},
		{&mythtv.Error{Kind: mythtv.ErrNotFound}, 404, guide.ErrorNotFound},
		{&guide.InvalidOption{Option: guide.OptionGroup}, 400, guide.ErrorInvalidOption},
		{guide.InvalidRule("too short"), 400, guide.ErrorInvalidRule},
		{&guide.NotAllowed{Code: guide.ErrorHasRule, Reason: "has a rule"}, 409, guide.ErrorHasRule},
		{guide.ErrNotLoaded, 503, guide.ErrorNotLoaded},
		{errors.New("other"), 500, guide.ErrorInternal},
	} {
		e := toAPIError(tt.err)
		if e.status != tt.status || e.code != tt.code {
			t.Errorf("%v: got %d %q, want %d %q", tt.err, e.status, e.code, tt.status, tt.code)
		}
	}
}
