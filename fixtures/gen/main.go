// Command gen writes the fixture sets and the MythTV client test data. All of
// it is made up: fictional channels and programmes from a fixed random seed,
// so the output is the same on every run.
//
//	go run ./fixtures/gen
//
// synthetic: 22 channels on 25.-26.12.2026, with a programme being recorded
// at 18:05 on the first day and, on the second day, a conflict, a showing
// skipped from a Record All rule, a Record All rule and a Record Weekly rule.
// The e2e tests in web/e2e rely on its channel IDs, names and fixed
// programmes.
//
// dst-end: 2026-10-25, the day daylight saving time ends in Helsinki (the
// hour 03-04 repeats), to replay with REPLAY_SHIFT=false.
//
// internal/mythtv/testdata: single replies cut from the synthetic set.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Raw JSON objects, in the shape of the MythTV Services API replies.
type object = map[string]any

type channel struct {
	id      int
	num     string
	name    string
	genres  []genre
	visible bool
}

type genre int

const (
	news genre = iota
	series
	movie
	doc
	kids
	sport
	music
	info
)

type programme struct {
	start, end    time.Time
	title         string
	subtitle      string
	category      string
	description   string
	season        int
	episode       int
	totalEpisodes int
	repeat        bool
	rec           *recording
}

// recording is a status given to one programme, as in the upcoming list.
type recording struct {
	status     int
	statusName string
	recordID   int
	recType    int
}

// MythTV RecStatus and RecType values.
const (
	recStatusRecording   = -2
	recStatusWillRecord  = -1
	recStatusDontRecord  = 1
	recStatusConflicting = 7

	recTypeSingle     = 1
	recTypeAll        = 4
	recTypeWeekly     = 5
	recTypeDontRecord = 8
)

var helsinki = mustLocation("Europe/Helsinki")

func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		log.Fatal(err)
	}
	return loc
}

func utc(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		log.Fatal(err)
	}
	return t
}

// Channels in number order; a hidden one tests that invisible channels are
// left out.
var channels = []channel{
	{1001, "1", "Aurora One", []genre{news, series, doc, movie}, true},
	{1002, "2", "Aurora Two", []genre{series, movie, sport, kids}, true},
	{1003, "3", "Channel Three", []genre{series, news, movie}, true},
	{1004, "4", "Harbour TV", []genre{series, movie}, true},
	{1005, "5", "Culture & Arts", []genre{doc, music, movie}, true},
	{1006, "6", "Kids Plus", []genre{kids, series}, true},
	{1007, "7", "Sport Live", []genre{sport, news}, true},
	{1008, "8", "Movie House", []genre{movie}, true},
	{1009, "9", "Docu World", []genre{doc}, true},
	{1010, "10", "News 24", []genre{news}, true},
	{1011, "11", "Comedy Lane", []genre{series}, true},
	{1012, "12", "Nature HD", []genre{doc}, true},
	{1013, "13", "History Hub", []genre{doc, movie}, true},
	{1014, "14", "Music Box", []genre{music}, true},
	{1015, "15", "Travel Way", []genre{doc, series}, true},
	{1016, "16", "Food Table", []genre{series, doc}, true},
	{1017, "17", "Science Lab", []genre{doc}, true},
	{1018, "18", "Retro TV", []genre{series, movie}, true},
	{1019, "19", "Crime Desk", []genre{series}, true},
	{1020, "20", "Weather Channel", []genre{news}, true},
	{1021, "100", "Local Weather", []genre{info}, true},
	{1022, "3030", "Info Loop", []genre{info}, true},
	{1099, "99", "Hidden Test", []genre{info}, false},
}

