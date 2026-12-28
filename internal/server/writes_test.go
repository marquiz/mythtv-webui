package server

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/marquiz/mythtv-webui/internal/auth"
	"github.com/marquiz/mythtv-webui/internal/guide"
	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

// template is GetRecordSchedule's reply for a programme without a rule,
// with settings that differ from MythTV's defaults.
const template = `{"RecRule": {"Id": 0, "ParentId": 0, "Inactive": false,
	"Title": "Movie (7)", "SubTitle": "Part 1", "Description": "A film.",
	"Season": 1, "Episode": 2, "Category": "Movie",
	"StartTime": "2026-12-25T16:30:00Z", "EndTime": "2026-12-25T18:00:00Z",
	"SeriesId": "s1", "ProgramId": "p1", "Inetref": null, "ChanId": 1001,
	"CallSign": "Aurora One HD", "FindDay": 6, "FindTime": "18:30:00.000",
	"Type": "Not Recording", "SearchType": "None", "RecPriority": 3,
	"PreferredInput": 2, "StartOffset": 5, "EndOffset": 10,
	"DupMethod": "Subtitle", "DupIn": "Current Recordings",
	"NewEpisOnly": true, "Filter": 4, "RecProfile": "High", "RecGroup": "Films",
	"StorageGroup": "Big", "PlayGroup": "Fast", "AutoExpire": true,
	"MaxEpisodes": 7, "MaxNewest": true, "AutoCommflag": false,
	"AutoTranscode": true, "AutoMetaLookup": false, "AutoUserJob1": true,
	"AutoUserJob2": false, "AutoUserJob3": true, "AutoUserJob4": false,
	"Transcoder": 27, "NextRecording": null, "LastRecorded": null,
	"LastDeleted": null, "AverageDelay": 100, "AutoExtend": "None",
	"SomeFutureSetting": "kept"}}`

// post is a write received by the fake MythTV.
type post struct {
	path   string
	params map[string]any
}

// ruleBackend adds recording rules to mythBackend.
type ruleBackend struct {
	*mythBackend

	mu    sync.Mutex
	rules map[int]map[string]any
	posts []post
	// fail makes every write fail; stuck keeps the schedule unchanged.
	fail, stuck bool
}

func (b *ruleBackend) writes() []post {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.posts)
}

func (b *ruleBackend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if r.Method == "POST" {
		b.serveWrite(w, r)
		return
	}
	switch r.URL.Path {
	case "/Dvr/GetRecordSchedule":
		b.serveRule(w, r)
		return
	case "/Dvr/GetRecordScheduleList":
		rules := slices.Collect(maps.Values(b.rules))
		json.NewEncoder(w).Encode(map[string]any{"RecRuleList": map[string]any{"RecRules": rules}})
		return
	case "/Dvr/GetRecGroupList":
		if b.fail {
			mythError(w, "DATABASE ERROR")
			return
		}
		io.WriteString(w, `{"RecGroupList": ["Default", "Films", "LiveTV", "Series"]}`)
		return
	}
	b.mythBackend.ServeHTTP(w, r)
}

func mythError(w http.ResponseWriter, msg string) {
	w.WriteHeader(http.StatusBadRequest)
	io.WriteString(w, "<HTML><HEAD><TITLE>"+msg+"</TITLE></HEAD></HTML>")
}

func (b *ruleBackend) serveRule(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("Template") != "" {
		io.WriteString(w, `{"RecRule": {"Id": -1, "Type": "Not Recording", "RecGroup": "Default", "EndOffset": 4}}`)
		return
	}
	id, _ := strconv.Atoi(q.Get("RecordId"))
	if id == 0 {
		start, _ := time.Parse(time.RFC3339, q.Get("StartTime"))
		for _, p := range b.upcoming {
			if p.StartTime.Equal(start) && jsonInt(p.Channel.ChanID) == q.Get("ChanId") {
				id = p.Recording.RecordID
			}
		}
	}
	if id == 0 {
		io.WriteString(w, template)
		return
	}
	rule, ok := b.rules[id]
	if !ok {
		mythError(w, "Record ID does not exist.")
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"RecRule": rule})
}

