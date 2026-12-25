package guide

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

// fakeReader serves programmes from memory and counts guide requests.
type fakeReader struct {
	mu       sync.Mutex
	channels []mythtv.Channel
	upcoming []mythtv.Program
	err      error
	ranges   [][2]time.Time
}

func (f *fakeReader) ProgramGuide(_ context.Context, start, end time.Time) ([]mythtv.Channel, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	f.ranges = append(f.ranges, [2]time.Time{start, end})
	var out []mythtv.Channel
	for _, c := range f.channels {
		oc := c
		oc.Programs = nil
		for _, p := range c.Programs {
			if p.StartTime.Before(end) && p.EndTime.After(start) {
				oc.Programs = append(oc.Programs, p)
			}
		}
		out = append(out, oc)
	}
	return out, nil
}

func (f *fakeReader) ProgramDetails(_ context.Context, chanID int, start time.Time) (mythtv.Program, error) {
	return mythtv.Program{}, errors.New("not implemented")
}

func (f *fakeReader) UpcomingList(context.Context) ([]mythtv.Program, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	return f.upcoming, nil
}

func (f *fakeReader) setErr(err error) {
	f.mu.Lock()
	f.err = err
	f.mu.Unlock()
}

var helsinki = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		panic(err)
	}
	return loc
}()

func local(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.ParseInLocation("2006-01-02T15:04", s, helsinki)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func prog(start, end time.Time, title string, rec *mythtv.Recording) mythtv.Program {
	return mythtv.Program{StartTime: start.UTC(), EndTime: end.UTC(), Title: title, Recording: rec}
}

func listed(chanID int, p mythtv.Program) mythtv.Program {
	p.Channel = &mythtv.Channel{ChanID: chanID}
	return p
}

func newTestSnapshot(r mythtv.Reader, now time.Time) *Snapshot {
	return NewSnapshot(r, SnapshotConfig{
		GuideInterval: time.Hour, ScheduleInterval: time.Hour, Retry: time.Hour,
		Location: helsinki,
		Now:      func() time.Time { return now },
	})
}

func load(t *testing.T, s *Snapshot) {
	t.Helper()
	ctx := context.Background()
	if err := s.guide.refresh(ctx, s.guide.load); err != nil {
		t.Fatal(err)
	}
	if err := s.schedule.refresh(ctx, s.schedule.load); err != nil {
		t.Fatal(err)
	}
}

func findProgramme(t *testing.T, r GuideReply, chanID int, title string) Programme {
	t.Helper()
	for _, p := range r.Programmes {
		if p.ChannelID == chanID && p.Title == title {
			return p
		}
	}
	t.Fatalf("programme %q on %d not found in %+v", title, chanID, r.Programmes)
	return Programme{}
}

func TestSnapshotStatusJoin(t *testing.T) {
	now := local(t, "2026-12-25T18:05")
	willRecord := &mythtv.Recording{Status: mythtv.StatusWillRecord}

	ended := prog(local(t, "2026-12-25T17:00"), local(t, "2026-12-25T18:00"), "Ended", willRecord)
	onNow := prog(local(t, "2026-12-25T18:00"), local(t, "2026-12-25T18:30"), "Uutiset", nil)
	skipped := prog(local(t, "2026-12-25T18:30"), local(t, "2026-12-25T19:00"), "Skipped", willRecord)
	conflict := prog(local(t, "2026-12-25T19:00"), local(t, "2026-12-25T20:00"), "Conflict", nil)
	removed := prog(local(t, "2026-12-25T20:00"), local(t, "2026-12-25T21:00"), "Removed", willRecord)

	r := &fakeReader{
		channels: []mythtv.Channel{{
			ChanID: 1, ChanNum: "1", ChannelName: "One", Visible: true,
			Programs: []mythtv.Program{ended, onNow, skipped, conflict, removed},
		}},
		upcoming: []mythtv.Program{
			listed(1, prog(onNow.StartTime, onNow.EndTime, "Uutiset",
				&mythtv.Recording{Status: mythtv.StatusRecording, RecordID: 5})),
			listed(1, prog(skipped.StartTime, skipped.EndTime, "Skipped",
				&mythtv.Recording{Status: mythtv.StatusDontRecord, RecordID: 6})),
			listed(1, prog(conflict.StartTime, conflict.EndTime, "Conflict",
				&mythtv.Recording{Status: mythtv.StatusConflict, RecordID: 7})),
		},
	}
	s := newTestSnapshot(r, now)
	load(t, s)

	reply, err := s.Guide(local(t, "2026-12-25T00:00"), local(t, "2026-12-26T00:00"))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		title  string
		status Status
		ruleID int
	}{
		{"Ended", StatusWillRecord, 0}, // keeps the guide's status
		{"Uutiset", StatusRecording, 5},
		{"Skipped", StatusSkipped, 6},
		{"Conflict", StatusConflict, 7},
		{"Removed", StatusNone, 0}, // rule removed: not in the schedule
	}
	for _, tt := range tests {
		p := findProgramme(t, reply, 1, tt.title)
		if p.Status != tt.status || p.RuleID != tt.ruleID {
			t.Errorf("%s: got status %q rule %d, want %q rule %d", tt.title, p.Status, p.RuleID, tt.status, tt.ruleID)
		}
	}
	if reply.Stale {
		t.Error("fresh data is marked stale")
	}
	if !reply.UpdatedAt.Equal(now) {
		t.Errorf("updatedAt = %v, want %v", reply.UpdatedAt, now)
	}
}