// Fixed programmes the tests rely on; the rest of each channel is filled in
// around them.
var anchors = map[int][]programme{
	1001: {
		{start: utc("2026-12-25T16:00:00Z"), end: utc("2026-12-25T16:30:00Z"), title: "Evening News",
			category: "News", description: "The day's news and weather."},
		{start: utc("2026-12-26T17:45:00Z"), end: utc("2026-12-26T18:30:00Z"), title: "Granite Bay (12)",
			subtitle: "The Tide Turns", category: "Series", season: 2, episode: 5, totalEpisodes: 8,
			description: "A storm cuts the island off from the mainland.",
			rec:         &recording{recStatusDontRecord, "Don't Record", 9005, recTypeDontRecord}},
		{start: utc("2026-12-26T18:30:00Z"), end: utc("2026-12-26T18:45:00Z"), title: "Late News",
			category: "News", description: "The latest news.",
			rec: &recording{recStatusWillRecord, "Will Record", 9006, recTypeWeekly}},
	},
	1002: {
		{start: utc("2026-12-25T16:00:00Z"), end: utc("2026-12-25T17:20:00Z"), title: "The Snow Queen (7)",
			category: "Movie", description: "An animated fairy tale about a girl who travels north to save her friend.",
			rec: &recording{recStatusRecording, "Recording", 9007, recTypeSingle}},
		{start: utc("2026-12-26T16:00:00Z"), end: utc("2026-12-26T17:30:00Z"), title: "Winter Tales (S)",
			category: "Movie", description: "Three short stories of a snowy night.",
			rec: &recording{recStatusWillRecord, "Will Record", 9001, recTypeSingle}},
	},
	1003: {
		{start: utc("2026-12-26T17:40:00Z"), end: utc("2026-12-26T18:40:00Z"), title: "Sing Along",
			category: "Series", season: 4, episode: 11, description: "Masked singers take the stage.",
			rec: &recording{recStatusWillRecord, "Will Record", 9003, recTypeAll}},
	},
	1004: {
		{start: utc("2026-12-26T17:00:00Z"), end: utc("2026-12-26T18:45:00Z"), title: "Home for the Holidays (12)",
			category: "Movie", description: "A family comedy. One tuner, two recordings: this one conflicts.",
			rec: &recording{recStatusConflicting, "Conflicting", 9002, recTypeSingle}},
	},
	// Two adjacent 5-minute programmes, with a start off the minute.
	1005: {
		{start: utc("2026-12-25T15:50:05Z"), end: utc("2026-12-25T15:55:00Z"), title: "Short Film: Paper Boats",
			category: "Movie", description: "A five-minute animation."},
		{start: utc("2026-12-25T15:55:00Z"), end: utc("2026-12-25T16:00:00Z"), title: "Short Film: The Kite",
			category: "Movie", description: "Another five-minute animation."},
	},
}

var (
	// Programmes start before the first day and run past the last.
	dataStart = utc("2026-12-24T20:00:00Z")
	lastDay   = time.Date(2026, 12, 27, 0, 0, 0, 0, helsinki)
	days      = []string{"2026-12-25", "2026-12-26"}
)

type titlePool struct {
	category  string
	titles    []string
	durations []int // minutes
	ratings   []string
}

var pools = map[genre]titlePool{
	news: {"News", []string{"News", "Regional News", "Weather", "News in Brief", "Morning Report"},
		[]int{5, 10, 15, 30}, nil},
	series: {"Series", []string{"Pinewood Street", "The Ferry Crossing", "Northern Precinct", "The Quiet Archive",
		"Harbour Lights", "Two Rooms and a Garden", "The Lighthouse Keepers", "Doctor Lindqvist"},
		[]int{25, 30, 45, 50, 60}, []string{"", "", "(12)", "(16)"}},
	movie: {"Movie", []string{"The Last Lantern", "Midnight Orchard", "Paper Moons", "The Glass Valley",
		"Ten Miles of Snow", "Summer at the Lake House", "The Long Way North", "A Clock Without Hands"},
		[]int{85, 95, 105, 120}, []string{"(7)", "(12)", "(16)", "(S)"}},
	doc: {"Documentary", []string{"Life in the Fjords", "Secrets of the Bog", "Machines of the Deep",
		"The Salt Road", "Cities After Dark", "The Bee Keepers", "Ice and Fire"},
		[]int{30, 45, 50, 60}, nil},
	kids: {"Children", []string{"Little Fox Adventures", "Robot Garden", "Pip and the Paint Pots",
		"Story Time", "The Busy Tractor"}, []int{10, 15, 25}, []string{"(S)"}},
	sport: {"Sports", []string{"Ski Jumping World Cup", "Ice Hockey Tonight", "Football Weekly",
		"Biathlon Relay", "Sports News"}, []int{60, 90, 120}, nil},
	music: {"Music", []string{"Concert Hall", "Top Tracks", "Jazz Nights", "Choir of the Year"},
		[]int{30, 60, 90}, nil},
	info: {"Info", []string{"Info Loop", "Weather Radar", "Teletext Radio"}, []int{60, 120, 180}, nil},
}

var subtitles = []string{"Homecoming", "The Letter", "First Frost", "A Quiet Night", "The Visitor",
	"Old Friends", "Thin Ice", "The Key", "Lights Out", "Crossroads"}

var plots = []string{
	"Nothing goes to plan when an old friend arrives unannounced.",
	"A discovery in the attic changes everything.",
	"The town prepares for the first snow of the year.",
	"A wrong turn leads to an unexpected adventure.",
	"Secrets come out at a family dinner.",
	"A race against the clock before the ferry leaves.",
}

// generator fills channels with programmes from a fixed seed.
type generator struct {
	rnd      *rand.Rand
	episodes map[string]int
}

