package mythtv

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// fileBackend serves testdata files by MythTV path and records requests.
func fileBackend(t *testing.T, files map[string]string) (*httptest.Server, *[]*http.Request) {
	t.Helper()
	var got []*http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r)
		name, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

func newTestClient(t *testing.T, url string, timeout time.Duration) *Client {
	t.Helper()
	c, err := NewClient(url, timeout)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestProgramGuide(t *testing.T) {
	srv, reqs := fileBackend(t, map[string]string{"/Guide/GetProgramGuide": "guide.json"})
	c := newTestClient(t, srv.URL, time.Second)

	start := mustTime(t, "2026-12-25T20:00:00Z")
	end := mustTime(t, "2026-12-25T21:00:00Z")
	chans, err := c.ProgramGuide(context.Background(), start, end)
	if err != nil {
		t.Fatal(err)
	}
	if len(chans) != 3 {
		t.Fatalf("got %d channels, want 3", len(chans))
	}
	ch := chans[0]
	if ch.ChanID != 1001 || ch.ChanNum != "1" || ch.ChannelName != "Aurora One" || !ch.Visible {
		t.Errorf("unexpected channel: %+v", ch)
	}
	if len(ch.Programs) != 3 {
		t.Fatalf("got %d programmes, want 3", len(ch.Programs))
	}
	p := ch.Programs[0]
	if p.Title != "Ten Miles of Snow (S)" || !p.StartTime.Equal(mustTime(t, "2026-12-25T18:35:00Z")) {
		t.Errorf("unexpected programme: %+v", p)
	}
	if p.Recording != nil {
		t.Errorf("unscheduled programme has a recording: %+v", p.Recording)
	}

	if len(*reqs) != 1 {
		t.Fatalf("got %d requests, want 1", len(*reqs))
	}
	r := (*reqs)[0]
	q := r.URL.Query()
	if r.Method != http.MethodGet || q.Get("StartTime") != "2026-12-25T20:00:00Z" ||
		q.Get("EndTime") != "2026-12-25T21:00:00Z" || q.Get("Details") != "false" {
		t.Errorf("unexpected request: %s %s", r.Method, r.URL)
	}
	if r.Header.Get("Accept") != "application/json" {
		t.Errorf("Accept header is %q", r.Header.Get("Accept"))
	}
}

func TestProgramDetails(t *testing.T) {
	srv, reqs := fileBackend(t, map[string]string{"/Guide/GetProgramDetails": "details.json"})
	c := newTestClient(t, srv.URL, time.Second)

	p, err := c.ProgramDetails(context.Background(), 1002, mustTime(t, "2026-12-26T16:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Winter Tales (S)" || p.Description == "" || p.Category != "Movie" {
		t.Errorf("unexpected programme: %+v", p)
	}
	if p.Recording == nil || p.Recording.RecordID != 9001 || p.Recording.RecType != RecTypeSingle ||
		p.Recording.Status != StatusWillRecord {
		t.Errorf("unexpected recording: %+v", p.Recording)
	}
	if p.Channel == nil || p.Channel.ChanID != 1002 {
		t.Errorf("unexpected channel: %+v", p.Channel)
	}
	q := (*reqs)[0].URL.Query()
	if q.Get("ChanId") != "1002" || q.Get("StartTime") != "2026-12-26T16:00:00Z" {
		t.Errorf("unexpected query: %v", q)
	}
}

func TestProgramDetailsNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"Program": {"StartTime": null, "EndTime": null, "Title": null, "Channel": {"ChanId": 0}}}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, time.Second)

	_, err := c.ProgramDetails(context.Background(), 1, mustTime(t, "2026-12-26T12:50:00Z"))
	if kind, ok := KindOf(err); !ok || kind != ErrNotFound {
		t.Errorf("got %v, want not found", err)
	}
}

func TestUpcomingList(t *testing.T) {
	srv, reqs := fileBackend(t, map[string]string{"/Dvr/GetUpcomingList": "upcoming.json"})
	c := newTestClient(t, srv.URL, time.Second)

	progs, err := c.UpcomingList(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(progs) != 1 || progs[0].Channel == nil || progs[0].Channel.ChanID != 1002 ||
		progs[0].Recording.Status != StatusWillRecord {
		t.Errorf("unexpected list: %+v", progs)
	}
	if q := (*reqs)[0].URL.Query(); q.Get("ShowAll") != "true" {
		t.Errorf("unexpected query: %v", q)
	}
}

func TestBackendError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`<!DOCTYPE html><HTML><HEAD><TITLE>StartTime is invalid</TITLE></HEAD></HTML>`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, time.Second)

	_, err := c.UpcomingList(context.Background())
	kind, ok := KindOf(err)
	if !ok || kind != ErrBackend {
		t.Fatalf("got %v, want backend error", err)
	}
	want := "mythtv: Dvr/GetUpcomingList: HTTP 400: StartTime is invalid"
	if err.Error() != want {
		t.Errorf("got %q, want %q", err.Error(), want)
	}
}

func TestInvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<xml/>`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, time.Second)

	_, err := c.UpcomingList(context.Background())
	if kind, ok := KindOf(err); !ok || kind != ErrBackend {
		t.Errorf("got %v, want backend error", err)
	}
}

func TestUnreachable(t *testing.T) {
	// Grab a free port and close it, so nothing listens there.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	c := newTestClient(t, "http://"+addr, time.Second)

	_, err = c.ProgramDetails(context.Background(), 1, time.Now())
	if kind, ok := KindOf(err); !ok || kind != ErrUnreachable {
		t.Errorf("got %v, want unreachable", err)
	}
}

func TestSlowBackend(t *testing.T) {
	aborted := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			close(aborted)
		case <-time.After(5 * time.Second):
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv.URL, 50*time.Millisecond)

	begin := time.Now()
	_, err := c.UpcomingList(context.Background())
	if kind, ok := KindOf(err); !ok || kind != ErrTimeout {
		t.Errorf("got %v, want timeout", err)
	}
	if d := time.Since(begin); d > time.Second {
		t.Errorf("call took %v, want about 50ms", d)
	}
	select {
	case <-aborted:
	case <-time.After(time.Second):
		t.Error("backend request was not aborted")
	}
}

func TestNewClientInvalidURL(t *testing.T) {
	for _, u := range []string{"", "mythtv:6544", "ftp://x", "http:mythtv", "ftp://guide:secret@x", "guide:secret@x",
		"http:guide:secret@x", "http://guide:secret/@x", "http://guide:secret%@x"} {
		_, err := NewClient(u, time.Second)
		if err == nil {
			t.Errorf("NewClient(%q) succeeded", u)
		} else if strings.Contains(err.Error(), "secret") {
			t.Errorf("NewClient(%q): the password is in the error %v", u, err)
		}
	}
}