func TestSnapshotGuideRange(t *testing.T) {
	now := local(t, "2026-12-25T12:00")
	a := prog(local(t, "2026-12-25T10:00"), local(t, "2026-12-25T11:00"), "A", nil)
	b := prog(local(t, "2026-12-25T11:00"), local(t, "2026-12-25T12:00"), "B", nil)
	c := prog(local(t, "2026-12-25T12:00"), local(t, "2026-12-25T13:00"), "C", nil)
	r := &fakeReader{channels: []mythtv.Channel{
		{ChanID: 2, ChanNum: "2", Visible: true, Programs: []mythtv.Program{a, b, c}},
		{ChanID: 1, ChanNum: "1", Visible: true},
		{ChanID: 3, ChanNum: "3", Visible: false, Programs: []mythtv.Program{a}},
	}}
	s := newTestSnapshot(r, now)
	load(t, s)

	reply, err := s.Guide(local(t, "2026-12-25T10:30"), local(t, "2026-12-25T12:00"))
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.Channels) != 2 || reply.Channels[0].ID != 1 || reply.Channels[1].ID != 2 {
		t.Errorf("unexpected channels: %+v", reply.Channels)
	}
	var titles []string
	for _, p := range reply.Programmes {
		titles = append(titles, p.Title)
	}
	if len(titles) != 2 || titles[0] != "A" || titles[1] != "B" {
		t.Errorf("got %v, want [A B]", titles)
	}

	// Outside the data: channels without programmes.
	reply, err = s.Guide(local(t, "2027-01-25T10:00"), local(t, "2027-01-25T12:00"))
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.Channels) != 2 || len(reply.Programmes) != 0 {
		t.Errorf("unexpected reply outside data: %+v", reply)
	}
	if !reply.DataEnd.Equal(c.EndTime) {
		t.Errorf("dataEnd = %v, want %v", reply.DataEnd, c.EndTime)
	}
}

func TestSnapshotLoadsDays(t *testing.T) {
	now := local(t, "2026-12-25T12:00")
	// Crosses midnight between yesterday and today.
	night := prog(local(t, "2026-12-24T23:30"), local(t, "2026-12-25T00:30"), "Night", nil)
	tomorrow := prog(local(t, "2026-12-26T20:00"), local(t, "2026-12-26T21:00"), "Tomorrow", nil)
	r := &fakeReader{channels: []mythtv.Channel{
		{ChanID: 1, ChanNum: "1", Visible: true, Programs: []mythtv.Program{night, tomorrow}},
	}}
	s := newTestSnapshot(r, now)
	load(t, s)

	// Today, yesterday, tomorrow, and the empty day after it.
	want := []string{"2026-12-25", "2026-12-24", "2026-12-26", "2026-12-27"}
	if len(r.ranges) != len(want) {
		t.Fatalf("got %d requests, want %d", len(r.ranges), len(want))
	}
	for i, rg := range r.ranges {
		if got := rg[0].In(helsinki).Format("2006-01-02"); got != want[i] {
			t.Errorf("request %d for %s, want %s", i, got, want[i])
		}
	}

	reply, err := s.Guide(local(t, "2026-12-24T00:00"), local(t, "2026-12-28T00:00"))
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.Programmes) != 2 {
		t.Errorf("got %d programmes, want 2 (deduplicated): %+v", len(reply.Programmes), reply.Programmes)
	}
}

func TestSnapshotDSTDays(t *testing.T) {
	s := newTestSnapshot(&fakeReader{}, time.Now())
	// DST ends in Helsinki on 2026-10-25: the day has 25 hours.
	d := s.dayStart(local(t, "2026-10-25T12:00"))
	if got := s.nextDay(d).Sub(d); got != 25*time.Hour {
		t.Errorf("DST-end day is %v long, want 25h", got)
	}
	// DST starts on 2026-03-29: 23 hours.
	d = s.dayStart(local(t, "2026-03-29T12:00"))
	if got := s.nextDay(d).Sub(d); got != 23*time.Hour {
		t.Errorf("DST-start day is %v long, want 23h", got)
	}
}

