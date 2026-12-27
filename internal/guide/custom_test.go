package guide

import (
	"strings"
	"testing"
)

func TestTitleExpression(t *testing.T) {
	for _, tc := range []struct {
		kind           MatchKind
		text, callSign string
		want           string
	}{
		{MatchStartsWith, "Granite Bay", "", "program.title LIKE 'Granite Bay%' ESCAPE '!'"},
		{MatchContains, "bay", "", "program.title LIKE '%bay%' ESCAPE '!'"},
		{MatchContains, "100% Rock'n'Roll_!", "",
			"program.title LIKE '%100!% Rock''n''Roll!_!!%' ESCAPE '!'"},
		{MatchStartsWith, "Yötä päivää", "", "program.title LIKE 'Yötä päivää%' ESCAPE '!'"},
		{MatchStartsWith, "äöå", "", "program.title LIKE 'äöå%' ESCAPE '!'"},
		{MatchStartsWith, "Bay", "Kid's TV",
			"program.title LIKE 'Bay%' ESCAPE '!' AND channel.callsign = 'Kid''s TV'"},
	} {
		got, err := titleExpression(tc.kind, tc.text, tc.callSign)
		if err != nil || got != tc.want {
			t.Errorf("%q: got %q, %v, want %q", tc.text, got, err, tc.want)
		}
	}

	for _, text := range []string{"", "ab", "äö", "a;bc", `a\bc`, "a\nbc", "a\x00bc", strings.Repeat("a", 101)} {
		if got, err := titleExpression(MatchContains, text, ""); err == nil {
			t.Errorf("%q: got %q, want an error", text, got)
		}
	}
	if got, err := titleExpression(MatchContains, "abc", `A\`); err == nil {
		t.Errorf("got %q, want an error for the call sign", got)
	}
}
