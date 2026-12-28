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
	// RuleExpression is the expression of such a rule if it is a power
	// search.
	RuleExpression string `json:"ruleExpression,omitempty"`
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
	// ActionCustomRule records what matches a text.
	ActionCustomRule Action = "customRule"
	// ActionExpression records what matches an expression written by the
	// user.
	ActionExpression Action = "expression"
)

// MatchKind is how a custom rule matches programmes.
type MatchKind string

const (
	MatchStartsWith MatchKind = "startsWith"
	MatchContains   MatchKind = "contains"
	// MatchExpression is a MythTV power search expression, which is SQL.
	MatchExpression MatchKind = "expression"
)

// RuleMatch tells what a custom rule records.
type RuleMatch struct {
	Kind MatchKind `json:"kind"`
	// Text is a part of the title, or the expression.
	Text string `json:"text"`
	// ChannelID limits a match by title to one channel.
	ChannelID int `json:"channelId,omitempty"`
	// Name is the name of a rule with an expression.
	Name string `json:"name,omitempty"`
}

// RuleRequest asks for a new rule, for a programme or with Match.
type RuleRequest struct {
	// ChannelID and Start identify the programme.
	ChannelID int       `json:"channelId,omitempty"`
	Start     time.Time `json:"start,omitzero"`
	// Match makes a custom rule, of the type "all" or "one".
	Match *RuleMatch `json:"match,omitempty"`
	// Type is "single" for this showing, "all" for the series, "one" for
	// one showing of the series, or "dontRecord" to skip this showing of
	// a series that has a rule.
	Type RuleType `json:"type"`
	// Options differ from the template's; the others are left out. They
	// have no effect on a skip.
	Options RecordingOptions `json:"options,omitzero"`
}

// Option is the name of a recording option in the configuration.
type Option string

const (
	OptionGroup       Option = "group"
	OptionThisChannel Option = "thisChannel"
	OptionThisTime    Option = "thisTime"
	// OptionThisWeekday is this weekday and time.
	OptionThisWeekday Option = "thisWeekday"
	OptionThisEpisode Option = "thisEpisode"
	// OptionOneShowing records just one showing of a series.
	OptionOneShowing Option = "oneShowing"
	OptionRepeats    Option = "repeats"
	OptionKeepAtMost Option = "keepAtMost"
	OptionStartEarly Option = "startEarly"
	OptionEndLate    Option = "endLate"
	OptionPriority   Option = "priority"
	OptionAutoExpire Option = "autoExpire"
	// OptionCustomRule is the link to the form for custom rules.
	OptionCustomRule Option = "customRule"
)

// Repeats is how a series recognises a repeat, which it does not record.
type Repeats string

const (
	RepeatsNone                    Repeats = "none"
	RepeatsSubtitle                Repeats = "subtitle"
	RepeatsDescription             Repeats = "description"
	RepeatsSubtitleAndDescription  Repeats = "subtitleAndDescription"
	RepeatsSubtitleThenDescription Repeats = "subtitleThenDescription"
)

// RecordingOptions are the settings of a new rule that the user can choose.
type RecordingOptions struct {
	// Group is the recording group.
	Group *string `json:"group,omitempty"`

	// These limit which showings of a series are recorded.
	ThisChannel *bool `json:"thisChannel,omitempty"`
	ThisTime    *bool `json:"thisTime,omitempty"`
	ThisWeekday *bool `json:"thisWeekday,omitempty"`
	ThisEpisode *bool `json:"thisEpisode,omitempty"`

	Repeats *Repeats `json:"repeats,omitempty"`
	// KeepAtMost is the number of recordings kept of a series, 0 for all.
	KeepAtMost *int `json:"keepAtMost,omitempty"`

	// StartEarly and EndLate are in minutes.
	StartEarly *int `json:"startEarly,omitempty"`
	EndLate    *int `json:"endLate,omitempty"`
	Priority   *int `json:"priority,omitempty"`
	// AutoExpire allows deleting the recording when the disk is full.
	AutoExpire *bool `json:"autoExpire,omitempty"`
}

// OptionsReply has what the UI needs to offer the recording options.
type OptionsReply struct {
	Groups []string `json:"groups"`
	// Defaults are the options as set in MythTV's template.
	Defaults RecordingOptions `json:"defaults"`
}

// OptionLayout tells where the UI shows the options. Those in neither list
// are hidden.
type OptionLayout struct {
	// Main are always visible.
	Main []Option `json:"main"`
	// More are under "More options".
	More []Option `json:"more"`
}

// WriteReply is the reply to a successful write.
type WriteReply struct {
	// Programme is the programme with its new status, if the write was
	// for one programme.
	Programme *Programme `json:"programme,omitempty"`
	// RuleID and Matches are the ID of a new custom rule and the number of
	// upcoming programmes that it matches so far.
	RuleID  int  `json:"ruleId,omitempty"`
	Matches *int `json:"matches,omitempty"`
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
	// Options tells where to show the recording options.
	Options OptionLayout `json:"options"`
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

// ErrorCode tells the kind of an error, for showing it in the user's language.
type ErrorCode string

const (
	// Problems with MythTV.
	ErrorUnreachable  ErrorCode = "unreachable"
	ErrorTimeout      ErrorCode = "timeout"
	ErrorBackend      ErrorCode = "backend"
	ErrorBackendLogin ErrorCode = "backendLogin"

	// Requests that are refused.
	ErrorLoginRequired       ErrorCode = "loginRequired"
	ErrorUnknownHost         ErrorCode = "unknownHost"
	ErrorCrossOrigin         ErrorCode = "crossOrigin"
	ErrorWritesDisabled      ErrorCode = "writesDisabled"
	ErrorExpressionsDisabled ErrorCode = "expressionsDisabled"

	// Requests that are wrong.
	ErrorInvalidRequest ErrorCode = "invalidRequest"
	ErrorInvalidOption  ErrorCode = "invalidOption"
	ErrorInvalidRule    ErrorCode = "invalidRule"
	ErrorNotFound       ErrorCode = "notFound"

	// Writes that do not fit the current state.
	ErrorProgrammeEnded ErrorCode = "programmeEnded"
	ErrorHasRule        ErrorCode = "hasRule"
	ErrorNotRecurring   ErrorCode = "notRecurring"
	ErrorNotRemovable   ErrorCode = "notRemovable"
	// ErrorRuleExists has the title of the rule as its detail.
	ErrorRuleExists ErrorCode = "ruleExists"

	ErrorNotLoaded ErrorCode = "notLoaded"
	ErrorInternal  ErrorCode = "internal"
)

// ErrorReply is the body of every error response.
type ErrorReply struct {
	Code ErrorCode `json:"code"`
	// Error and Detail are in English. Detail can also be MythTV's message.
	Error  string `json:"error"`
	Detail string `json:"detail,omitempty"`
}