func TestSnapshotNotLoaded(t *testing.T) {
	s := newTestSnapshot(&fakeReader{}, time.Now())
	if _, err := s.Guide(time.Now(), time.Now().Add(time.Hour)); !errors.Is(err, ErrNotLoaded) {
		t.Errorf("Guide: got %v, want ErrNotLoaded", err)
	}
	if _, err := s.Upcoming(); !errors.Is(err, ErrNotLoaded) {
		t.Errorf("Upcoming: got %v, want ErrNotLoaded", err)
	}
}

func TestSnapshotFailAndRecover(t *testing.T) {
	now := local(t, "2026-12-25T12:00")
	r := &fakeReader{channels: []mythtv.Channel{{ChanID: 1, ChanNum: "1", Visible: true}}}
	clock := now
	s := NewSnapshot(r, SnapshotConfig{Location: helsinki, Now: func() time.Time { return clock }})
	load(t, s)
	ctx := context.Background()

	// MythTV goes away: the last data is served, marked stale.
	r.setErr(errors.New("connection refused"))
	clock = now.Add(10 * time.Minute)
	if err := s.guide.refresh(ctx, s.guide.load); err == nil {
		t.Fatal("refresh succeeded with a failing backend")
	}
	if err := s.schedule.refresh(ctx, s.schedule.load); err == nil {
		t.Fatal("refresh succeeded with a failing backend")
	}
	reply, err := s.Guide(now, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !reply.Stale || !reply.UpdatedAt.Equal(now) || len(reply.Channels) != 1 {
		t.Errorf("unexpected reply while failing: %+v", reply)
	}
	up, err := s.Upcoming()
	if err != nil || !up.Stale {
		t.Errorf("upcoming while failing: %+v, %v", up, err)
	}

	// It comes back.
	r.setErr(nil)
	load(t, s)
	reply, err = s.Guide(now, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if reply.Stale || !reply.UpdatedAt.Equal(clock) {
		t.Errorf("unexpected reply after recovery: %+v", reply)
	}
}

func TestSnapshotRunRetries(t *testing.T) {
	r := &fakeReader{err: errors.New("connection refused")}
	s := NewSnapshot(r, SnapshotConfig{
		GuideInterval: time.Hour, ScheduleInterval: time.Hour, Retry: 10 * time.Millisecond,
		Location: helsinki,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.Run(ctx)

	time.Sleep(30 * time.Millisecond)
	if _, err := s.Guide(time.Now(), time.Now()); !errors.Is(err, ErrNotLoaded) {
		t.Fatalf("got %v, want ErrNotLoaded", err)
	}
	r.setErr(nil)
	deadline := time.Now().Add(2 * time.Second)
	for {
		_, err := s.Guide(time.Now(), time.Now())
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("snapshot did not recover after the backend came back")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestSnapshotUpcoming(t *testing.T) {
	now := local(t, "2026-12-25T18:05")
	at := func(h string) time.Time { return local(t, "2026-12-25T"+h) }
	r := &fakeReader{upcoming: []mythtv.Program{
		listed(2, prog(at("20:00"), at("21:00"), "Later", &mythtv.Recording{Status: mythtv.StatusWillRecord})),
		listed(1, prog(at("18:00"), at("19:00"), "Now", &mythtv.Recording{Status: mythtv.StatusRecording})),
		listed(1, prog(at("19:00"), at("20:00"), "Conflict", &mythtv.Recording{Status: mythtv.StatusConflict})),
		listed(1, prog(at("21:00"), at("22:00"), "Skipped", &mythtv.Recording{Status: mythtv.StatusDontRecord})),
		listed(1, prog(at("17:00"), at("18:00"), "Ended", &mythtv.Recording{Status: mythtv.StatusWillRecord})),
	}}
	s := newTestSnapshot(r, now)
	load(t, s)

	up, err := s.Upcoming()
	if err != nil {
		t.Fatal(err)
	}
	if len(up.Recordings) != 2 || up.Recordings[0].Title != "Now" || up.Recordings[1].Title != "Later" {
		t.Errorf("unexpected recordings: %+v", up.Recordings)
	}
	if len(up.Conflicts) != 1 || up.Conflicts[0].Title != "Conflict" {
		t.Errorf("unexpected conflicts: %+v", up.Conflicts)
	}
}
