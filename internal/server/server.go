package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/marquiz/mythtv-webui/internal/guide"
	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

// maxRange limits the time range of one guide request.
const maxRange = 31 * 24 * time.Hour

// Data is what the server needs from the guide snapshot.
type Data interface {
	Guide(from, to time.Time) (guide.GuideReply, error)
	Upcoming() (guide.UpcomingReply, error)
	Details(ctx context.Context, channelID int, start time.Time) (guide.Details, error)
}

// Scheduler makes the changes to recording rules.
type Scheduler interface {
	Record(ctx context.Context, channelID int, start time.Time, typ guide.RuleType, options guide.RecordingOptions) (guide.WriteReply, error)
	// RecordMatching makes a custom rule.
	RecordMatching(ctx context.Context, m guide.RuleMatch, typ guide.RuleType, options guide.RecordingOptions) (guide.WriteReply, error)
	Skip(ctx context.Context, channelID int, start time.Time) (guide.WriteReply, error)
	RemoveRule(ctx context.Context, id int) (guide.WriteReply, error)
	// Actions returns every action that is allowed.
	Actions() []guide.Action
	// AllowsExpressions tells whether users may write expressions.
	AllowsExpressions() bool
	// AddActions fills in the actions allowed for a programme.
	AddActions(ctx context.Context, d *guide.Details) error
	// ProgrammeOptions returns the options for recording a programme, and
	// RuleOptions those for a rule without one.
	ProgrammeOptions(ctx context.Context, channelID int, start time.Time) (guide.OptionsReply, error)
	RuleOptions(ctx context.Context) (guide.OptionsReply, error)
}

// Config configures the server.
type Config struct {
	// Mode is "live" or "replay".
	Mode string
	// NativeURL is the public URL of MythTV's own web app, if any.
	NativeURL string
	Data      Data
	// Scheduler enables writes; without it they are refused.
	Scheduler Scheduler
	// Options tells the UI where to show the recording options.
	Options guide.OptionLayout
	// AllowedHosts are the guide's hostnames. IP addresses and names without a
	// dot are always allowed.
	AllowedHosts []string
	// Login, if set, wraps the server to require a login.
	Login func(http.Handler) http.Handler
}

// Server serves the API.
type Server struct {
	cfg Config
	mux *http.ServeMux
}

// New returns a server for cfg.
func New(cfg Config) *Server {
	s := &Server{cfg: cfg, mux: http.NewServeMux()}

	s.route("GET", "/healthz", handle(s.health))
	s.route("GET", "/api/mode", handle(s.mode))
	s.route("GET", "/api/guide", handle(s.guide))
	s.route("GET", "/api/programmes/{channelId}/{start}", handle(s.details))
	s.route("GET", "/api/upcoming", handle(s.upcoming))
	s.route("GET", "/api/rule-options", handle(s.ruleOptions))

	s.route("POST", "/api/rules", s.write("add rule", s.addRule))
	s.route("DELETE", "/api/rules/{id}", s.write("remove rule", s.removeRule))

	// Anything else under /api is unknown; nothing is forwarded to MythTV.
	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, &apiError{status: http.StatusNotFound, code: guide.ErrorInvalidRequest, msg: "unknown API endpoint"})
	})
	return s
}

// Handle registers an extra handler, e.g. for the SPA.
func (s *Server) Handle(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

// Handler returns the root handler with the hostname check, security headers,
// gzip and request logging.
func (s *Server) Handler() http.Handler {
	var h http.Handler = s.mux
	if s.cfg.Login != nil {
		h = s.cfg.Login(h)
	}
	return logRequests(secureHeaders(gzipResponses(checkHost(s.cfg.AllowedHosts, h))))
}

// route registers h for method and path, and a JSON 405 for other methods.
func (s *Server) route(method, path string, h http.HandlerFunc) {
	s.mux.HandleFunc(method+" "+path, h)
	s.mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", method)
		writeError(w, &apiError{status: http.StatusMethodNotAllowed, code: guide.ErrorInvalidRequest, msg: "method not allowed"})
	})
}

func (s *Server) health(*http.Request) (string, error) {
	return "ok", nil
}

func (s *Server) mode(*http.Request) (guide.Mode, error) {
	mode := guide.Mode{
		Mode:      s.cfg.Mode,
		Actions:   []guide.Action{},
		NativeURL: s.cfg.NativeURL,
		Options:   s.cfg.Options,
	}
	if s.cfg.Scheduler != nil {
		mode.WritesEnabled = true
		mode.Actions = s.cfg.Scheduler.Actions()
	}
	return mode, nil
}

func (s *Server) guide(r *http.Request) (guide.GuideReply, error) {
	from, err := timeParam(r.URL.Query().Get("from"), "from")
	if err != nil {
		return guide.GuideReply{}, err
	}
	to, err := timeParam(r.URL.Query().Get("to"), "to")
	if err != nil {
		return guide.GuideReply{}, err
	}
	if !to.After(from) {
		return guide.GuideReply{}, badRequest("to", "must be after from")
	}
	if to.Sub(from) > maxRange {
		return guide.GuideReply{}, badRequest("to", "range is longer than 31 days")
	}
	return s.cfg.Data.Guide(from, to)
}

// programmeParams parses the parameters that identify a programme.
func programmeParams(id, startTime string) (channelID int, start time.Time, err error) {
	channelID, err = strconv.Atoi(id)
	if err != nil || channelID <= 0 {
		return 0, time.Time{}, badRequest("channelId", "must be a positive integer")
	}
	start, err = timeParam(startTime, "start")
	return channelID, start, err
}

