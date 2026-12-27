package guide

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

// Limits of the options.
const (
	maxOffset   = 60 // minutes
	maxKept     = 100
	maxPriority = 99
)

// liveTVGroup is MythTV's own group for live TV, not for recordings.
const liveTVGroup = "LiveTV"

// AllOptions are the recording options, in the order of the UI.
var AllOptions = []Option{
	OptionGroup, OptionThisChannel, OptionThisTime, OptionThisWeekday, OptionThisEpisode,
	OptionOneShowing, OptionRepeats, OptionKeepAtMost, OptionStartEarly, OptionEndLate,
	OptionPriority, OptionAutoExpire, OptionCustomRule,
}

// hiddenByDefault are the options that are shown only if configured.
var hiddenByDefault = []Option{OptionStartEarly, OptionEndLate, OptionPriority}

// InvalidOption is returned for a recording option with a wrong value.
type InvalidOption struct {
	Option  Option
	Problem string
}

func (e *InvalidOption) Error() string {
	return fmt.Sprintf("%s: %s", e.Option, e.Problem)
}

// dupMethods are MythTV's names of the ways to recognise repeats.
var dupMethods = map[Repeats]string{
	RepeatsNone:                    "None",
	RepeatsSubtitle:                "Subtitle",
	RepeatsDescription:             "Description",
	RepeatsSubtitleAndDescription:  "Subtitle and Description",
	RepeatsSubtitleThenDescription: "Subtitle then Description",
}

// checkRange returns an error if a given value is not within [low, high].
func checkRange(option Option, value *int, low, high int) error {
	if value == nil || (*value >= low && *value <= high) {
		return nil
	}
	return &InvalidOption{Option: option, Problem: fmt.Sprintf("must be from %d to %d", low, high)}
}

// check validates the options, apart from the group, which only MythTV knows.
func (o RecordingOptions) check() error {
	if o.Repeats != nil && dupMethods[*o.Repeats] == "" {
		return &InvalidOption{Option: OptionRepeats, Problem: fmt.Sprintf("unknown value %q", *o.Repeats)}
	}
	if err := checkRange(OptionKeepAtMost, o.KeepAtMost, 0, maxKept); err != nil {
		return err
	}
	if err := checkRange(OptionStartEarly, o.StartEarly, 0, maxOffset); err != nil {
		return err
	}
	if err := checkRange(OptionEndLate, o.EndLate, 0, maxOffset); err != nil {
		return err
	}
	return checkRange(OptionPriority, o.Priority, -maxPriority, maxPriority)
}

// checkNoProgramme refuses the options that compare with a programme, for a
// rule that is not made from one.
func (o RecordingOptions) checkNoProgramme() error {
	filters := map[Option]*bool{
		OptionThisChannel: o.ThisChannel,
		OptionThisTime:    o.ThisTime,
		OptionThisWeekday: o.ThisWeekday,
		OptionThisEpisode: o.ThisEpisode,
	}
	for option, value := range filters {
		if value != nil {
			return &InvalidOption{Option: option, Problem: "needs a programme"}
		}
	}
	return nil
}

// setIf sets a rule setting if the option for it is given.
func setIf[T any](setting *T, option *T) {
	if option != nil {
		*setting = *option
	}
}

// setFilter sets or clears one filter bit if the option for it is given.
func setFilter(filter *int, bit int, option *bool) {
	if option == nil {
		return
	}
	if *option {
		*filter |= bit
	} else {
		*filter &^= bit
	}
}

// apply sets the given options on a new rule. The others keep the value of
// the template, and so do all series options when recording one showing.
func (o RecordingOptions) apply(s *mythtv.RuleSettings, typ RuleType) {
	setIf(&s.RecGroup, o.Group)
	setIf(&s.StartOffset, o.StartEarly)
	setIf(&s.EndOffset, o.EndLate)
	setIf(&s.RecPriority, o.Priority)
	setIf(&s.AutoExpire, o.AutoExpire)
	if typ == RuleSingle {
		return
	}
	setFilter(&s.Filter, mythtv.FilterThisChannel, o.ThisChannel)
	setFilter(&s.Filter, mythtv.FilterThisTime, o.ThisTime)
	setFilter(&s.Filter, mythtv.FilterThisDayAndTime, o.ThisWeekday)
	setFilter(&s.Filter, mythtv.FilterThisEpisode, o.ThisEpisode)
	if o.Repeats != nil {
		s.DupMethod = dupMethods[*o.Repeats]
	}
	if o.KeepAtMost != nil {
		s.MaxEpisodes = *o.KeepAtMost
		if s.MaxEpisodes > 0 {
			// Delete the oldest to make room, instead of not recording.
			s.MaxNewest = true
		}
	}
}