func (g *generator) pick(n int) int { return g.rnd.IntN(n) }

// next makes a programme of channel ch starting at start.
func (g *generator) next(ch channel, start time.Time) programme {
	pool := pools[ch.genres[g.pick(len(ch.genres))]]
	title := pool.titles[g.pick(len(pool.titles))]
	minutes := pool.durations[g.pick(len(pool.durations))]
	// Broadcast times are seldom round: sometimes add some seconds.
	seconds := 0
	if g.pick(5) == 0 {
		seconds = 5 + g.pick(50)
	}
	p := programme{
		start:    start,
		end:      start.Add(time.Duration(minutes)*time.Minute + time.Duration(seconds)*time.Second),
		title:    title,
		category: pool.category,
		repeat:   g.pick(3) == 0,
	}
	if len(pool.ratings) > 0 {
		if r := pool.ratings[g.pick(len(pool.ratings))]; r != "" {
			p.title += " " + r
		}
	}
	switch pool.category {
	case "Series":
		g.episodes[title]++
		p.season = 1 + len(title)%3
		p.episode = g.episodes[title]
		p.totalEpisodes = 12
		p.subtitle = subtitles[g.pick(len(subtitles))]
		p.description = plots[g.pick(len(plots))]
	case "Movie":
		p.description = fmt.Sprintf("%s (Fictional %d)", plots[g.pick(len(plots))], 1970+g.pick(55))
	case "Documentary":
		p.description = fmt.Sprintf("Part %d of a documentary series.", 1+g.pick(6))
	case "News", "Info":
		p.description = ""
	default:
		p.description = fmt.Sprintf("%s for the whole family.", title)
	}
	return p
}

// fill adds programmes from from up to to; the last one ends at to.
func (g *generator) fill(ch channel, from, to time.Time) []programme {
	var out []programme
	for from.Before(to) {
		p := g.next(ch, from)
		if to.Sub(p.end) < 15*time.Minute {
			p.end = to
		}
		out = append(out, p)
		from = p.end
	}
	return out
}

// schedule returns the programmes of a channel, from before the first day
// to the programme running at the end of the last day.
func (g *generator) schedule(ch channel) []programme {
	from := dataStart.Add(time.Duration(g.pick(90)) * time.Minute)
	var out []programme
	for _, a := range anchors[ch.id] {
		out = append(out, g.fill(ch, from, a.start)...)
		out = append(out, a)
		from = a.end
	}
	for from.Before(lastDay) || from.Equal(lastDay) {
		p := g.next(ch, from)
		out = append(out, p)
		from = p.end
	}
	return out
}

func main() {
	g := &generator{rnd: rand.New(rand.NewPCG(2026, 12)), episodes: map[string]int{}}
	progs := map[int][]programme{}
	for _, ch := range channels {
		progs[ch.id] = g.schedule(ch)
	}
	if err := writeSynthetic("fixtures/synthetic", progs); err != nil {
		log.Fatal(err)
	}
	if err := writeDSTEnd("fixtures/dst-end"); err != nil {
		log.Fatal(err)
	}
	if err := writeTestdata("internal/mythtv/testdata", progs); err != nil {
		log.Fatal(err)
	}
}

func writeJSON(name string, v any) error {
	data, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(name, append(data, '\n'), 0o644)
}

