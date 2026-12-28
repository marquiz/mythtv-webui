package guide

import (
	"context"
	"sync"
	"time"

	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

// NotAllowed is returned for a write that does not fit the programme's or the
// rule's current state.
type NotAllowed struct {
	Code   ErrorCode
	Reason string
	// Detail adds to the reason, if set.
	Detail string
}

func (e *NotAllowed) Error() string {
	if e.Detail == "" {
		return e.Reason
	}
	return e.Reason + ": " + e.Detail
}

var (
	// errHasRule is returned when a new rule would be the programme's second.
	errHasRule      = &NotAllowed{Code: ErrorHasRule, Reason: "the programme already has a recording rule"}
	errEnded        = &NotAllowed{Code: ErrorProgrammeEnded, Reason: "the programme has ended"}
	errNotRecurring = &NotAllowed{Code: ErrorNotRecurring, Reason: "the programme is not scheduled by a recurring rule"}
	errNotRemovable = &NotAllowed{Code: ErrorNotRemovable, Reason: "this type of rule can only be changed in MythTV"}
)

// refreshAttempts is how many times the schedule is reloaded after a write.
const refreshAttempts = 3

// Actions returns the actions that the scheduler supports.
func (s *Scheduler) Actions() []Action {
	actions := []Action{ActionRecordShowing, ActionRecordSeries, ActionSkip, ActionRemoveRule, ActionCustomRule}
	if s.allowExpressions {
		actions = append(actions, ActionExpression)
	}
	return actions
}

// Scheduler makes the changes to MythTV's recording rules that the UI
// offers, and reloads the snapshot's schedule after each.
type Scheduler struct {
	writer mythtv.Writer
	snap   *Snapshot
	// wait is the time before each reload of the schedule.
	wait time.Duration
	// allowExpressions allows rules with an expression written by the user.
	allowExpressions bool
	// mu makes writes run one at a time, so that a repeated request sees
	// the result of the first.
	mu sync.Mutex
}

// NewScheduler returns a scheduler that writes with w.
func NewScheduler(w mythtv.Writer, snap *Snapshot, wait time.Duration, allowExpressions bool) *Scheduler {
	return &Scheduler{writer: w, snap: snap, wait: wait, allowExpressions: allowExpressions}
}

// isRecurring tells whether rules of a type record several showings.
func isRecurring(typ string) bool {
	switch typ {
	case mythtv.RuleTypeAll, mythtv.RuleTypeDaily, mythtv.RuleTypeWeekly, mythtv.RuleTypeOne:
		return true
	}
	return false
}

// isRemovable tells whether the UI may remove a rule. The types that cannot
// be created here are left to the native UI.
func isRemovable(r mythtv.Rule) bool {
	switch r.Type {
	case mythtv.RuleTypeSingle, mythtv.RuleTypeDontRecord:
		return true
	case mythtv.RuleTypeAll, mythtv.RuleTypeOne:
		return r.SearchType == mythtv.SearchTypeNone || r.SearchType == mythtv.SearchTypePower
	}
	return false
}

// recordTypes are MythTV's names of the rule types that can be created.
var recordTypes = map[RuleType]string{
	RuleSingle: mythtv.RuleTypeSingle,
	RuleAll:    mythtv.RuleTypeAll,
	RuleOne:    mythtv.RuleTypeOne,
}

// CanRecord tells whether Record supports a rule type.
func CanRecord(typ RuleType) bool {
	return recordTypes[typ] != ""
}

// Record creates a rule for one showing (RuleSingle), or for every showing
// (RuleAll) or any one showing (RuleOne) with the same title.
func (s *Scheduler) Record(ctx context.Context, channelID int, start time.Time, typ RuleType, options RecordingOptions) (WriteReply, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.checkOptions(ctx, options); err != nil {
		return WriteReply{}, err
	}
	if s.snap.hasEnded(channelID, start) {
		return WriteReply{}, errEnded
	}
	rule, err := s.writer.ProgramRule(ctx, channelID, start)
	if err != nil {
		return WriteReply{}, err
	}
	if rule.ID != 0 {
		return WriteReply{}, errHasRule
	}
	options.apply(&rule.RuleSettings, typ)
	id, err := s.writer.AddRule(ctx, rule, recordTypes[typ])
	if err != nil {
		return WriteReply{}, err
	}
	done := s.refreshUntil(ctx, func(sch schedule) bool {
		return sch.byKey[newKey(channelID, start)].RuleID == id
	})
	return s.programmeReply(channelID, start, done), nil
}

// Skip creates a don't-record override for one showing of a recurring rule.
func (s *Scheduler) Skip(ctx context.Context, channelID int, start time.Time) (WriteReply, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.snap.hasEnded(channelID, start) {
		return WriteReply{}, errEnded
	}
	// Without a recurring rule MythTV would create a broken override.
	rule, err := s.writer.ProgramRule(ctx, channelID, start)
	if err != nil {
		return WriteReply{}, err
	}
	if rule.ID == 0 || !isRecurring(rule.Type) {
		return WriteReply{}, errNotRecurring
	}
	if err := s.writer.AddDontRecord(ctx, channelID, start); err != nil {
		return WriteReply{}, err
	}
	done := s.refreshUntil(ctx, func(sch schedule) bool {
		return sch.byKey[newKey(channelID, start)].RuleID != rule.ID
	})
	return s.programmeReply(channelID, start, done), nil
}

// RemoveRule removes a single, don't-record, or title-based or power search
// Record All or Record One rule.
func (s *Scheduler) RemoveRule(ctx context.Context, id int) (WriteReply, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rule, err := s.writer.Rule(ctx, id)
	if err != nil {
		return WriteReply{}, err
	}
	if !isRemovable(rule) {
		return WriteReply{}, errNotRemovable
	}
	logRemoval(rule)
	if err := s.writer.RemoveRule(ctx, id); err != nil {
		return WriteReply{}, err
	}
	done := s.refreshUntil(ctx, func(sch schedule) bool {
		for _, p := range sch.list {
			// A recording in progress goes on without its rule.
			if p.RuleID == id && p.Status != StatusRecording {
				return false
			}
		}
		return true
	})
	return WriteReply{Pending: !done}, nil
}

// refreshUntil reloads the schedule until done accepts it, and returns
// false if it did not within a few attempts.
func (s *Scheduler) refreshUntil(ctx context.Context, done func(schedule) bool) bool {
	for range refreshAttempts {
		time.Sleep(s.wait)
		if err := s.snap.refreshSchedule(ctx); err != nil {
			continue
		}
		sch, _, _ := s.snap.schedule.get()
		if done(sch) {
			return true
		}
	}
	return false
}

func (s *Scheduler) programmeReply(channelID int, start time.Time, done bool) WriteReply {
	reply := WriteReply{Pending: !done}
	if p, ok := s.snap.find(channelID, start); ok {
		reply.Programme = &p
	}
	return reply
}

// AddActions fills in the actions allowed for a programme.
func (s *Scheduler) AddActions(ctx context.Context, d *Details) error {
	if !d.End.After(s.snap.now()) {
		return nil
	}
	scheduled := d.Status == StatusWillRecord || d.Status == StatusConflict
	switch d.RuleType {
	case RuleNone:
		d.Actions = append(d.Actions, ActionRecordShowing, ActionRecordSeries)
	case RuleSingle:
		// Removing the rule would not stop a recording in progress.
		if d.Status != StatusRecording {
			d.Actions = append(d.Actions, ActionRemoveRule)
		}
	case RuleDontRecord:
		d.Actions = append(d.Actions, ActionRemoveRule)
	case RuleAll, RuleDaily, RuleWeekly, RuleOne:
		if scheduled {
			d.Actions = append(d.Actions, ActionSkip)
		}
	}
	if d.RuleType != RuleAll && d.RuleType != RuleOne {
		return nil
	}
	rule, err := s.writer.Rule(ctx, d.RuleID)
	if err != nil {
		return err
	}
	if isRemovable(rule) {
		d.Actions = append(d.Actions, ActionRemoveRule)
		d.RuleTitle = rule.Title
		d.RuleUpcoming = s.snap.upcomingCount(d.RuleID)
		if rule.SearchType == mythtv.SearchTypePower {
			d.RuleExpression = rule.Description
		}
	}
	return nil
}