func (s *Server) details(r *http.Request) (guide.Details, error) {
	channelID, start, err := programmeParams(r.PathValue("channelId"), r.PathValue("start"))
	if err != nil {
		return guide.Details{}, err
	}
	d, err := s.cfg.Data.Details(r.Context(), channelID, start)
	if err != nil {
		return guide.Details{}, err
	}
	if s.cfg.Scheduler != nil {
		if err := s.cfg.Scheduler.AddActions(r.Context(), &d); err != nil {
			return guide.Details{}, err
		}
	}
	return d, nil
}

// ruleOptions returns the options for a new rule, for a programme if the
// request names one.
func (s *Server) ruleOptions(r *http.Request) (guide.OptionsReply, error) {
	if s.cfg.Scheduler == nil {
		return guide.OptionsReply{}, errWritesDisabled
	}
	q := r.URL.Query()
	if !q.Has("channelId") && !q.Has("start") {
		return s.cfg.Scheduler.RuleOptions(r.Context())
	}
	channelID, start, err := programmeParams(q.Get("channelId"), q.Get("start"))
	if err != nil {
		return guide.OptionsReply{}, err
	}
	return s.cfg.Scheduler.ProgrammeOptions(r.Context(), channelID, start)
}

func (s *Server) upcoming(*http.Request) (guide.UpcomingReply, error) {
	return s.cfg.Data.Upcoming()
}

// timeParam parses an ISO-8601 (RFC 3339) time parameter.
func timeParam(v, name string) (time.Time, error) {
	if v == "" {
		return time.Time{}, badRequest(name, "missing")
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, badRequest(name, "not an ISO-8601 time")
	}
	return t.UTC(), nil
}

// apiError is an error with its HTTP status.
type apiError struct {
	status int
	code   guide.ErrorCode
	msg    string
	detail string
	// hidden is a detail that is logged but not sent, as it can have internal
	// addresses.
	hidden string
}

func (e *apiError) Error() string {
	return e.msg + ": " + e.detail
}

var errWritesDisabled = &apiError{status: http.StatusForbidden, code: guide.ErrorWritesDisabled, msg: "writes are disabled"}

func badRequest(param, problem string) error {
	return &apiError{status: http.StatusBadRequest, code: guide.ErrorInvalidRequest, msg: "invalid parameter " + param, detail: problem}
}

// toAPIError maps an error to an HTTP status and message.
func toAPIError(err error) *apiError {
	var ae *apiError
	if errors.As(err, &ae) {
		return ae
	}
	var invalid *guide.InvalidOption
	if errors.As(err, &invalid) {
		return &apiError{status: http.StatusBadRequest, code: guide.ErrorInvalidOption, msg: "invalid option " + string(invalid.Option), detail: invalid.Problem}
	}
	var invalidRule guide.InvalidRule
	if errors.As(err, &invalidRule) {
		return &apiError{status: http.StatusBadRequest, code: guide.ErrorInvalidRule, msg: "invalid rule", detail: invalidRule.Error()}
	}
	var notAllowed *guide.NotAllowed
	if errors.As(err, &notAllowed) {
		return &apiError{status: http.StatusConflict, code: notAllowed.Code, msg: notAllowed.Reason, detail: notAllowed.Detail}
	}
	if errors.Is(err, guide.ErrNotLoaded) {
		return &apiError{status: http.StatusServiceUnavailable, code: guide.ErrorNotLoaded, msg: "guide data not loaded yet", detail: err.Error()}
	}
	if kind, ok := mythtv.KindOf(err); ok {
		switch kind {
		case mythtv.ErrNotFound:
			return &apiError{status: http.StatusNotFound, code: guide.ErrorNotFound, msg: "not found", detail: err.Error()}
		case mythtv.ErrLogin:
			return &apiError{status: http.StatusBadGateway, code: guide.ErrorBackendLogin, msg: "MythTV refused the login", detail: err.Error()}
		case mythtv.ErrTimeout:
			return &apiError{status: http.StatusGatewayTimeout, code: guide.ErrorTimeout, msg: "MythTV did not respond in time", detail: err.Error()}
		case mythtv.ErrUnreachable:
			return &apiError{status: http.StatusBadGateway, code: guide.ErrorUnreachable, msg: "MythTV is unreachable", hidden: err.Error()}
		default:
			return &apiError{status: http.StatusBadGateway, code: guide.ErrorBackend, msg: "MythTV returned an error", detail: err.Error()}
		}
	}
	return &apiError{status: http.StatusInternalServerError, code: guide.ErrorInternal, msg: "internal error", hidden: err.Error()}
}

// handle turns a function returning (T, error) into a handler that writes
// T as JSON or the mapped error.
func handle[T any](f func(*http.Request) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := f(r)
		if err != nil {
			writeError(w, toAPIError(err))
			return
		}
		writeJSON(w, http.StatusOK, v)
	}
}

func writeError(w http.ResponseWriter, e *apiError) {
	if e.status >= 500 {
		slog.Warn("request failed", "status", e.status, "error", e.msg, "detail", e.detail+e.hidden)
	}
	writeJSON(w, e.status, guide.ErrorReply{Code: e.code, Error: e.msg, Detail: e.detail})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"code":"internal","error":"internal error","detail":%q}`, err.Error()), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write(data)
}