func (b *ruleBackend) serveWrite(w http.ResponseWriter, r *http.Request) {
	var params map[string]any
	if r.Header.Get("Content-Type") == "application/json" {
		json.NewDecoder(r.Body).Decode(&params)
	}
	b.posts = append(b.posts, post{path: r.URL.Path, params: params})
	if b.fail {
		mythError(w, "DATABASE ERROR")
		return
	}
	switch r.URL.Path {
	case "/Dvr/AddRecordSchedule":
		if params["SearchType"] == "Power Search" {
			b.addPowerSearch(w, params)
			return
		}
		if !b.stuck {
			b.rules[50] = map[string]any{"Id": 50, "Type": params["Type"], "SearchType": "None"}
			start, _ := time.Parse(time.RFC3339, params["StartTime"].(string))
			b.upcoming = append(b.upcoming, mythtv.Program{
				StartTime: start, EndTime: start.Add(time.Hour), Title: params["Title"].(string),
				Channel:   &mythtv.Channel{ChanID: int(params["ChanId"].(float64))},
				Recording: &mythtv.Recording{Status: mythtv.StatusWillRecord, RecordID: 50, RecType: mythtv.RecTypeSingle},
			})
		}
		io.WriteString(w, `{"uint": 50}`)
	case "/Dvr/AddDontRecordSchedule":
		for i, p := range b.upcoming {
			if p.StartTime.Format(time.RFC3339) == params["StartTime"] {
				b.upcoming[i].Recording = &mythtv.Recording{
					Status: mythtv.StatusDontRecord, RecordID: 51, RecType: mythtv.RecTypeDontRecord}
			}
		}
		io.WriteString(w, `{"bool": true}`)
	case "/Dvr/RemoveRecordSchedule":
		id := int(params["RecordId"].(float64))
		b.upcoming = slices.DeleteFunc(b.upcoming, func(p mythtv.Program) bool {
			return p.Recording.RecordID == id
		})
		io.WriteString(w, `{"bool": true}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// addPowerSearch makes rule 60. An expression with "bay" matches two
// programmes, and one with "nope" is invalid.
func (b *ruleBackend) addPowerSearch(w http.ResponseWriter, params map[string]any) {
	expression := params["Description"].(string)
	if strings.Contains(expression, "nope") {
		mythError(w, "Invalid SQL Where clause.Unknown column 'nope' in 'WHERE'")
		return
	}
	rule := maps.Clone(params)
	rule["Id"] = 60
	b.rules[60] = rule
	if strings.Contains(expression, "bay") {
		for hour := 16; hour < 18; hour++ {
			start := time.Date(2026, 12, 26, hour, 0, 0, 0, time.UTC)
			b.upcoming = append(b.upcoming, mythtv.Program{
				StartTime: start, EndTime: start.Add(time.Hour), Title: "Granite Bay",
				Channel:   &mythtv.Channel{ChanID: 1001},
				Recording: &mythtv.Recording{Status: mythtv.StatusWillRecord, RecordID: 60, RecType: mythtv.RecTypeAll},
			})
		}
	}
	io.WriteString(w, `{"uint": 60}`)
}

// writeServer starts the app with writes enabled. Tomorrow's "Series" is
// scheduled by rule 20 (Record All), "Weekly" by rule 21 (Record Weekly) and
// "Search" by rule 22 (a Record All power search). Rules 23 and 24 are
// Record One, the latter a power search, and rule 25 is a keyword search.
func writeServer(t *testing.T) (*ruleBackend, string) {
	t.Helper()
	return writeServerWith(t, false, nil)
}

// writeServerWith is writeServer with or without own expressions allowed, and
// with a login if it is not nil.
func writeServerWith(t *testing.T, allowExpressions bool, login func(http.Handler) http.Handler) (*ruleBackend, string) {
	t.Helper()
	backend := &ruleBackend{mythBackend: testBackend(), rules: map[int]map[string]any{
		12: {"Id": 12, "Title": "Evening News", "Type": "Single Record", "SearchType": "None"},
		20: {"Id": 20, "Title": "Series", "Type": "Record All", "SearchType": "None"},
		21: {"Id": 21, "Title": "Weekly", "Type": "Record Weekly", "SearchType": "None"},
		22: {"Id": 22, "Title": "Search (Power Search)", "Type": "Record All", "SearchType": "Power Search",
			"Description": "program.title LIKE 'S%'"},
		23: {"Id": 23, "Title": "Once", "Type": "Record One", "SearchType": "None"},
		24: {"Id": 24, "Title": "Once (Power Search)", "Type": "Record One", "SearchType": "Power Search"},
		25: {"Id": 25, "Title": "Bay (Keyword Search)", "Type": "Record All", "SearchType": "Keyword Search"},
		30: {"Id": 30, "Title": "Default (Template)", "Type": "Recording Template", "SearchType": "None"},
		51: {"Id": 51, "Title": "Series", "Type": "Do not Record", "SearchType": "None"},
	}}
	add := func(hour int, title string, rule int, typ mythtv.RecType) {
		start := time.Date(2026, 12, 26, hour, 0, 0, 0, time.UTC)
		p := mythtv.Program{StartTime: start, EndTime: start.Add(time.Hour), Title: title,
			Recording: &mythtv.Recording{Status: mythtv.StatusWillRecord, RecordID: rule, RecType: typ}}
		backend.channels[0].Programs = append(backend.channels[0].Programs, p)
		p.Channel = &mythtv.Channel{ChanID: 1001}
		backend.upcoming = append(backend.upcoming, p)
	}
	add(10, "Series", 20, mythtv.RecTypeAll)
	add(11, "Series", 20, mythtv.RecTypeAll)
	add(12, "Weekly", 21, mythtv.RecTypeWeekly)
	add(13, "Search", 22, mythtv.RecTypeAll)
	add(14, "Once", 23, mythtv.RecTypeOne)

	mt := httptest.NewServer(backend)
	t.Cleanup(mt.Close)
	client, err := mythtv.NewClient(mt.URL, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	snap := testSnapshot(t, mt.URL, time.Second, true)
	srv := New(Config{Mode: "live", Data: snap, Login: login,
		Scheduler: guide.NewScheduler(mythtv.NewWriteClient(client), snap, time.Millisecond, allowExpressions)})
	app := httptest.NewServer(srv.Handler())
	t.Cleanup(app.Close)
	return backend, app.URL
}

func send(t *testing.T, method, url, body string, header http.Header) response {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	maps.Copy(req.Header, header)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response{status: resp.StatusCode, header: resp.Header, body: data}
}

const movie = `{"channelId": 1001, "start": "2026-12-25T16:30:00Z", "type": "single"}`

func TestRecordKeepsTemplate(t *testing.T) {
	types := map[string]string{"single": "Single Record", "all": "Record All", "one": "Record One"}
	for typ, want := range types {
		backend, url := writeServer(t)
		r := send(t, "POST", url+"/api/rules", strings.Replace(movie, "single", typ, 1), nil)
		if r.status != 200 {
			t.Fatalf("%s: got %d %s", typ, r.status, r.body)
		}
		reply := decode[guide.WriteReply](t, r)
		if reply.Pending || reply.Programme == nil || reply.Programme.Status != guide.StatusWillRecord ||
			reply.Programme.RuleID != 50 {
			t.Errorf("%s: unexpected reply %s", typ, r.body)
		}

		posts := backend.writes()
		if len(posts) != 1 || posts[0].path != "/Dvr/AddRecordSchedule" {
			t.Fatalf("%s: unexpected writes %+v", typ, posts)
		}
		// Every field of the template is posted, with two renamed.
		var tmpl struct{ RecRule map[string]any }
		if err := json.Unmarshal([]byte(template), &tmpl); err != nil {
			t.Fatal(err)
		}
		expected := tmpl.RecRule
		delete(expected, "Id")
		expected["Type"] = want
		expected["Station"] = expected["CallSign"]
		delete(expected, "CallSign")
		expected["Subtitle"] = expected["SubTitle"]
		delete(expected, "SubTitle")
		if !maps.Equal(posts[0].params, expected) {
			t.Errorf("%s: posted\n%v\nwant\n%v", typ, posts[0].params, expected)
		}
	}
}

func TestRecordTwiceCreatesOneRule(t *testing.T) {
	backend, url := writeServer(t)
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	for i := range statuses {
		wg.Go(func() {
			statuses[i] = send(t, "POST", url+"/api/rules", movie, nil).status
		})
	}
	wg.Wait()
	slices.Sort(statuses)
	if !slices.Equal(statuses, []int{200, 409}) {
		t.Errorf("got %v, want 200 and 409", statuses)
	}
	if posts := backend.writes(); len(posts) != 1 {
		t.Errorf("unexpected writes %+v", posts)
	}
}

func TestSkipAndUndo(t *testing.T) {
	backend, url := writeServer(t)
	r := send(t, "POST", url+"/api/rules", `{"channelId": 1001, "start": "2026-12-26T10:00:00Z", "type": "dontRecord"}`, nil)
	reply := decode[guide.WriteReply](t, r)
	if r.status != 200 || reply.Programme == nil || reply.Programme.Status != guide.StatusSkipped {
		t.Fatalf("got %d %s", r.status, r.body)
	}
	posts := backend.writes()
	if len(posts) != 1 || posts[0].path != "/Dvr/AddDontRecordSchedule" ||
		posts[0].params["ChanId"] != 1001.0 || posts[0].params["StartTime"] != "2026-12-26T10:00:00Z" ||
		posts[0].params["NeverRecord"] != false {
		t.Errorf("unexpected writes %+v", posts)
	}

	if r := send(t, "DELETE", url+"/api/rules/51", "", nil); r.status != 200 {
		t.Errorf("undo: got %d %s", r.status, r.body)
	}

	// Without a recurring rule there is nothing to skip.
	for _, start := range []string{"2026-12-25T16:00:00Z", "2026-12-25T16:30:00Z"} {
		r := send(t, "POST", url+"/api/rules", `{"channelId": 1001, "start": "`+start+`", "type": "dontRecord"}`, nil)
		wantError(t, r, 409, "recurring")
	}
	if posts := backend.writes(); len(posts) != 2 {
		t.Errorf("unexpected writes %+v", posts)
	}
}

func TestRemoveRule(t *testing.T) {
	backend, url := writeServer(t)
	// Weekly, keyword search and template rules are left alone.
	for _, id := range []string{"21", "25", "30"} {
		wantError(t, send(t, "DELETE", url+"/api/rules/"+id, "", nil), 409, "MythTV")
	}
	wantError(t, send(t, "DELETE", url+"/api/rules/999", "", nil), 404, "not found")
	wantError(t, send(t, "DELETE", url+"/api/rules/abc", "", nil), 400, "id")
	if posts := backend.writes(); len(posts) != 0 {
		t.Fatalf("unexpected writes %+v", posts)
	}

	for _, id := range []string{"12", "20", "23", "22", "24"} {
		r := send(t, "DELETE", url+"/api/rules/"+id, "", nil)
		if r.status != 200 || decode[guide.WriteReply](t, r).Pending {
			t.Errorf("rule %s: got %d %s", id, r.status, r.body)
		}
	}
	posts := backend.writes()
	if len(posts) != 5 || posts[0].path != "/Dvr/RemoveRecordSchedule" || posts[0].params["RecordId"] != 12.0 ||
		posts[1].params["RecordId"] != 20.0 || posts[2].params["RecordId"] != 23.0 {
		t.Errorf("unexpected writes %+v", posts)
	}
	up := decode[guide.UpcomingReply](t, do(t, "GET", url+"/api/upcoming"))
	if len(up.Recordings) != 1 {
		t.Errorf("unexpected upcoming %+v", up.Recordings)
	}
}

func TestAllowedActions(t *testing.T) {
	_, url := writeServer(t)
	mode := decode[guide.Mode](t, do(t, "GET", url+"/api/mode"))
	if !mode.WritesEnabled || len(mode.Actions) != 5 {
		t.Errorf("unexpected mode %+v", mode)
	}
	for start, want := range map[string][]guide.Action{
		"2026-12-25T16:30:00Z": {guide.ActionRecordShowing, guide.ActionRecordSeries},
		"2026-12-26T10:00:00Z": {guide.ActionSkip, guide.ActionRemoveRule},
		"2026-12-26T12:00:00Z": {guide.ActionSkip},
		"2026-12-26T13:00:00Z": {guide.ActionSkip, guide.ActionRemoveRule},
		"2026-12-26T14:00:00Z": {guide.ActionSkip, guide.ActionRemoveRule},
	} {
		d := decode[guide.Details](t, do(t, "GET", url+"/api/programmes/1001/"+start))
		if !slices.Equal(d.Actions, want) {
			t.Errorf("%s: got %v, want %v", d.Title, d.Actions, want)
		}
		if d.Title == "Series" && (d.RuleTitle != "Series" || d.RuleUpcoming != 2) {
			t.Errorf("unexpected rule %q, %d upcoming", d.RuleTitle, d.RuleUpcoming)
		}
		if (d.Title == "Search") != (d.RuleExpression == "program.title LIKE 'S%'") {
			t.Errorf("%s: unexpected expression %q", d.Title, d.RuleExpression)
		}
	}
}

func TestWriteFailures(t *testing.T) {
	backend, url := writeServer(t)
	backend.fail = true
	wantError(t, send(t, "POST", url+"/api/rules", movie, nil), 502, "DATABASE ERROR")
	backend.fail = false

	// MythTV accepts the rule but does not reschedule in time.
	backend.stuck = true
	r := send(t, "POST", url+"/api/rules", movie, nil)
	if r.status != 200 || !decode[guide.WriteReply](t, r).Pending {
		t.Errorf("got %d %s, want pending", r.status, r.body)
	}
	before := len(backend.writes())

	for body, contains := range map[string]string{
		`nonsense`: "body",
		`{"channelId": 1001, "start": "2026-12-25T16:30:00Z", "type": "weekly"}`: "type",
		`{"channelId": 0, "start": "2026-12-25T16:30:00Z", "type": "all"}`:       "channelId",
		`{"channelId": 1001, "type": "all"}`:                                     "start",
	} {
		wantError(t, send(t, "POST", url+"/api/rules", body, nil), 400, contains)
	}
	// MythTV's reply is for the programme airing then, which starts earlier.
	between := strings.Replace(movie, "16:30", "16:45", 1)
	wantError(t, send(t, "POST", url+"/api/rules", between, nil), 404, "not found")
	cross := http.Header{"Sec-Fetch-Site": {"cross-site"}}
	wantError(t, send(t, "POST", url+"/api/rules", movie, cross), 403, "cross-origin")
	if after := len(backend.writes()); after != before {
		t.Errorf("MythTV received %d more writes", after-before)
	}
}

// The user is in the log of every write, and left out without a login.
func TestWritesAreLoggedWithUser(t *testing.T) {
	signedIn := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), auth.User{Name: "alice", Subject: "user-1"})))
		})
	}
	for user, login := range map[string]func(http.Handler) http.Handler{"alice": signedIn, "": nil} {
		_, url := writeServerWith(t, false, login)
		log := logWrites(t, url)
		for _, msg := range []string{"write done", "write failed", "write refused"} {
			entry := log[msg]
			if entry == nil || entry["action"] != "add rule" {
				t.Errorf("unexpected %q: %v", msg, entry)
			}
			got, found := entry["user"]
			sub, subFound := entry["sub"]
			if user == "" && (found || subFound) {
				t.Errorf("%q has a user without a login: %v, %v", msg, got, sub)
			}
			if user != "" && (got != user || sub != "user-1") {
				t.Errorf("%q has user %v, sub %v, want %s, user-1", msg, got, sub, user)
			}
		}
	}
}

// logWrites makes a write that works, one that fails and one that is refused,
// and returns the log entries by message.
func logWrites(t *testing.T, url string) map[string]map[string]any {
	t.Helper()
	var log bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	send(t, "POST", url+"/api/rules", movie, nil)
	send(t, "POST", url+"/api/rules", "nonsense", nil)
	send(t, "POST", url+"/api/rules", movie, http.Header{"Sec-Fetch-Site": {"cross-site"}})
	slog.SetDefault(old)

	entries := map[string]map[string]any{}
	for line := range strings.Lines(log.String()) {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		entries[entry["msg"].(string)] = entry
	}
	return entries
}

func TestRecordWithOptions(t *testing.T) {
	backend, url := writeServer(t)
	body := `{"channelId": 1001, "start": "2026-12-25T16:30:00Z", "type": "all", "options": {
		"group": "Series", "thisChannel": true, "thisWeekday": false, "repeats": "description",
		"keepAtMost": 0, "startEarly": 0, "endLate": 20, "priority": -1, "autoExpire": false}}`
	if r := send(t, "POST", url+"/api/rules", body, nil); r.status != 200 {
		t.Fatalf("got %d %s", r.status, r.body)
	}
	posts := backend.writes()
	if len(posts) != 1 {
		t.Fatalf("unexpected writes %+v", posts)
	}
	for name, want := range map[string]any{
		"RecGroup": "Series", "Filter": 4.0 + 1024, "DupMethod": "Description", "MaxEpisodes": 0.0,
		"StartOffset": 0.0, "EndOffset": 20.0, "RecPriority": -1.0, "AutoExpire": false,
		// From the template.
		"PlayGroup": "Fast", "SomeFutureSetting": "kept",
	} {
		if got := posts[0].params[name]; got != want {
			t.Errorf("%s: posted %v, want %v", name, got, want)
		}
	}
}

func TestInvalidOptions(t *testing.T) {
	backend, url := writeServer(t)
	for options, contains := range map[string]string{
		`{"group": "Sereis"}`:      "invalid option group",
		`{"group": "LiveTV"}`:      "invalid option group",
		`{"group": ""}`:            "invalid option group",
		`{"repeats": "sometimes"}`: "invalid option repeats",
		`{"keepAtMost": -1}`:       "invalid option keepAtMost",
		`{"keepAtMost": 101}`:      "invalid option keepAtMost",
		`{"startEarly": 61}`:       "invalid option startEarly",
		`{"endLate": -1}`:          "invalid option endLate",
		`{"priority": 500}`:        "invalid option priority",
		`{"priority": "high"}`:     "invalid request body",
	} {
		body := strings.Replace(movie, "}", `, "options": `+options+"}", 1)
		wantError(t, send(t, "POST", url+"/api/rules", body, nil), 400, contains)
	}
	if posts := backend.writes(); len(posts) != 0 {
		t.Errorf("unexpected writes %+v", posts)
	}
}

func TestOptionsEndpoints(t *testing.T) {
	backend, url := writeServer(t)
	groups := []string{"Default", "Films", "Series"}

	r := do(t, "GET", url+"/api/rule-options?channelId=1001&start=2026-12-25T16:30:00Z")
	reply := decode[guide.OptionsReply](t, r)
	d := reply.Defaults
	if r.status != 200 || !slices.Equal(reply.Groups, groups) || *d.Group != "Films" || *d.EndLate != 10 ||
		*d.Repeats != guide.RepeatsSubtitle || *d.KeepAtMost != 7 || !*d.AutoExpire || *d.ThisChannel {
		t.Errorf("got %d %s", r.status, r.body)
	}

	r = do(t, "GET", url+"/api/rule-options")
	reply = decode[guide.OptionsReply](t, r)
	if r.status != 200 || !slices.Equal(reply.Groups, groups) || *reply.Defaults.Group != "Default" ||
		*reply.Defaults.EndLate != 4 {
		t.Errorf("got %d %s", r.status, r.body)
	}

	wantError(t, do(t, "GET", url+"/api/rule-options?channelId=1001&start=2026-12-26T10:00:00Z"), 409, "already")
	wantError(t, do(t, "GET", url+"/api/rule-options?channelId=1001&start=junk"), 400, "start")
	wantError(t, do(t, "GET", url+"/api/rule-options?start=2026-12-25T16:30:00Z"), 400, "channelId")
	backend.fail = true
	wantError(t, do(t, "GET", url+"/api/rule-options"), 502, "DATABASE ERROR")
	if posts := backend.writes(); len(posts) != 0 {
		t.Errorf("unexpected writes %+v", posts)
	}
}

const byTitle = `{"match": {"kind": "startsWith", "text": "Granite bay", "channelId": 1001}, "type": "all",
	"options": {"group": "Series", "keepAtMost": 3}}`

func TestCustomRule(t *testing.T) {
	backend, url := writeServer(t)
	r := send(t, "POST", url+"/api/rules", byTitle, nil)
	reply := decode[guide.WriteReply](t, r)
	if r.status != 200 || reply.RuleID != 60 || reply.Matches == nil || *reply.Matches != 2 || reply.Pending {
		t.Fatalf("got %d %s", r.status, r.body)
	}
	posts := backend.writes()
	if len(posts) != 1 || posts[0].path != "/Dvr/AddRecordSchedule" {
		t.Fatalf("unexpected writes %+v", posts)
	}
	for name, want := range map[string]any{
		"Type": "Record All", "SearchType": "Power Search", "Subtitle": "",
		"Title":       "Granite bay (Power Search)",
		"Description": "program.title LIKE 'Granite bay%' ESCAPE '!' AND channel.callsign = 'ONE'",
		"RecGroup":    "Series", "MaxEpisodes": 3.0,
		// From the template.
		"EndOffset": 4.0,
	} {
		if got := posts[0].params[name]; got != want {
			t.Errorf("%s: posted %v, want %v", name, got, want)
		}
	}
	if id, ok := posts[0].params["Id"]; ok {
		t.Errorf("posted the template's ID %v", id)
	}

	// The same rule again is refused, and it can be removed.
	wantError(t, send(t, "POST", url+"/api/rules", byTitle, nil), 409, "already records")
	if r := send(t, "DELETE", url+"/api/rules/60", "", nil); r.status != 200 {
		t.Errorf("got %d %s", r.status, r.body)
	}
	if posts := backend.writes(); len(posts) != 2 {
		t.Errorf("unexpected writes %+v", posts)
	}
}

func TestCustomRuleWithoutMatches(t *testing.T) {
	_, url := writeServer(t)
	r := send(t, "POST", url+"/api/rules", `{"match": {"kind": "contains", "text": "nothing"}, "type": "one"}`, nil)
	reply := decode[guide.WriteReply](t, r)
	if r.status != 200 || reply.RuleID != 60 || reply.Matches == nil || *reply.Matches != 0 || !reply.Pending {
		t.Errorf("got %d %s", r.status, r.body)
	}
}

func TestInvalidCustomRules(t *testing.T) {
	backend, url := writeServerWith(t, true, nil)
	for body, contains := range map[string]string{
		`{"match": {"kind": "startsWith", "text": "ab"}, "type": "all"}`:                                  "3 to 100",
		`{"match": {"kind": "startsWith", "text": "a;bc"}, "type": "all"}`:                                "must not contain",
		`{"match": {"kind": "startsWith", "text": "abc"}, "type": "single"}`:                              "type",
		`{"match": {"kind": "startsWith", "text": "abc"}}`:                                                "type",
		`{"match": {"kind": "sounds", "text": "abc"}, "type": "all"}`:                                     "unknown kind",
		`{"match": {"kind": "startsWith", "text": "abc", "channelId": 9}, "type": "all"}`:                 "channel",
		`{"match": {"kind": "expression", "text": "1=1"}, "type": "all"}`:                                 "name",
		`{"match": {"kind": "expression", "name": "x", "text": " "}, "type": "all"}`:                      "1 to 1000",
		`{"match": {"kind": "expression", "name": "x", "text": "1; DROP"}, "type": "all"}`:                "must not contain",
		`{"match": {"kind": "contains", "text": "abc"}, "type": "all", "options": {"thisChannel": true}}`: "thisChannel",
		`{"match": {"kind": "contains", "text": "abc"}, "type": "all", "options": {"group": "Sereis"}}`:   "group",
	} {
		wantError(t, send(t, "POST", url+"/api/rules", body, nil), 400, contains)
	}
	if posts := backend.writes(); len(posts) != 0 {
		t.Errorf("unexpected writes %+v", posts)
	}
}

func TestOwnExpressions(t *testing.T) {
	const body = `{"match": {"kind": "expression", "name": "Bays", "text": "program.title LIKE '%bay%'"}, "type": "all"}`
	backend, url := writeServer(t)
	wantError(t, send(t, "POST", url+"/api/rules", body, nil), 403, "own expressions are disabled")
	if posts := backend.writes(); len(posts) != 0 {
		t.Errorf("unexpected writes %+v", posts)
	}

	backend, url = writeServerWith(t, true, nil)
	mode := decode[guide.Mode](t, do(t, "GET", url+"/api/mode"))
	if !slices.Contains(mode.Actions, guide.ActionExpression) {
		t.Errorf("unexpected actions %v", mode.Actions)
	}
	invalid := strings.Replace(body, "program.title", "nope", 1)
	wantError(t, send(t, "POST", url+"/api/rules", invalid, nil), 400, "Unknown column")
	if r := send(t, "POST", url+"/api/rules", body, nil); r.status != 200 {
		t.Errorf("got %d %s", r.status, r.body)
	}
	posts := backend.writes()
	last := posts[len(posts)-1].params
	if last["Title"] != "Bays (Power Search)" || last["Description"] != "program.title LIKE '%bay%'" {
		t.Errorf("unexpected write %+v", last)
	}
}
