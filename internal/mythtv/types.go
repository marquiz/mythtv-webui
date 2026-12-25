package mythtv

import "time"

// MythTV JSON types, with only the fields this app uses.

// Channel is a channel in a GetProgramGuide reply.
type Channel struct {
	ChanID      int       `json:"ChanId"`
	ChanNum     string    `json:"ChanNum"`
	CallSign    string    `json:"CallSign"`
	ChannelName string    `json:"ChannelName"`
	Visible     bool      `json:"Visible"`
	Programs    []Program `json:"Programs"`
}

// Program is a programme in the guide, the upcoming list or the details.
// Unset (null) times decode to the zero time.
type Program struct {
	StartTime     time.Time  `json:"StartTime"`
	EndTime       time.Time  `json:"EndTime"`
	Title         string     `json:"Title"`
	SubTitle      string     `json:"SubTitle"`
	Category      string     `json:"Category"`
	CatType       string     `json:"CatType"`
	Repeat        bool       `json:"Repeat"`
	Description   string     `json:"Description"`
	Season        int        `json:"Season"`
	Episode       int        `json:"Episode"`
	TotalEpisodes int        `json:"TotalEpisodes"`
	Channel       *Channel   `json:"Channel"`
	Recording     *Recording `json:"Recording"`
}

// Recording is the scheduler's view of a programme. With Details=false in
// the guide only Status and StatusName are valid.
type Recording struct {
	Status     RecStatus `json:"Status"`
	StatusName string    `json:"StatusName"`
	RecordID   int       `json:"RecordId"`
	RecType    RecType   `json:"RecType"`
	StartTs    time.Time `json:"StartTs"`
	EndTs      time.Time `json:"EndTs"`
}

// RecStatus is MythTV's RecStatus::Type.
type RecStatus int

const (
	StatusPending           RecStatus = -15
	StatusFailing           RecStatus = -14
	StatusMissedFuture      RecStatus = -11
	StatusTuning            RecStatus = -10
	StatusFailed            RecStatus = -9
	StatusTunerBusy         RecStatus = -8
	StatusLowDiskSpace      RecStatus = -7
	StatusCancelled         RecStatus = -6
	StatusMissed            RecStatus = -5
	StatusAborted           RecStatus = -4
	StatusRecorded          RecStatus = -3
	StatusRecording         RecStatus = -2
	StatusWillRecord        RecStatus = -1
	StatusUnknown           RecStatus = 0
	StatusDontRecord        RecStatus = 1
	StatusPreviousRecording RecStatus = 2
	StatusCurrentRecording  RecStatus = 3
	StatusEarlierShowing    RecStatus = 4
	StatusTooManyRecordings RecStatus = 5
	StatusNotListed         RecStatus = 6
	StatusConflict          RecStatus = 7
	StatusLaterShowing      RecStatus = 8
	StatusRepeat            RecStatus = 9
	StatusInactive          RecStatus = 10
	StatusNeverRecord       RecStatus = 11
	StatusOffline           RecStatus = 12
)

// RecType is MythTV's RecordingType.
type RecType int

const (
	RecTypeNotRecording RecType = 0
	RecTypeSingle       RecType = 1
	RecTypeDaily        RecType = 2
	RecTypeAll          RecType = 4
	RecTypeWeekly       RecType = 5
	RecTypeOne          RecType = 6
	RecTypeOverride     RecType = 7
	RecTypeDontRecord   RecType = 8
	RecTypeTemplate     RecType = 11
)

// Reply wrappers.

type programGuideReply struct {
	ProgramGuide struct {
		Channels []Channel `json:"Channels"`
	} `json:"ProgramGuide"`
}

type programDetailsReply struct {
	Program Program `json:"Program"`
}

type programListReply struct {
	ProgramList struct {
		Programs []Program `json:"Programs"`
	} `json:"ProgramList"`
}
