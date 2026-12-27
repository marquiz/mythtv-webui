package guide

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

// ErrNotLoaded is returned while no data has been loaded yet.
var ErrNotLoaded = errors.New("guide data not loaded yet")

// maxDays limits how many days ahead the guide data is fetched.
const maxDays = 21

// SnapshotConfig configures a Snapshot.
type SnapshotConfig struct {
	// GuideInterval and ScheduleInterval are the refresh intervals.
	GuideInterval    time.Duration
	ScheduleInterval time.Duration
	// Retry is the delay before retrying a failed refresh.
	Retry time.Duration
	// Location defines local days. Defaults to time.Local.
	Location *time.Location
	// Now returns the current time. Defaults to time.Now.
	Now func() time.Time
}

// key identifies a programme, as in MythTV.
type key struct {
	channelID int
	start     int64 // Unix seconds
}

func newKey(channelID int, start time.Time) key {
	return key{channelID: channelID, start: start.Unix()}
}

func keyOf(p Programme) key {
	return newKey(p.ChannelID, p.Start)
}

// guideData is the guide from MythTV, without the schedule joined in.
type guideData struct {
	channels []Channel
	// callSigns are MythTV's identifiers of the channels, by channel ID.
	callSigns map[int]string
	// programmes holds each channel's programmes sorted by start time.
	programmes map[int][]Programme
	dataEnd    time.Time
}

// schedule is the scheduler's list, for programmes that have not ended.
type schedule struct {
	byKey map[key]Programme
	list  []Programme // sorted by start time
}

// Snapshot keeps the guide data and the schedule in memory and joins them.
type Snapshot struct {
	reader   mythtv.Reader
	loc      *time.Location
	now      func() time.Time
	guide    *cached[guideData]
	schedule *cached[schedule]
}

// NewSnapshot returns a snapshot reading from r. Call Run to load it.
func NewSnapshot(r mythtv.Reader, cfg SnapshotConfig) *Snapshot {
	s := &Snapshot{reader: r, loc: cfg.Location, now: cfg.Now}
	if s.loc == nil {
		s.loc = time.Local
	}
	if s.now == nil {
		s.now = time.Now
	}
	s.guide = &cached[guideData]{
		name: "guide", load: s.loadGuide, now: s.now,
		interval: cfg.GuideInterval, retry: cfg.Retry,
	}
	s.schedule = &cached[schedule]{
		name: "schedule", load: s.loadSchedule, now: s.now,
		interval: cfg.ScheduleInterval, retry: cfg.Retry,
	}
	return s
}

// Run loads and refreshes the snapshot until ctx is cancelled. Today's
// guide is loaded first so the guide is usable quickly.
func (s *Snapshot) Run(ctx context.Context) {
	go s.schedule.run(ctx)
	s.guide.refresh(ctx, s.loadToday)
	s.guide.run(ctx)
}

// dayStart returns the start of the local day containing t.
func (s *Snapshot) dayStart(t time.Time) time.Time {
	t = t.In(s.loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, s.loc)
}

// nextDay returns the start of the local day after the one starting at d.
// Local days are 23 or 25 hours long on DST changes.
func (s *Snapshot) nextDay(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day()+1, 0, 0, 0, 0, s.loc)
}

func (s *Snapshot) loadToday(ctx context.Context) (guideData, error) {
	today := s.dayStart(s.now())
	data := guideData{programmes: map[int][]Programme{}}
	if _, err := s.addDay(ctx, &data, today); err != nil {
		return guideData{}, err
	}
	return data, nil
}

// loadGuide loads the guide one day at a time, today first, from the start
// of yesterday to the end of the guide data.
func (s *Snapshot) loadGuide(ctx context.Context) (guideData, error) {
	today := s.dayStart(s.now())
	yesterday := time.Date(today.Year(), today.Month(), today.Day()-1, 0, 0, 0, 0, s.loc)
	data := guideData{programmes: map[int][]Programme{}}

	if _, err := s.addDay(ctx, &data, today); err != nil {
		return guideData{}, err
	}
	if _, err := s.addDay(ctx, &data, yesterday); err != nil {
		return guideData{}, err
	}
	day := s.nextDay(today)
	for range maxDays {
		n, err := s.addDay(ctx, &data, day)
		if err != nil {
			return guideData{}, err
		}
		if n == 0 {
			break
		}
		day = s.nextDay(day)
	}
	return data, nil
}

// addDay adds one local day of guide data, skipping programmes already
// added from the previous day. It returns the number of programmes in it.
func (s *Snapshot) addDay(ctx context.Context, data *guideData, day time.Time) (int, error) {
	chans, err := s.reader.ProgramGuide(ctx, day, s.nextDay(day))
	if err != nil {
		return 0, err
	}
	if data.channels == nil {
		data.channels = channelsFrom(chans)
		data.callSigns = map[int]string{}
		for _, c := range chans {
			data.callSigns[c.ChanID] = c.CallSign
		}
	}
	count := 0
	for _, c := range chans {
		if !c.Visible {
			continue
		}
		existing := map[int64]bool{}
		for _, p := range data.programmes[c.ChanID] {
			existing[p.Start.Unix()] = true
		}
		for _, mp := range c.Programs {
			count++
			p := programmeFrom(c.ChanID, mp)
			if existing[p.Start.Unix()] {
				continue
			}
			data.programmes[c.ChanID] = append(data.programmes[c.ChanID], p)
			if p.End.After(data.dataEnd) {
				data.dataEnd = p.End
			}
		}
	}
	for _, progs := range data.programmes {
		slices.SortFunc(progs, func(a, b Programme) int { return a.Start.Compare(b.Start) })
	}
	return count, nil
}

