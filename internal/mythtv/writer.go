package mythtv

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Writer is the write side of MythTV used by the app, with the rule lookups
// that writes need. It exists only when writes are enabled.
type Writer interface {
	// ProgramRule returns the rule that applies to a programme or, if none
	// does, a new rule for it (ID 0) from the backend's default template.
	ProgramRule(ctx context.Context, chanID int, start time.Time) (Rule, error)
	// Rule returns an existing rule.
	Rule(ctx context.Context, id int) (Rule, error)
	// TemplateRule returns a new rule without a programme from the
	// backend's default template.
	TemplateRule(ctx context.Context) (Rule, error)
	// RecGroups returns the names of the recording groups.
	RecGroups(ctx context.Context) ([]string, error)
	// Rules returns every rule.
	Rules(ctx context.Context) ([]Rule, error)
	// AddRule creates a rule of the given type from a new rule returned by
	// ProgramRule, with its RuleSettings, and returns its ID.
	AddRule(ctx context.Context, rule Rule, typ string) (int, error)
	// AddPowerSearch creates a power search from a new rule returned by
	// TemplateRule, and returns its ID.
	AddPowerSearch(ctx context.Context, rule Rule, typ, title, expression string) (int, error)
	// AddDontRecord creates a don't-record override for one showing of a
	// recurring rule.
	AddDontRecord(ctx context.Context, chanID int, start time.Time) error
	// RemoveRule deletes a rule.
	RemoveRule(ctx context.Context, id int) error
}

// Rule types as MythTV names them.
const (
	RuleTypeSingle     = "Single Record"
	RuleTypeAll        = "Record All"
	RuleTypeDaily      = "Record Daily"
	RuleTypeWeekly     = "Record Weekly"
	RuleTypeOne        = "Record One"
	RuleTypeDontRecord = "Do not Record"
)

// Search types as MythTV names them.
const (
	// SearchTypeNone matches by title.
	SearchTypeNone = "None"
	// SearchTypePower matches by the SQL expression in the description.
	SearchTypePower = "Power Search"
)

// Bits of RuleSettings.Filter: a rule matches only programmes that share
// these with the programme it was made from. The numbers are the IDs in
// MythTV's recordfilter table.
const (
	FilterThisEpisode    = 1 << 6
	FilterThisTime       = 1 << 8
	FilterThisDayAndTime = 1 << 9
	FilterThisChannel    = 1 << 10
)

// RuleSettings are the settings that can be changed in a new rule.
type RuleSettings struct {
	RecGroup    string `json:"RecGroup"`
	Filter      int    `json:"Filter"`
	DupMethod   string `json:"DupMethod"`
	MaxEpisodes int    `json:"MaxEpisodes"`
	MaxNewest   bool   `json:"MaxNewest"`
	// StartOffset and EndOffset are the minutes to start early and end late.
	StartOffset int  `json:"StartOffset"`
	EndOffset   int  `json:"EndOffset"`
	RecPriority int  `json:"RecPriority"`
	AutoExpire  bool `json:"AutoExpire"`
}

// Rule is a recording rule. The raw fields are kept, so that a new rule
// gets every setting of the template, known to this app or not.
type Rule struct {
	ID         int    `json:"Id"`
	Title      string `json:"Title"`
	Type       string `json:"Type"`
	SearchType string `json:"SearchType"`
	// Description is the expression of a power search.
	Description string    `json:"Description"`
	ChanID      int       `json:"ChanId"`
	StartTime   time.Time `json:"StartTime"`
	RuleSettings

	raw map[string]json.RawMessage
}

func (r *Rule) UnmarshalJSON(data []byte) error {
	type fields Rule
	if err := json.Unmarshal(data, (*fields)(r)); err != nil {
		return err
	}
	return json.Unmarshal(data, &r.raw)
}

type ruleReply struct {
	RecRule Rule `json:"RecRule"`
}

type rulesReply struct {
	RecRuleList struct {
		RecRules []Rule `json:"RecRules"`
	} `json:"RecRuleList"`
}

type recGroupsReply struct {
	RecGroupList []string `json:"RecGroupList"`
}

// WriteClient makes the write calls of Writer, and no others.
type WriteClient struct {
	client *Client
}

// NewWriteClient returns a write client using c's backend and timeout.
func NewWriteClient(c *Client) *WriteClient {
	return &WriteClient{client: c}
}

func (w *WriteClient) ProgramRule(ctx context.Context, chanID int, start time.Time) (Rule, error) {
	q := url.Values{}
	q.Set("ChanId", strconv.Itoa(chanID))
	q.Set("StartTime", timeParam(start))
	rule, err := w.getRule(ctx, q)
	if err != nil {
		return Rule{}, err
	}
	// MythTV looks up what airs at that time, not what starts at it.
	if rule.ID == 0 && (rule.ChanID != chanID || !rule.StartTime.Equal(start)) {
		return Rule{}, &Error{Kind: ErrNotFound, Detail: "no programme starts at that time"}
	}
	return rule, nil
}

func (w *WriteClient) Rule(ctx context.Context, id int) (Rule, error) {
	q := url.Values{}
	q.Set("RecordId", strconv.Itoa(id))
	return w.getRule(ctx, q)
}

