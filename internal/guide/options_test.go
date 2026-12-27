package guide

import (
	"slices"
	"strings"
	"testing"

	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

func TestApplyOptions(t *testing.T) {
	// A filter bit that the UI does not offer.
	const highDefinition = 1 << 5
	template := mythtv.RuleSettings{
		RecGroup: "Films", Filter: highDefinition | mythtv.FilterThisTime, DupMethod: "Subtitle",
		MaxEpisodes: 7, StartOffset: 5, EndOffset: 10, RecPriority: 3, AutoExpire: true,
	}
	tests := []struct {
		name    string
		options RecordingOptions
		change  func(*mythtv.RuleSettings)
		// single tells that the option also applies to one showing.
		single bool
	}{
		{"none", RecordingOptions{}, func(s *mythtv.RuleSettings) {}, true},
		{"group", RecordingOptions{Group: new("Series")},
			func(s *mythtv.RuleSettings) { s.RecGroup = "Series" }, true},
		{"start early", RecordingOptions{StartEarly: new(0)},
			func(s *mythtv.RuleSettings) { s.StartOffset = 0 }, true},
		{"end late", RecordingOptions{EndLate: new(15)},
			func(s *mythtv.RuleSettings) { s.EndOffset = 15 }, true},
		{"priority", RecordingOptions{Priority: new(-2)},
			func(s *mythtv.RuleSettings) { s.RecPriority = -2 }, true},
		{"auto expire", RecordingOptions{AutoExpire: new(false)},
			func(s *mythtv.RuleSettings) { s.AutoExpire = false }, true},
		{"this channel", RecordingOptions{ThisChannel: new(true)},
			func(s *mythtv.RuleSettings) { s.Filter = 1<<5 | 1<<8 | 1<<10 }, false},
		{"not this time", RecordingOptions{ThisTime: new(false)},
			func(s *mythtv.RuleSettings) { s.Filter = 1 << 5 }, false},
		{"this weekday instead of time", RecordingOptions{ThisTime: new(false), ThisWeekday: new(true)},
			func(s *mythtv.RuleSettings) { s.Filter = 1<<5 | 1<<9 }, false},
		{"this episode", RecordingOptions{ThisEpisode: new(true)},
			func(s *mythtv.RuleSettings) { s.Filter = 1<<5 | 1<<6 | 1<<8 }, false},
		{"repeats", RecordingOptions{Repeats: new(RepeatsSubtitleThenDescription)},
			func(s *mythtv.RuleSettings) { s.DupMethod = "Subtitle then Description" }, false},
		{"keep some", RecordingOptions{KeepAtMost: new(3)},
			func(s *mythtv.RuleSettings) { s.MaxEpisodes = 3; s.MaxNewest = true }, false},
		{"keep all", RecordingOptions{KeepAtMost: new(0)},
			func(s *mythtv.RuleSettings) { s.MaxEpisodes = 0 }, false},
	}
	for _, tc := range tests {
		for _, typ := range []RuleType{RuleSingle, RuleAll, RuleOne} {
			want := template
			if typ != RuleSingle || tc.single {
				tc.change(&want)
			}
			got := template
			tc.options.apply(&got, typ)
			if got != want {
				t.Errorf("%s, %s: got %+v, want %+v", tc.name, typ, got, want)
			}
		}
	}
}

func TestOptionsFromAndBack(t *testing.T) {
	settings := mythtv.RuleSettings{
		RecGroup: "Films", Filter: mythtv.FilterThisChannel | mythtv.FilterThisEpisode,
		DupMethod: "Subtitle and Description", MaxEpisodes: 2, MaxNewest: true,
		StartOffset: 1, EndOffset: 2, RecPriority: -3, AutoExpire: true,
	}
	var got mythtv.RuleSettings
	optionsFrom(settings).apply(&got, RuleAll)
	if got != settings {
		t.Errorf("got %+v, want %+v", got, settings)
	}
}

func TestParseOptionLayout(t *testing.T) {
	rest := []Option{OptionThisChannel, OptionThisTime, OptionThisWeekday, OptionThisEpisode,
		OptionOneShowing, OptionRepeats, OptionKeepAtMost, OptionAutoExpire, OptionCustomRule}
	tests := []struct {
		main, more         string
		wantMain, wantMore []Option
	}{
		{"", "", []Option{OptionGroup}, rest},
		{"none", "", []Option{}, append([]Option{OptionGroup}, rest...)},
		{"group,priority", "", []Option{OptionGroup, OptionPriority}, rest},
		{"none", "none", []Option{}, []Option{}},
		{"", "none", []Option{OptionGroup}, []Option{}},
		{"group, endLate", "thisChannel,customRule",
			[]Option{OptionGroup, OptionEndLate}, []Option{OptionThisChannel, OptionCustomRule}},
	}
	for _, tc := range tests {
		got, err := ParseOptionLayout(tc.main, tc.more)
		if err != nil {
			t.Errorf("%q, %q: %v", tc.main, tc.more, err)
			continue
		}
		if !slices.Equal(got.Main, tc.wantMain) || !slices.Equal(got.More, tc.wantMore) {
			t.Errorf("%q, %q: got %v", tc.main, tc.more, got)
		}
		// The UI expects lists, not null.
		if got.Main == nil || got.More == nil {
			t.Errorf("%q, %q: got a nil list", tc.main, tc.more)
		}
	}

	for _, tc := range []struct{ main, more, contains string }{
		{"grup", "", `"grup"`},
		{"group", "endlate", `"endlate"`},
		{"group,", "", `""`},
		{"group", "priority,group", "twice"},
		{"group,group", "", "twice"},
	} {
		if _, err := ParseOptionLayout(tc.main, tc.more); err == nil || !strings.Contains(err.Error(), tc.contains) {
			t.Errorf("%q, %q: got error %v, want one with %s", tc.main, tc.more, err, tc.contains)
		}
	}
}
