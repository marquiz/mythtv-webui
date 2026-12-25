package mythtv

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func helsinki(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func at(t *testing.T, loc *time.Location, s string) time.Time {
	t.Helper()
	v, err := time.ParseInLocation("2006-01-02T15:04", s, loc)
	if err != nil {
		t.Fatal(err)
	}
	return v.UTC()
}

// writeFixtures writes guide files (by day) and an upcoming list into dir.
func writeFixtures(t *testing.T, dir string, days map[string][]Channel, upcoming []Program) {
	t.Helper()
	for day, chans := range days {
		var r programGuideReply
		r.ProgramGuide.Channels = chans
		writeJSONFile(t, filepath.Join(dir, "guide-"+day+".json"), r)
	}
	var l programListReply
	l.ProgramList.Programs = upcoming
	writeJSONFile(t, filepath.Join(dir, upcomingFile), l)
}

func writeJSONFile(t *testing.T, name string, v any) {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func replayFixtures(t *testing.T, loc *time.Location) string {
	t.Helper()
	dir := t.TempDir()
	// Crosses midnight, so it is saved in both days.
	night := Program{StartTime: at(t, loc, "2026-12-26T23:30"), EndTime: at(t, loc, "2026-12-27T00:30"), Title: "Night"}
	evening := Program{StartTime: at(t, loc, "2026-12-26T18:00"), EndTime: at(t, loc, "2026-12-26T19:00"), Title: "Evening",
		Description: "Description", Recording: &Recording{Status: StatusWillRecord, RecordID: 5, RecType: RecTypeSingle,
			StartTs: at(t, loc, "2026-12-26T18:00"), EndTs: at(t, loc, "2026-12-26T19:00")}}
	morning := Program{StartTime: at(t, loc, "2026-12-27T08:00"), EndTime: at(t, loc, "2026-12-27T09:00"), Title: "Morning"}
	writeFixtures(t, dir, map[string][]Channel{
		"2026-12-26": {{ChanID: 1, ChanNum: "1", Visible: true, Programs: []Program{evening, night}},
			{ChanID: 2, ChanNum: "2", Visible: true}},
		"2026-12-27": {{ChanID: 1, ChanNum: "1", Visible: true, Programs: []Program{night, morning}},
			{ChanID: 2, ChanNum: "2", Visible: true}},
	}, []Program{{StartTime: evening.StartTime, EndTime: evening.EndTime, Title: "Evening",
		Channel: &Channel{ChanID: 1}, Recording: evening.Recording}})
	return dir
}

func titles(chans []Channel) []string {
	var out []string
	for _, c := range chans {
		for _, p := range c.Programs {
			out = append(out, p.Title)
		}
	}
	return out
}

func TestReplayShift(t *testing.T) {
	loc := helsinki(t)
	dir := replayFixtures(t, loc)
	now := at(t, loc, "2027-01-10T12:00")
	r, err := NewReplay(dir, loc, true, now)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	// The first saved day (2026-12-26) is today; 18:00 stays 18:00.
	chans, err := r.ProgramGuide(ctx, at(t, loc, "2027-01-10T17:30"), at(t, loc, "2027-01-10T18:30"))
	if err != nil {
		t.Fatal(err)
	}
	if got := titles(chans); len(got) != 1 || got[0] != "Evening" {
		t.Fatalf("got %v, want [Evening]", got)
	}
	p := chans[0].Programs[0]
	if !p.StartTime.Equal(at(t, loc, "2027-01-10T18:00")) || !p.EndTime.Equal(at(t, loc, "2027-01-10T19:00")) {
		t.Errorf("evening at %v-%v", p.StartTime.In(loc), p.EndTime.In(loc))
	}
	if !p.Recording.StartTs.Equal(p.StartTime) {
		t.Errorf("recording times not shifted: %+v", p.Recording)
	}

	// The upcoming list moves too.
	up, _ := r.UpcomingList(ctx)
	if len(up) != 1 || !up[0].StartTime.Equal(at(t, loc, "2027-01-10T18:00")) ||
		!up[0].Recording.EndTs.Equal(at(t, loc, "2027-01-10T19:00")) {
		t.Errorf("unexpected upcoming %+v", up)
	}

	// Details by the shifted start.
	d, err := r.ProgramDetails(ctx, 1, at(t, loc, "2027-01-10T18:00"))
	if err != nil || d.Description != "Description" || d.Channel == nil || d.Channel.ChanID != 1 {
		t.Errorf("details: %+v, %v", d, err)
	}
	if _, err := r.ProgramDetails(ctx, 1, at(t, loc, "2026-12-26T18:00")); err == nil {
		t.Error("details found at the unshifted time")
	} else if kind, _ := KindOf(err); kind != ErrNotFound {
		t.Errorf("got %v, want not found", err)
	}
}

func TestReplayRanges(t *testing.T) {
	loc := helsinki(t)
	r, err := NewReplay(replayFixtures(t, loc), loc, false, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	tests := []struct {
		from, to string
		want     []string
	}{
		{"2026-12-26T00:00", "2026-12-28T00:00", []string{"Evening", "Night", "Morning"}},
		{"2026-12-27T00:00", "2026-12-27T00:10", []string{"Night"}},
		{"2026-12-26T18:30", "2026-12-27T08:00", []string{"Evening", "Night"}},
		{"2026-12-27T09:00", "2026-12-30T00:00", nil},
		{"2026-01-01T00:00", "2026-01-02T00:00", nil},
	}
	for _, tt := range tests {
		chans, err := r.ProgramGuide(ctx, at(t, loc, tt.from), at(t, loc, tt.to))
		if err != nil {
			t.Fatal(err)
		}
		got := titles(chans)
		if strings.Join(got, ",") != strings.Join(tt.want, ",") {
			t.Errorf("%s-%s: got %v, want %v", tt.from, tt.to, got, tt.want)
		}
		// Outside the data, the channels are still listed.
		if len(chans) != 2 {
			t.Errorf("%s-%s: got %d channels, want 2", tt.from, tt.to, len(chans))
		}
	}
}

func TestReplayShiftAcrossDST(t *testing.T) {
	loc := helsinki(t)
	dir := t.TempDir()
	// Saved in summer time (UTC+3); replayed in winter time (UTC+2).
	p := Program{StartTime: at(t, loc, "2026-10-20T21:00"), EndTime: at(t, loc, "2026-10-20T22:00"), Title: "Summer"}
	writeFixtures(t, dir, map[string][]Channel{
		"2026-10-20": {{ChanID: 1, Visible: true, Programs: []Program{p}}},
	}, nil)

	r, err := NewReplay(dir, loc, true, at(t, loc, "2026-11-02T08:00"))
	if err != nil {
		t.Fatal(err)
	}
	chans, _ := r.ProgramGuide(context.Background(), at(t, loc, "2026-11-02T00:00"), at(t, loc, "2026-11-03T00:00"))
	got := chans[0].Programs
	if len(got) != 1 {
		t.Fatalf("got %d programmes, want 1", len(got))
	}
	if s := got[0].StartTime.In(loc).Format("2006-01-02 15:04 -07"); s != "2026-11-02 21:00 +02" {
		t.Errorf("shifted start is %s, want 2026-11-02 21:00 +02", s)
	}
	if d := got[0].EndTime.Sub(got[0].StartTime); d != time.Hour {
		t.Errorf("duration changed to %v", d)
	}
}

func TestReplayShiftOff(t *testing.T) {
	loc := helsinki(t)
	r, err := NewReplay(replayFixtures(t, loc), loc, false, at(t, loc, "2027-01-10T12:00"))
	if err != nil {
		t.Fatal(err)
	}
	chans, _ := r.ProgramGuide(context.Background(), at(t, loc, "2026-12-26T18:00"), at(t, loc, "2026-12-26T18:30"))
	if got := titles(chans); len(got) != 1 || got[0] != "Evening" {
		t.Errorf("got %v, want [Evening] at its saved time", got)
	}
}

func TestReplayNoFixtures(t *testing.T) {
	if _, err := NewReplay(t.TempDir(), time.UTC, true, time.Now()); err == nil {
		t.Error("NewReplay succeeded without fixtures")
	}
}

func TestCapture(t *testing.T) {
	loc := helsinki(t)
	var mu sync.Mutex
	var reqs []string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reqs = append(reqs, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		mu.Unlock()
		q := r.URL.Query()
		switch r.URL.Path {
		case "/Guide/GetProgramGuide":
			start, _ := time.Parse(time.RFC3339, q.Get("StartTime"))
			var reply programGuideReply
			ch := Channel{ChanID: 1, Visible: true}
			// Two days of data.
			if start.Before(at(t, loc, "2026-12-27T00:00")) {
				ch.Programs = []Program{{StartTime: start, EndTime: start.Add(time.Hour), Title: "X"}}
			}
			reply.ProgramGuide.Channels = []Channel{ch}
			json.NewEncoder(w).Encode(reply)
		case "/Dvr/GetUpcomingList":
			w.Write([]byte(`{"ProgramList": {"Programs": []}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer backend.Close()

	c, err := NewClient(backend.URL, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := Capture(context.Background(), c, dir, loc, at(t, loc, "2026-12-25T12:00")); err != nil {
		t.Fatal(err)
	}

	files, _ := filepath.Glob(filepath.Join(dir, "*"))
	var names []string
	for _, f := range files {
		names = append(names, filepath.Base(f))
	}
	want := "guide-2026-12-25.json,guide-2026-12-26.json,upcoming.json"
	if strings.Join(names, ",") != want {
		t.Errorf("got files %v, want %s", names, want)
	}
	for _, r := range reqs {
		if !strings.HasPrefix(r, "GET /Guide/GetProgramGuide?") && !strings.HasPrefix(r, "GET /Dvr/GetUpcomingList?") {
			t.Errorf("unexpected request %s", r)
		}
		if strings.Contains(r, "GetProgramGuide") && !strings.Contains(r, "Details=true") {
			t.Errorf("guide captured without details: %s", r)
		}
	}

	// The capture replays.
	r, err := NewReplay(dir, loc, false, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	chans, _ := r.ProgramGuide(context.Background(), at(t, loc, "2026-12-25T00:00"), at(t, loc, "2026-12-27T00:00"))
	if got := titles(chans); len(got) != 2 {
		t.Errorf("replayed %v, want 2 programmes", got)
	}
}
