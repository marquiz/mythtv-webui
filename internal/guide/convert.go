package guide

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

// convertAll applies a conversion function to every element of a slice.
func convertAll[In, Out any](in []In, f func(In) Out) []Out {
	out := make([]Out, 0, len(in))
	for _, v := range in {
		out = append(out, f(v))
	}
	return out
}

// statusFrom maps a scheduler status to the status shown in the UI.
func statusFrom(s mythtv.RecStatus) Status {
	switch s {
	case mythtv.StatusWillRecord, mythtv.StatusPending:
		return StatusWillRecord
	case mythtv.StatusRecording, mythtv.StatusTuning, mythtv.StatusFailing:
		return StatusRecording
	case mythtv.StatusConflict:
		return StatusConflict
	case mythtv.StatusDontRecord, mythtv.StatusNeverRecord,
		mythtv.StatusPreviousRecording, mythtv.StatusCurrentRecording,
		mythtv.StatusEarlierShowing, mythtv.StatusLaterShowing,
		mythtv.StatusTooManyRecordings, mythtv.StatusRepeat,
		mythtv.StatusInactive:
		return StatusSkipped
	}
	// Unknown, and outcomes of past programmes (recorded, missed, ...).
	return StatusNone
}

// ruleTypeFrom maps a MythTV rule type to the app's rule type.
func ruleTypeFrom(t mythtv.RecType) RuleType {
	switch t {
	case mythtv.RecTypeNotRecording:
		return RuleNone
	case mythtv.RecTypeSingle:
		return RuleSingle
	case mythtv.RecTypeDaily:
		return RuleDaily
	case mythtv.RecTypeAll:
		return RuleAll
	case mythtv.RecTypeWeekly:
		return RuleWeekly
	case mythtv.RecTypeOne:
		return RuleOne
	case mythtv.RecTypeOverride:
		return RuleOverride
	case mythtv.RecTypeDontRecord:
		return RuleDontRecord
	case mythtv.RecTypeTemplate:
		return RuleTemplate
	}
	return RuleOther
}

// ratingRE matches a Finnish age rating at the end of a title, e.g. "(12)".
var ratingRE = regexp.MustCompile(`\s*\((S|7|12|16|18)\)$`)

// splitRating splits the age rating suffix off a title.
func splitRating(title string) (string, string) {
	m := ratingRE.FindStringSubmatchIndex(title)
	if m == nil {
		return title, ""
	}
	return title[:m[0]], title[m[2]:m[3]]
}

func channelFrom(c mythtv.Channel) Channel {
	return Channel{ID: c.ChanID, Number: c.ChanNum, Name: c.ChannelName}
}

// channelsFrom returns the visible channels in channel-number order.
func channelsFrom(in []mythtv.Channel) []Channel {
	var visible []mythtv.Channel
	for _, c := range in {
		if c.Visible {
			visible = append(visible, c)
		}
	}
	out := convertAll(visible, channelFrom)
	slices.SortStableFunc(out, compareChannels)
	return out
}

// compareChannels orders channels by number, numerically where possible
// ("2" before "10"), then by ID.
func compareChannels(a, b Channel) int {
	an, aerr := strconv.Atoi(a.Number)
	bn, berr := strconv.Atoi(b.Number)
	switch {
	case aerr == nil && berr == nil && an != bn:
		return an - bn
	case aerr == nil && berr != nil:
		return -1
	case aerr != nil && berr == nil:
		return 1
	}
	if c := strings.Compare(a.Number, b.Number); c != 0 {
		return c
	}
	return a.ID - b.ID
}

// programmeFrom converts a guide programme of the given channel.
func programmeFrom(channelID int, p mythtv.Program) Programme {
	title, rating := splitRating(p.Title)
	out := Programme{
		ChannelID: channelID,
		Start:     p.StartTime.UTC(),
		End:       p.EndTime.UTC(),
		Title:     title,
		Rating:    rating,
		Genre:     genreFrom(p.Category, title),
		Status:    StatusNone,
	}
	if p.Recording != nil {
		out.Status = statusFrom(p.Recording.Status)
		out.RuleID = p.Recording.RecordID
	}
	return out
}

// listedProgrammeFrom converts a programme that carries its own channel,
// as in the upcoming list and the details.
func listedProgrammeFrom(p mythtv.Program) Programme {
	channelID := 0
	if p.Channel != nil {
		channelID = p.Channel.ChanID
	}
	return programmeFrom(channelID, p)
}

// subtitleFrom drops the subtitle when EIT fills it with the start of the
// description.
func subtitleFrom(subtitle, description string) string {
	if subtitle != "" && strings.HasPrefix(description, subtitle) {
		return ""
	}
	return subtitle
}

// detailsFrom converts a programme from GetProgramDetails.
func detailsFrom(p mythtv.Program) Details {
	d := Details{
		Programme:     listedProgrammeFrom(p),
		Subtitle:      subtitleFrom(p.SubTitle, p.Description),
		Category:      p.Category,
		Description:   p.Description,
		Season:        p.Season,
		Episode:       p.Episode,
		TotalEpisodes: p.TotalEpisodes,
		Repeat:        p.Repeat,
		Actions:       []Action{},
	}
	if p.Recording != nil {
		d.StatusName = p.Recording.StatusName
		d.RuleType = ruleTypeFrom(p.Recording.RecType)
	}
	return d
}