func (s *Snapshot) loadSchedule(ctx context.Context) (schedule, error) {
	progs, err := s.reader.UpcomingList(ctx)
	if err != nil {
		return schedule{}, err
	}
	return scheduleFrom(progs), nil
}

// scheduleFrom indexes the scheduler's list by programme.
func scheduleFrom(progs []mythtv.Program) schedule {
	sch := schedule{byKey: map[key]Programme{}}
	for _, mp := range progs {
		p := listedProgrammeFrom(mp)
		sch.byKey[keyOf(p)] = p
		sch.list = append(sch.list, p)
	}
	slices.SortStableFunc(sch.list, func(a, b Programme) int {
		return cmp.Or(a.Start.Compare(b.Start), a.ChannelID-b.ChannelID)
	})
	return sch
}

// join sets the status of a programme that has not ended from the schedule.
// An ended programme keeps the status from the guide data, as the schedule
// no longer lists it.
func join(p Programme, sch schedule, now time.Time) Programme {
	if !p.End.After(now) {
		return p
	}
	if sp, ok := sch.byKey[keyOf(p)]; ok {
		p.Status = sp.Status
		p.RuleID = sp.RuleID
	} else {
		p.Status = StatusNone
		p.RuleID = 0
	}
	return p
}

// freshness combines the freshness of the guide data and the schedule.
func freshness(a, b Freshness) Freshness {
	f := Freshness{UpdatedAt: a.UpdatedAt, Stale: a.Stale || b.Stale}
	if b.UpdatedAt.Before(f.UpdatedAt) {
		f.UpdatedAt = b.UpdatedAt
	}
	return f
}

// Guide returns the channels and every programme overlapping [from, to).
func (s *Snapshot) Guide(from, to time.Time) (GuideReply, error) {
	data, gf, ok := s.guide.get()
	if !ok {
		return GuideReply{}, s.guide.notLoaded()
	}
	sch, sf, schOK := s.schedule.get()
	now := s.now()

	reply := GuideReply{
		Channels:   data.channels,
		Programmes: []Programme{},
		Freshness:  gf,
		DataEnd:    data.dataEnd,
	}
	if schOK {
		reply.Freshness = freshness(gf, sf)
	} else {
		// Without a schedule the guide's own statuses are the best known.
		reply.Stale = true
	}
	for _, c := range data.channels {
		progs := data.programmes[c.ID]
		// First programme that ends after from.
		i, _ := slices.BinarySearchFunc(progs, from, func(p Programme, t time.Time) int {
			if p.End.After(t) {
				return 1
			}
			return -1
		})
		for ; i < len(progs) && progs[i].Start.Before(to); i++ {
			p := progs[i]
			if schOK {
				p = join(p, sch, now)
			}
			reply.Programmes = append(reply.Programmes, p)
		}
	}
	return reply, nil
}

// Upcoming returns the upcoming and in-progress recordings, and conflicts.
func (s *Snapshot) Upcoming() (UpcomingReply, error) {
	sch, f, ok := s.schedule.get()
	if !ok {
		return UpcomingReply{}, s.schedule.notLoaded()
	}
	now := s.now()
	reply := UpcomingReply{Recordings: []Programme{}, Conflicts: []Programme{}, Freshness: f}
	for _, p := range sch.list {
		if !p.End.After(now) {
			continue
		}
		switch p.Status {
		case StatusWillRecord, StatusRecording:
			reply.Recordings = append(reply.Recordings, p)
		case StatusConflict:
			reply.Conflicts = append(reply.Conflicts, p)
		}
	}
	return reply, nil
}

// find returns a programme with its current status, from the guide data or,
// if not there, from the schedule.
func (s *Snapshot) find(channelID int, start time.Time) (Programme, bool) {
	data, _, _ := s.guide.get()
	sch, _, _ := s.schedule.get()
	for _, p := range data.programmes[channelID] {
		if p.Start.Equal(start) {
			return join(p, sch, s.now()), true
		}
	}
	p, ok := sch.byKey[newKey(channelID, start)]
	return p, ok
}

// hasEnded tells whether a known programme has ended.
func (s *Snapshot) hasEnded(channelID int, start time.Time) bool {
	p, ok := s.find(channelID, start)
	return ok && !p.End.After(s.now())
}

// upcomingCount returns the number of upcoming recordings of a rule.
func (s *Snapshot) upcomingCount(ruleID int) int {
	sch, _, _ := s.schedule.get()
	count := 0
	for _, p := range sch.list {
		if p.RuleID == ruleID && p.Status == StatusWillRecord && p.End.After(s.now()) {
			count++
		}
	}
	return count
}

// matchCount returns the number of programmes that a rule applies to and
// that have not ended, whether they will be recorded or not.
func (s *Snapshot) matchCount(ruleID int) int {
	sch, _, _ := s.schedule.get()
	count := 0
	for _, p := range sch.list {
		if p.RuleID == ruleID && p.End.After(s.now()) {
			count++
		}
	}
	return count
}

// callSign returns the call sign of a visible channel.
func (s *Snapshot) callSign(channelID int) (string, bool) {
	data, _, _ := s.guide.get()
	callSign, ok := data.callSigns[channelID]
	return callSign, ok && callSign != ""
}

// refreshSchedule reloads the schedule now, after a write.
func (s *Snapshot) refreshSchedule(ctx context.Context) error {
	return s.schedule.refresh(ctx, s.schedule.load)
}

// Details fetches the full details of a programme from MythTV.
func (s *Snapshot) Details(ctx context.Context, channelID int, start time.Time) (Details, error) {
	p, err := s.reader.ProgramDetails(ctx, channelID, start)
	if err != nil {
		return Details{}, err
	}
	return detailsFrom(p), nil
}