func (w *WriteClient) TemplateRule(ctx context.Context) (Rule, error) {
	q := url.Values{}
	q.Set("Template", "Default")
	return w.getRule(ctx, q)
}

func (w *WriteClient) RecGroups(ctx context.Context) ([]string, error) {
	reply, err := get[recGroupsReply](ctx, w.client, "Dvr/GetRecGroupList", nil)
	return reply.RecGroupList, err
}

func (w *WriteClient) Rules(ctx context.Context) ([]Rule, error) {
	reply, err := get[rulesReply](ctx, w.client, "Dvr/GetRecordScheduleList", nil)
	return reply.RecRuleList.RecRules, err
}

func (w *WriteClient) getRule(ctx context.Context, q url.Values) (Rule, error) {
	reply, err := get[ruleReply](ctx, w.client, "Dvr/GetRecordSchedule", q)
	if err != nil {
		var e *Error
		if errors.As(err, &e) && strings.Contains(e.Detail, "does not exist") {
			return Rule{}, &Error{Kind: ErrNotFound, Detail: e.Detail}
		}
		return Rule{}, err
	}
	return reply.RecRule, nil
}

// renamedFields are the fields that AddRecordSchedule names differently
// from the GetRecordSchedule reply.
var renamedFields = map[string]string{
	"CallSign": "Station",
	"SubTitle": "Subtitle",
}

func (w *WriteClient) AddRule(ctx context.Context, rule Rule, typ string) (int, error) {
	return w.addRule(ctx, rule, map[string]any{"Type": typ})
}

func (w *WriteClient) AddPowerSearch(ctx context.Context, rule Rule, typ, title, expression string) (int, error) {
	return w.addRule(ctx, rule, map[string]any{
		"Type":        typ,
		"SearchType":  SearchTypePower,
		"Title":       title,
		"Description": expression,
		// More tables for the expression, which is not supported.
		"Subtitle": "",
	})
}

// invalidExpression is how MythTV's error for an expression begins.
const invalidExpression = "Invalid SQL"

// InvalidExpression returns MythTV's message if err is for an invalid
// expression in AddPowerSearch.
func InvalidExpression(err error) (string, bool) {
	var e *Error
	if !errors.As(err, &e) || e.Kind != ErrBackend {
		return "", false
	}
	i := strings.Index(e.Detail, invalidExpression)
	if i < 0 {
		return "", false
	}
	return e.Detail[i:], true
}

// addRule posts a new rule with some fields changed.
func (w *WriteClient) addRule(ctx context.Context, rule Rule, changes map[string]any) (int, error) {
	// The settings go over the raw fields that they were read from.
	settings, err := json.Marshal(rule.RuleSettings)
	if err != nil {
		return 0, err
	}
	fields := maps.Clone(rule.raw)
	if err := json.Unmarshal(settings, &fields); err != nil {
		return 0, err
	}
	params := map[string]any{}
	for name, value := range fields {
		if newName, ok := renamedFields[name]; ok {
			name = newName
		}
		params[name] = value
	}
	delete(params, "Id")
	maps.Copy(params, changes)

	reply, err := w.post(ctx, "Dvr/AddRecordSchedule", params)
	if err != nil {
		return 0, err
	}
	id, err := strconv.Atoi(reply)
	if err != nil || id <= 0 {
		return 0, &Error{Kind: ErrBackend, Detail: fmt.Sprintf("Dvr/AddRecordSchedule: unexpected rule ID %q", reply)}
	}
	return id, nil
}

func (w *WriteClient) AddDontRecord(ctx context.Context, chanID int, start time.Time) error {
	return w.postBool(ctx, "Dvr/AddDontRecordSchedule", map[string]any{
		"ChanId":      chanID,
		"StartTime":   timeParam(start),
		"NeverRecord": false,
	})
}

func (w *WriteClient) RemoveRule(ctx context.Context, id int) error {
	return w.postBool(ctx, "Dvr/RemoveRecordSchedule", map[string]any{"RecordId": id})
}

// postBool is post for calls that reply whether they succeeded.
func (w *WriteClient) postBool(ctx context.Context, path string, params map[string]any) error {
	reply, err := w.post(ctx, path, params)
	if err != nil {
		return err
	}
	if reply != "true" {
		return &Error{Kind: ErrBackend, Detail: fmt.Sprintf("%s: replied %q", path, reply)}
	}
	return nil
}

// post calls a MythTV write endpoint with JSON parameters. The reply is an
// object with one value, e.g. {"uint": 42}, which is returned as a string.
func (w *WriteClient) post(ctx context.Context, path string, params map[string]any) (string, error) {
	data, err := json.Marshal(params)
	if err != nil {
		return "", err
	}
	body, err := w.client.do(ctx, http.MethodPost, path, nil, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	var reply map[string]json.RawMessage
	if err := json.Unmarshal(body, &reply); err != nil {
		return "", &Error{Kind: ErrBackend, Detail: fmt.Sprintf("%s: invalid JSON: %v", path, err)}
	}
	if len(reply) != 1 {
		return "", &Error{Kind: ErrBackend, Detail: fmt.Sprintf("%s: unexpected reply %s", path, body)}
	}
	value := ""
	for _, v := range reply {
		value = strings.Trim(string(v), `"`)
	}
	return value, nil
}