// optionsFrom returns the options as set in a template.
func optionsFrom(s mythtv.RuleSettings) RecordingOptions {
	hasFilter := func(bit int) *bool { return new(s.Filter&bit != 0) }
	o := RecordingOptions{
		Group:       &s.RecGroup,
		ThisChannel: hasFilter(mythtv.FilterThisChannel),
		ThisTime:    hasFilter(mythtv.FilterThisTime),
		ThisWeekday: hasFilter(mythtv.FilterThisDayAndTime),
		ThisEpisode: hasFilter(mythtv.FilterThisEpisode),
		KeepAtMost:  &s.MaxEpisodes,
		StartEarly:  &s.StartOffset,
		EndLate:     &s.EndOffset,
		Priority:    &s.RecPriority,
		AutoExpire:  &s.AutoExpire,
	}
	for repeats, name := range dupMethods {
		if strings.EqualFold(name, s.DupMethod) {
			o.Repeats = &repeats
		}
	}
	return o
}

// groups returns the recording groups that a rule can use.
func (s *Scheduler) groups(ctx context.Context) ([]string, error) {
	all, err := s.writer.RecGroups(ctx)
	if err != nil {
		return nil, err
	}
	groups := []string{}
	for _, name := range all {
		if name != liveTVGroup {
			groups = append(groups, name)
		}
	}
	return groups, nil
}

// checkOptions validates the options. MythTV would create an unknown group,
// so the group must be one that exists.
func (s *Scheduler) checkOptions(ctx context.Context, o RecordingOptions) error {
	if err := o.check(); err != nil {
		return err
	}
	if o.Group == nil {
		return nil
	}
	groups, err := s.groups(ctx)
	if err != nil {
		return err
	}
	if !slices.Contains(groups, *o.Group) {
		return &InvalidOption{Option: OptionGroup, Problem: fmt.Sprintf("no recording group %q", *o.Group)}
	}
	return nil
}

func (s *Scheduler) optionsReply(ctx context.Context, rule mythtv.Rule) (OptionsReply, error) {
	groups, err := s.groups(ctx)
	if err != nil {
		return OptionsReply{}, err
	}
	return OptionsReply{Groups: groups, Defaults: optionsFrom(rule.RuleSettings)}, nil
}

// ProgrammeOptions returns the options for recording a programme that has no
// rule yet.
func (s *Scheduler) ProgrammeOptions(ctx context.Context, channelID int, start time.Time) (OptionsReply, error) {
	rule, err := s.writer.ProgramRule(ctx, channelID, start)
	if err != nil {
		return OptionsReply{}, err
	}
	if rule.ID != 0 {
		return OptionsReply{}, errHasRule
	}
	return s.optionsReply(ctx, rule)
}

// RuleOptions returns the options for a new rule without a programme.
func (s *Scheduler) RuleOptions(ctx context.Context) (OptionsReply, error) {
	rule, err := s.writer.TemplateRule(ctx)
	if err != nil {
		return OptionsReply{}, err
	}
	return s.optionsReply(ctx, rule)
}

// noOptions stands for an empty list in the configuration, where an empty
// value means that it is not set.
const noOptions = "none"

// ParseOptionLayout reads the lists of the options that are always visible
// and of those under "More options", as comma-separated names. By default
// the group is always visible, and the others are under "More options" apart
// from hiddenByDefault.
func ParseOptionLayout(main, more string) (OptionLayout, error) {
	if main == "" {
		main = string(OptionGroup)
	}
	layout := OptionLayout{}
	seen := map[Option]bool{}
	var err error
	if layout.Main, err = parseOptions(main, seen); err != nil {
		return OptionLayout{}, err
	}
	if more != "" {
		layout.More, err = parseOptions(more, seen)
		return layout, err
	}
	layout.More = []Option{}
	for _, option := range AllOptions {
		if !seen[option] && !slices.Contains(hiddenByDefault, option) {
			layout.More = append(layout.More, option)
		}
	}
	return layout, nil
}

// parseOptions reads one list, and adds its options to seen.
func parseOptions(list string, seen map[Option]bool) ([]Option, error) {
	options := []Option{}
	if strings.TrimSpace(list) == noOptions {
		return options, nil
	}
	for name := range strings.SplitSeq(list, ",") {
		option := Option(strings.TrimSpace(name))
		if !slices.Contains(AllOptions, option) {
			return nil, fmt.Errorf("unknown recording option %q", option)
		}
		if seen[option] {
			return nil, fmt.Errorf("recording option %q is listed twice", option)
		}
		seen[option] = true
		options = append(options, option)
	}
	return options, nil
}
