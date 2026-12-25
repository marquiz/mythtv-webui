package mythtv

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Replay serves saved MythTV replies (see Capture) with no backend. It
// implements Reader and never makes any request.
type Replay struct {
	channels []Channel // with all saved programmes, shifted
	upcoming []Program // shifted
}

// NewReplay loads the fixture set in dir. If shift is set, all times are
// moved by whole local days so that the first saved day becomes today,
// keeping local times of day. The shift is fixed when the set is loaded.
func NewReplay(dir string, loc *time.Location, shift bool, now time.Time) (*Replay, error) {
	files, err := filepath.Glob(filepath.Join(dir, guideFilePattern))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no %s files in %s", guideFilePattern, dir)
	}
	slices.Sort(files)

	days := 0
	if shift {
		first, err := time.ParseInLocation(guideFileFormat, filepath.Base(files[0]), loc)
		if err != nil {
			return nil, fmt.Errorf("%s: name is not %s", files[0], guideFileFormat)
		}
		days = daysBetween(first, now.In(loc))
	}
	sh := func(t time.Time) time.Time { return shiftDays(t, days, loc) }

	r := &Replay{}
	byID := map[int]int{} // channel ID -> index in r.channels
	seen := map[string]bool{}
	for _, f := range files {
		var reply programGuideReply
		if err := readJSON(f, &reply); err != nil {
			return nil, err
		}
		for _, ch := range reply.ProgramGuide.Channels {
			i, ok := byID[ch.ChanID]
			if !ok {
				i = len(r.channels)
				byID[ch.ChanID] = i
				c := ch
				c.Programs = nil
				r.channels = append(r.channels, c)
			}
			for _, p := range ch.Programs {
				// Programmes crossing midnight are saved in both days.
				k := fmt.Sprintf("%d@%d", ch.ChanID, p.StartTime.Unix())
				if seen[k] {
					continue
				}
				seen[k] = true
				r.channels[i].Programs = append(r.channels[i].Programs, shiftProgram(p, sh))
			}
		}
	}

	var list programListReply
	if err := readJSON(filepath.Join(dir, upcomingFile), &list); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, p := range list.ProgramList.Programs {
		r.upcoming = append(r.upcoming, shiftProgram(p, sh))
	}
	return r, nil
}

func readJSON(name string, v any) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// daysBetween returns the number of calendar days from a's date to b's.
func daysBetween(a, b time.Time) int {
	ad := time.Date(a.Year(), a.Month(), a.Day(), 12, 0, 0, 0, time.UTC)
	bd := time.Date(b.Year(), b.Month(), b.Day(), 12, 0, 0, 0, time.UTC)
	return int(bd.Sub(ad).Hours() / 24)
}

// shiftDays moves t by whole local days, keeping its local time of day.
func shiftDays(t time.Time, days int, loc *time.Location) time.Time {
	if days == 0 || t.IsZero() {
		return t
	}
	l := t.In(loc)
	return time.Date(l.Year(), l.Month(), l.Day()+days, l.Hour(), l.Minute(), l.Second(), 0, loc).UTC()
}

func shiftProgram(p Program, sh func(time.Time) time.Time) Program {
	p.StartTime = sh(p.StartTime)
	p.EndTime = sh(p.EndTime)
	if p.Recording != nil {
		rec := *p.Recording
		rec.StartTs = sh(rec.StartTs)
		rec.EndTs = sh(rec.EndTs)
		p.Recording = &rec
	}
	return p
}

func (r *Replay) ProgramGuide(_ context.Context, start, end time.Time) ([]Channel, error) {
	out := make([]Channel, 0, len(r.channels))
	for _, ch := range r.channels {
		c := ch
		c.Programs = []Program{}
		for _, p := range ch.Programs {
			if p.StartTime.Before(end) && p.EndTime.After(start) {
				c.Programs = append(c.Programs, p)
			}
		}
		out = append(out, c)
	}
	return out, nil
}

func (r *Replay) ProgramDetails(_ context.Context, chanID int, start time.Time) (Program, error) {
	for _, ch := range r.channels {
		if ch.ChanID != chanID {
			continue
		}
		for _, p := range ch.Programs {
			if p.StartTime.Equal(start) {
				c := ch
				c.Programs = nil
				p.Channel = &c
				return p, nil
			}
		}
	}
	return Program{}, &Error{Kind: ErrNotFound, Detail: "no such programme in the fixtures"}
}

func (r *Replay) UpcomingList(context.Context) ([]Program, error) {
	return r.upcoming, nil
}

// String describes the replay data, for logging.
func (r *Replay) String() string {
	n := 0
	for _, ch := range r.channels {
		n += len(ch.Programs)
	}
	return fmt.Sprintf("%d channels, %d programmes, %d upcoming", len(r.channels), n, len(r.upcoming))
}
