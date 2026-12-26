package guide

import "time"

// App types: these structs are the API definition. The TypeScript types in
// web/ are generated from them.

// Status is a programme's recording status as the UI shows it.
type Status string

const (
	StatusNone       Status = "none"
	StatusWillRecord Status = "willRecord"
	StatusRecording  Status = "recording"
	StatusConflict   Status = "conflict"
	// StatusSkipped means the scheduler won't record it: a skip, an
	// earlier or later showing, a previous recording, etc.
	StatusSkipped Status = "skipped"
)

// RuleType is the type of the recording rule that applies to a programme.
type RuleType string

const (
	RuleNone       RuleType = ""
	RuleSingle     RuleType = "single"
	RuleDaily      RuleType = "daily"
	RuleAll        RuleType = "all"
	RuleWeekly     RuleType = "weekly"
	RuleOne        RuleType = "one"
	RuleOverride   RuleType = "override"
	RuleDontRecord RuleType = "dontRecord"
	RuleTemplate   RuleType = "template"
	RuleOther      RuleType = "other"
)

// Genre is the kind of programme, shown as a colour in the guide.
type Genre string

const (
	GenreNone Genre = ""
	// GenreFilm is films and drama series, which DVB does not tell apart.
	GenreFilm          Genre = "film"
	GenreNews          Genre = "news"
	GenreFactual       Genre = "factual"
	GenreEntertainment Genre = "entertainment"
	GenreSports        Genre = "sports"
	GenreKids          Genre = "kids"
	GenreCulture       Genre = "culture"
)

// Channel is a visible channel.
type Channel struct {
	ID     int    `json:"id"`
	Number string `json:"number"`
	Name   string `json:"name"`
}

// Programme is a programme as listed in the guide. A programme is
// identified by its channel ID and UTC start time.
type Programme struct {
	ChannelID int       `json:"channelId"`
	Start     time.Time `json:"start"`
	End       time.Time `json:"end"`
	Title     string    `json:"title"`
	// Rating is the age rating split off the title, e.g. "7" or "S".
	Rating string `json:"rating,omitempty"`
	Genre  Genre  `json:"genre,omitempty"`
	Status Status `json:"status"`
	// RuleID is the ID of the rule that applies, from the schedule.
	RuleID int `json:"ruleId,omitempty"`
}

// Details is a programme with everything shown in the details view.
type Details struct {
	Programme     `tstype:",extends"`
	Subtitle      string `json:"subtitle,omitempty"`
	Category      string `json:"category,omitempty"`
	Description   string `json:"description,omitempty"`
	Season        int    `json:"season,omitempty"`
	Episode       int    `json:"episode,omitempty"`
	TotalEpisodes int    `json:"totalEpisodes,omitempty"`
	Repeat        bool   `json:"repeat,omitempty"`
	// StatusName is the scheduler's own wording, e.g. "Earlier Showing".
	StatusName string   `json:"statusName,omitempty"`
	RuleType   RuleType `json:"ruleType,omitempty"`
	// Actions are the writes allowed for this programme now.
	Actions []Action `json:"actions"`
	// RuleTitle and RuleUpcoming describe a series rule that can be
	// removed: its title and its number of upcoming recordings.
	RuleTitle    string `json:"ruleTitle,omitempty"`
	RuleUpcoming int    `json:"ruleUpcoming,omitempty"`
}

// Action is a write that the UI may offer.
type Action string

const (
	// ActionRecordShowing records one showing.
	ActionRecordShowing Action = "recordShowing"
	// ActionRecordSeries records every showing with the same title.
	ActionRecordSeries Action = "recordSeries"
	// ActionSkip skips one showing of a recurring rule.
	ActionSkip Action = "skip"
	// ActionRemoveRule removes the programme's rule: cancels a single
	// recording, stops a series or undoes a skip.
	ActionRemoveRule Action = "removeRule"
)

// RecordRequest asks to record a programme.
type RecordRequest struct {
	ChannelID int       `json:"channelId"`
	Start     time.Time `json:"start"`
	// Type is "single" for this showing, or "all" for the series.
	Type RuleType `json:"type"`
}

// SkipRequest asks to skip one showing.
type SkipRequest struct {
	ChannelID int       `json:"channelId"`
	Start     time.Time `json:"start"`
}

// WriteReply is the reply to a successful write.
type WriteReply struct {
	// Programme is the programme with its new status, if the write was
	// for one programme.
	Programme *Programme `json:"programme,omitempty"`
	// Pending is set if MythTV accepted the write but has not
	// rescheduled yet.
	Pending bool `json:"pending"`
}

// Mode tells the UI what it may do.
type Mode struct {
	// Mode is "live" or "replay".
	Mode          string   `json:"mode"`
	WritesEnabled bool     `json:"writesEnabled"`
	Actions       []Action `json:"actions"`
	// NativeURL is the public URL of MythTV's own web app, if configured.
	NativeURL string `json:"nativeUrl,omitempty"`
}

// Freshness says when data was last loaded from MythTV.
type Freshness struct {
	UpdatedAt time.Time `json:"updatedAt"`
	// Stale is set when the last refresh failed.
	Stale bool `json:"stale"`
}

// GuideReply is the guide for a time range.
type GuideReply struct {
	Channels   []Channel   `json:"channels"`
	Programmes []Programme `json:"programmes"`
	Freshness  `tstype:",extends"`
	// DataEnd is the end of the last programme in the guide data.
	DataEnd time.Time `json:"dataEnd"`
}

// UpcomingReply lists upcoming recordings, with conflicts separately.
type UpcomingReply struct {
	Recordings []Programme `json:"recordings"`
	Conflicts  []Programme `json:"conflicts"`
	Freshness  `tstype:",extends"`
}

// ErrorReply is the body of every error response.
type ErrorReply struct {
	Error  string `json:"error"`
	Detail string `json:"detail,omitempty"`
}