func timeString(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func channelObject(ch channel) object {
	return object{"ChanId": ch.id, "ChanNum": ch.num, "CallSign": ch.name, "ChannelName": ch.name,
		"Visible": ch.visible}
}

// programObject is a programme as in a guide reply; details adds the fields
// that Details=false leaves out.
func programObject(p programme, details bool) object {
	o := object{
		"StartTime": timeString(p.start), "EndTime": timeString(p.end),
		"Title": p.title, "SubTitle": p.subtitle, "Category": p.category, "CatType": "",
		"Repeat": p.repeat,
	}
	if details {
		o["Description"] = p.description
		o["Season"] = p.season
		o["Episode"] = p.episode
		o["TotalEpisodes"] = p.totalEpisodes
	}
	if p.rec != nil {
		o["Recording"] = object{
			"Status": p.rec.status, "StatusName": p.rec.statusName,
			"RecordId": p.rec.recordID, "RecType": p.rec.recType,
			"StartTs": timeString(p.start), "EndTs": timeString(p.end),
		}
	}
	return o
}

// guideReply is a GetProgramGuide reply for programmes overlapping [from, to).
func guideReply(chans []channel, progs map[int][]programme, from, to time.Time, details bool) object {
	var list []any
	for _, ch := range chans {
		c := channelObject(ch)
		programs := []any{}
		for _, p := range progs[ch.id] {
			if p.start.Before(to) && p.end.After(from) {
				programs = append(programs, programObject(p, details))
			}
		}
		c["Programs"] = programs
		list = append(list, c)
	}
	return object{"ProgramGuide": object{
		"StartTime": timeString(from), "EndTime": timeString(to), "Details": details,
		"StartIndex": 0, "Count": len(list), "TotalAvailable": len(list), "Channels": list,
	}}
}

// upcomingReply is a GetUpcomingList reply with every programme that has a
// recording status.
func upcomingReply(chans []channel, progs map[int][]programme) object {
	programs := []any{}
	for _, ch := range chans {
		for _, p := range progs[ch.id] {
			if p.rec == nil {
				continue
			}
			o := programObject(p, true)
			o["Channel"] = channelObject(ch)
			programs = append(programs, o)
		}
	}
	slices.SortFunc(programs, func(a, b any) int {
		return compareString(a.(object)["StartTime"].(string), b.(object)["StartTime"].(string))
	})
	return object{"ProgramList": object{"StartIndex": 0, "Count": len(programs),
		"TotalAvailable": len(programs), "Programs": programs}}
}

func compareString(a, b string) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func writeSynthetic(dst string, progs map[int][]programme) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, day := range days {
		from, err := time.ParseInLocation(time.DateOnly, day, helsinki)
		if err != nil {
			return err
		}
		to := from.AddDate(0, 0, 1)
		if err := writeJSON(filepath.Join(dst, "guide-"+day+".json"), guideReply(channels, progs, from, to, true)); err != nil {
			return err
		}
	}
	return writeJSON(filepath.Join(dst, "upcoming.json"), upcomingReply(channels, progs))
}

// writeTestdata writes single replies for the MythTV client tests.
func writeTestdata(dst string, progs map[int][]programme) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	guide := guideReply(channels[:3], progs, utc("2026-12-25T20:00:00Z"), utc("2026-12-25T21:00:00Z"), false)
	if err := writeJSON(filepath.Join(dst, "guide.json"), guide); err != nil {
		return err
	}
	// Winter Tales on Aurora Two, with a Single Record rule.
	ch := channels[1]
	var details object
	for _, p := range progs[ch.id] {
		if p.rec != nil && p.rec.recordID == 9001 {
			details = programObject(p, true)
			details["Channel"] = channelObject(ch)
		}
	}
	if details == nil {
		return fmt.Errorf("no programme with rule 9001")
	}
	if err := writeJSON(filepath.Join(dst, "details.json"), object{"Program": details}); err != nil {
		return err
	}
	upcoming := object{"ProgramList": object{"StartIndex": 0, "Count": 1, "TotalAvailable": 1,
		"Programs": []any{details}}}
	return writeJSON(filepath.Join(dst, "upcoming.json"), upcoming)
}

func writeDSTEnd(dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	// Programmes in UTC; in Helsinki 00:00Z and 01:00Z are both 03:00.
	type prog struct{ start, end, title string }
	progs := []prog{
		{"2026-10-24T21:00:00Z", "2026-10-24T23:00:00Z", "Night Movie"},
		{"2026-10-24T23:00:00Z", "2026-10-25T00:00:00Z", "Before the Clocks Change"},
		{"2026-10-25T00:00:00Z", "2026-10-25T01:00:00Z", "Third Hour, Summer Time"},
		{"2026-10-25T01:00:00Z", "2026-10-25T02:00:00Z", "Third Hour, Winter Time"},
		{"2026-10-25T02:00:00Z", "2026-10-25T06:00:00Z", "Morning"},
		{"2026-10-25T06:00:00Z", "2026-10-25T16:00:00Z", "Day"},
		{"2026-10-25T16:00:00Z", "2026-10-25T22:00:00Z", "Evening"},
	}
	var programs []any
	for _, p := range progs {
		start := utc(p.start)
		end := utc(p.end)
		programs = append(programs, object{
			"StartTime": p.start, "EndTime": p.end, "Title": p.title,
			"Description": fmt.Sprintf("%s-%s Helsinki time.",
				start.In(helsinki).Format("15:04 MST"), end.In(helsinki).Format("15:04 MST")),
		})
	}
	guide := object{"ProgramGuide": object{"Channels": []any{
		object{"ChanId": 1, "ChanNum": "1", "CallSign": "DST", "ChannelName": "DST test", "Visible": true,
			"Programs": programs},
	}}}
	if err := writeJSON(filepath.Join(dst, "guide-2026-10-25.json"), guide); err != nil {
		return err
	}
	return writeJSON(filepath.Join(dst, "upcoming.json"), object{"ProgramList": object{"Programs": []any{}}})
}
