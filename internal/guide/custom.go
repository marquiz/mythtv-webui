package guide

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

// Limits of custom rules, in characters.
const (
	minMatchText  = 3
	maxMatchText  = 100
	maxExpression = 1000
)

// InvalidRule is returned for a custom rule that cannot be made.
type InvalidRule string

func (e InvalidRule) Error() string { return string(e) }

// quoteSQL returns s as an SQL string.
func quoteSQL(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// likeEscaper escapes the wildcards of LIKE with "!".
var likeEscaper = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")

// checkText refuses text that cannot be put in an SQL string safely: MythTV
// refuses ";", and "\" may or may not be an escape character.
func checkText(name, s string, low, high int) error {
	n := utf8.RuneCountInString(s)
	if n < low || n > high {
		return InvalidRule(fmt.Sprintf("the %s must have %d to %d characters", name, low, high))
	}
	if strings.ContainsAny(s, `;\`) || strings.ContainsFunc(s, unicode.IsControl) {
		return InvalidRule(fmt.Sprintf(`the %s must not contain ";", "\" or control characters`, name))
	}
	return nil
}

// titleExpression returns the power search expression for titles that start
// with or contain a text, on one channel unless callSign is empty.
func titleExpression(kind MatchKind, text, callSign string) (string, error) {
	if err := checkText("text", text, minMatchText, maxMatchText); err != nil {
		return "", err
	}
	pattern := likeEscaper.Replace(text) + "%"
	if kind == MatchContains {
		pattern = "%" + pattern
	}
	expression := "program.title LIKE " + quoteSQL(pattern) + " ESCAPE '!'"
	if callSign == "" {
		return expression, nil
	}
	if err := checkText("channel's call sign", callSign, 1, maxMatchText); err != nil {
		return "", err
	}
	return expression + " AND channel.callsign = " + quoteSQL(callSign), nil
}

// ownExpression checks an expression written by the user. MythTV checks its
// syntax when the rule is made.
func ownExpression(expression string) (string, error) {
	expression = strings.TrimSpace(expression)
	if expression == "" || utf8.RuneCountInString(expression) > maxExpression {
		return "", InvalidRule(fmt.Sprintf("the expression must have 1 to %d characters", maxExpression))
	}
	if strings.Contains(expression, ";") {
		return "", InvalidRule(`the expression must not contain ";"`)
	}
	return expression, nil
}

// searchFrom returns the name and the expression of a custom rule.
func (s *Scheduler) searchFrom(m RuleMatch) (name, expression string, err error) {
	switch m.Kind {
	case MatchStartsWith, MatchContains:
		callSign := ""
		if m.ChannelID != 0 {
			var ok bool
			if callSign, ok = s.snap.callSign(m.ChannelID); !ok {
				return "", "", InvalidRule("no such channel")
			}
		}
		name = strings.TrimSpace(m.Text)
		expression, err = titleExpression(m.Kind, name, callSign)
		return name, expression, err
	case MatchExpression:
		name = strings.TrimSpace(m.Name)
		if err := checkText("name", name, 1, maxMatchText); err != nil {
			return "", "", err
		}
		expression, err = ownExpression(m.Text)
		return name, expression, err
	}
	return "", "", InvalidRule(fmt.Sprintf("unknown kind of match %q", m.Kind))
}

// AllowsExpressions tells whether rules can have an expression written by
// the user.
func (s *Scheduler) AllowsExpressions() bool {
	return s.allowExpressions
}

// RecordMatching creates a rule for every programme (RuleAll) or any one
// programme (RuleOne) that matches.
func (s *Scheduler) RecordMatching(ctx context.Context, m RuleMatch, typ RuleType, options RecordingOptions) (WriteReply, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if typ != RuleAll && typ != RuleOne {
		return WriteReply{}, InvalidRule("the type must be all or one")
	}
	name, expression, err := s.searchFrom(m)
	if err != nil {
		return WriteReply{}, err
	}
	if err := options.checkNoProgramme(); err != nil {
		return WriteReply{}, err
	}
	if err := s.checkOptions(ctx, options); err != nil {
		return WriteReply{}, err
	}
	rules, err := s.writer.Rules(ctx)
	if err != nil {
		return WriteReply{}, err
	}
	for _, r := range rules {
		if r.SearchType == mythtv.SearchTypePower && strings.TrimSpace(r.Description) == expression {
			return WriteReply{}, &NotAllowed{Code: ErrorRuleExists, Reason: "a rule already records these", Detail: r.Title}
		}
	}

	rule, err := s.writer.TemplateRule(ctx)
	if err != nil {
		return WriteReply{}, err
	}
	options.apply(&rule.RuleSettings, typ)
	// The native UI names power searches like this.
	id, err := s.writer.AddPowerSearch(ctx, rule, recordTypes[typ], name+" (Power Search)", expression)
	if err != nil {
		if message, ok := mythtv.InvalidExpression(err); ok {
			return WriteReply{}, InvalidRule(message)
		}
		return WriteReply{}, err
	}
	// A rule that matches nothing is never in the schedule.
	matches := 0
	s.refreshUntil(ctx, func(sch schedule) bool {
		matches = s.snap.matchCount(id)
		return matches > 0
	})
	return WriteReply{RuleID: id, Matches: &matches, Pending: matches == 0}, nil
}

// logRemoval logs what a removed rule was, so that it can be made again.
func logRemoval(r mythtv.Rule) {
	attrs := []any{"ruleId", r.ID, "title", r.Title, "type", r.Type, "group", r.RecGroup}
	if r.SearchType == mythtv.SearchTypePower {
		attrs = append(attrs, "expression", r.Description)
	}
	slog.Info("removing rule", attrs...)
}
