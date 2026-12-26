package guide

import (
	"reflect"
	"testing"
	"time"

	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestStatusFrom(t *testing.T) {
	tests := []struct {
		in   mythtv.RecStatus
		want Status
	}{
		{mythtv.StatusWillRecord, StatusWillRecord},
		{mythtv.StatusPending, StatusWillRecord},
		{mythtv.StatusRecording, StatusRecording},
		{mythtv.StatusTuning, StatusRecording},
		{mythtv.StatusFailing, StatusRecording},
		{mythtv.StatusConflict, StatusConflict},
		{mythtv.StatusDontRecord, StatusSkipped},
		{mythtv.StatusNeverRecord, StatusSkipped},
		{mythtv.StatusEarlierShowing, StatusSkipped},
		{mythtv.StatusLaterShowing, StatusSkipped},
		{mythtv.StatusPreviousRecording, StatusSkipped},
		{mythtv.StatusCurrentRecording, StatusSkipped},
		{mythtv.StatusTooManyRecordings, StatusSkipped},
		{mythtv.StatusRepeat, StatusSkipped},
		{mythtv.StatusInactive, StatusSkipped},
		{mythtv.StatusUnknown, StatusNone},
		{mythtv.StatusRecorded, StatusNone},
		{mythtv.StatusMissed, StatusNone},
		{mythtv.StatusFailed, StatusNone},
		{mythtv.RecStatus(99), StatusNone},
	}
	for _, tt := range tests {
		if got := statusFrom(tt.in); got != tt.want {
			t.Errorf("statusFrom(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestRuleTypeFrom(t *testing.T) {
	tests := []struct {
		in   mythtv.RecType
		want RuleType
	}{
		{mythtv.RecTypeNotRecording, RuleNone},
		{mythtv.RecTypeSingle, RuleSingle},
		{mythtv.RecTypeDaily, RuleDaily},
		{mythtv.RecTypeAll, RuleAll},
		{mythtv.RecTypeWeekly, RuleWeekly},
		{mythtv.RecTypeOne, RuleOne},
		{mythtv.RecTypeOverride, RuleOverride},
		{mythtv.RecTypeDontRecord, RuleDontRecord},
		{mythtv.RecTypeTemplate, RuleTemplate},
		{mythtv.RecType(3), RuleOther},
	}
	for _, tt := range tests {
		if got := ruleTypeFrom(tt.in); got != tt.want {
			t.Errorf("ruleTypeFrom(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSplitRating(t *testing.T) {
	tests := []struct {
		in, title, rating string
	}{
		{"Movie: The Invisible Boy (7)", "Movie: The Invisible Boy", "7"},
		{"Cinema: Paper Moons (S)", "Cinema: Paper Moons", "S"},
		{"Alone - in the Wild (12)", "Alone - in the Wild", "12"},
		{"Movie: Detective Lind: Shadows (54) (12)", "Movie: Detective Lind: Shadows (54)", "12"},
		{"Movie: Detective Lind: Shadows (54)", "Movie: Detective Lind: Shadows (54)", ""},
		{"Evening News", "Evening News", ""},
		{"(16)", "", "16"},
		{"News (18) continues", "News (18) continues", ""},
		{"", "", ""},
	}
	for _, tt := range tests {
		title, rating := splitRating(tt.in)
		if title != tt.title || rating != tt.rating {
			t.Errorf("splitRating(%q) = %q, %q, want %q, %q", tt.in, title, rating, tt.title, tt.rating)
		}
	}
}

func TestChannelsFrom(t *testing.T) {
	in := []mythtv.Channel{
		{ChanID: 1022, ChanNum: "3030", ChannelName: "info", Visible: true},
		{ChanID: 1010, ChanNum: "10", ChannelName: "Channel Ten HD", Visible: true},
		{ChanID: 1002, ChanNum: "2", ChannelName: "Aurora Two", Visible: true},
		{ChanID: 99, ChanNum: "1", ChannelName: "Hidden", Visible: false},
		{ChanID: 1023, ChanNum: "10", ChannelName: "Channel Ten", Visible: true},
		{ChanID: 5, ChanNum: "B", ChannelName: "Letter B", Visible: true},
		{ChanID: 6, ChanNum: "A", ChannelName: "Letter A", Visible: true},
		{ChanID: 1001, ChanNum: "1", ChannelName: "Aurora One", Visible: true},
	}
	want := []Channel{
		{ID: 1001, Number: "1", Name: "Aurora One"},
		{ID: 1002, Number: "2", Name: "Aurora Two"},
		{ID: 1010, Number: "10", Name: "Channel Ten HD"},
		{ID: 1023, Number: "10", Name: "Channel Ten"},
		{ID: 1022, Number: "3030", Name: "info"},
		{ID: 6, Number: "A", Name: "Letter A"},
		{ID: 5, Number: "B", Name: "Letter B"},
	}
	if got := channelsFrom(in); !reflect.DeepEqual(got, want) {
		t.Errorf("channelsFrom() =\n%+v\nwant\n%+v", got, want)
	}
	if got := channelsFrom(nil); len(got) != 0 {
		t.Errorf("channelsFrom(nil) = %+v", got)
	}
}

func TestProgrammeFrom(t *testing.T) {
	start := mustTime(t, "2026-12-26T12:50:00Z")
	end := mustTime(t, "2026-12-26T14:50:45Z")
	tests := []struct {
		name string
		in   mythtv.Program
		want Programme
	}{
		{
			name: "unscheduled",
			in:   mythtv.Program{StartTime: start, EndTime: end, Title: "Evening News"},
			want: Programme{ChannelID: 1005, Start: start, End: end, Title: "Evening News", Genre: GenreNews, Status: StatusNone},
		},
		{
			name: "scheduled, guide without details",
			in: mythtv.Program{StartTime: start, EndTime: end, Title: "Cinema: Paper Moons (S)",
				Recording: &mythtv.Recording{Status: mythtv.StatusWillRecord}},
			want: Programme{ChannelID: 1005, Start: start, End: end, Title: "Cinema: Paper Moons",
				Rating: "S", Status: StatusWillRecord},
		},
		{
			name: "with rule ID",
			in: mythtv.Program{StartTime: start, EndTime: end, Title: "X",
				Recording: &mythtv.Recording{Status: mythtv.StatusConflict, RecordID: 9001}},
			want: Programme{ChannelID: 1005, Start: start, End: end, Title: "X", Status: StatusConflict, RuleID: 9001},
		},
		{
			name: "local times are converted to UTC",
			in: mythtv.Program{StartTime: start.In(time.FixedZone("EET", 7200)),
				EndTime: end.In(time.FixedZone("EET", 7200)), Title: "X"},
			want: Programme{ChannelID: 1005, Start: start, End: end, Title: "X", Status: StatusNone},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := programmeFrom(1005, tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
			if got.Start.Location() != time.UTC {
				t.Errorf("start is not UTC: %v", got.Start)
			}
		})
	}
}

func TestListedProgrammeFrom(t *testing.T) {
	p := mythtv.Program{Title: "X", Channel: &mythtv.Channel{ChanID: 7}}
	if got := listedProgrammeFrom(p); got.ChannelID != 7 {
		t.Errorf("got channel %d, want 7", got.ChannelID)
	}
	if got := listedProgrammeFrom(mythtv.Program{Title: "X"}); got.ChannelID != 0 {
		t.Errorf("got channel %d, want 0", got.ChannelID)
	}
}

func TestSubtitleFrom(t *testing.T) {
	tests := []struct {
		subtitle, description, want string
	}{
		{"An award-winning", "An award-winning film.", ""},
		{"Part 3", "An award-winning film.", "Part 3"},
		{"Part 3", "", "Part 3"},
		{"", "Description", ""},
	}
	for _, tt := range tests {
		if got := subtitleFrom(tt.subtitle, tt.description); got != tt.want {
			t.Errorf("subtitleFrom(%q, %q) = %q, want %q", tt.subtitle, tt.description, got, tt.want)
		}
	}
}

func TestDetailsFrom(t *testing.T) {
	start := mustTime(t, "2026-12-26T12:50:00Z")
	end := mustTime(t, "2026-12-26T14:50:45Z")
	in := mythtv.Program{
		StartTime: start, EndTime: end,
		Title:       "Cinema: Paper Moons (S)",
		SubTitle:    "An award-winning",
		Description: "An award-winning film.",
		Category:    "Movie",
		Season:      2, Episode: 3, TotalEpisodes: 8,
		Repeat:  true,
		Channel: &mythtv.Channel{ChanID: 1005},
		Recording: &mythtv.Recording{
			Status: mythtv.StatusWillRecord, StatusName: "Will Record",
			RecordID: 9001, RecType: mythtv.RecTypeSingle,
		},
	}
	want := Details{
		Programme: Programme{ChannelID: 1005, Start: start, End: end, Title: "Cinema: Paper Moons",
			Rating: "S", Genre: GenreFilm, Status: StatusWillRecord, RuleID: 9001},
		Description: "An award-winning film.",
		Category:    "Movie",
		Season:      2, Episode: 3, TotalEpisodes: 8,
		Repeat:     true,
		StatusName: "Will Record",
		RuleType:   RuleSingle,
		Actions:    []Action{},
	}
	if got := detailsFrom(in); !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}

	// No rule.
	got := detailsFrom(mythtv.Program{StartTime: start, EndTime: end, Title: "X"})
	if got.Status != StatusNone || got.RuleType != RuleNone || got.StatusName != "" {
		t.Errorf("unexpected details without rule: %+v", got)
	}
}
