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
	Record(ctx context.Context, channelID int, start time.Time, typ guide.RuleType) (guide.WriteReply, error)
	Skip(ctx context.Context, channelID int, start time.Time) (guide.WriteReply, error)
	RemoveRule(ctx context.Context, id int) (guide.WriteReply, error)
	// AddActions fills in the actions allowed for a programme.
	AddActions(ctx context.Context, d *guide.Details) error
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

	s.route("POST", "/api/recordings", s.write("record", s.record))
	s.route("POST", "/api/skips", s.write("skip", s.skip))
	s.route("DELETE", "/api/rules/{id}", s.write("remove rule", s.removeRule))

	// Anything else under /api is unknown; nothing is forwarded to MythTV.
	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, &apiError{status: http.StatusNotFound, msg: "unknown API endpoint"})
	})
	return s
}

// Handle registers an extra handler, e.g. for the SPA.
func (s *Server) Handle(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

// Handler returns the root handler with gzip and request logging.
func (s *Server) Handler() http.Handler {
	return logRequests(gzipResponses(s.mux))
}

// route registers h for method and path, and a JSON 405 for other methods.
func (s *Server) route(method, path string, h http.HandlerFunc) {
	s.mux.HandleFunc(method+" "+path, h)
	s.mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", method)
		writeError(w, &apiError{status: http.StatusMethodNotAllowed, msg: "method not allowed"})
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
	}
	if s.cfg.Scheduler != nil {
		mode.WritesEnabled = true
		mode.Actions = guide.AllActions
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

func (s *Server) details(r *http.Request) (guide.Details, error) {
	channelID, err := strconv.Atoi(r.PathValue("channelId"))
	if err != nil || channelID <= 0 {
		return guide.Details{}, badRequest("channelId", "must be a positive integer")
	}
	start, err := timeParam(r.PathValue("start"), "start")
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
	msg    string
	detail string
}

func (e *apiError) Error() string {
	return e.msg + ": " + e.detail
}

func badRequest(param, problem string) error {
	return &apiError{status: http.StatusBadRequest, msg: "invalid parameter " + param, detail: problem}
}

// toAPIError maps an error to an HTTP status and message.
func toAPIError(err error) *apiError {
	var ae *apiError
	if errors.As(err, &ae) {
		return ae
	}
	if errors.Is(err, guide.ErrNotAllowed) {
		return &apiError{status: http.StatusConflict, msg: "not possible", detail: err.Error()}
	}
	if errors.Is(err, guide.ErrNotLoaded) {
		return &apiError{status: http.StatusServiceUnavailable, msg: "guide data not loaded yet", detail: err.Error()}
	}
	if kind, ok := mythtv.KindOf(err); ok {
		switch kind {
		case mythtv.ErrNotFound:
			return &apiError{status: http.StatusNotFound, msg: "not found", detail: err.Error()}
		case mythtv.ErrTimeout:
			return &apiError{status: http.StatusGatewayTimeout, msg: "MythTV did not respond in time", detail: err.Error()}
		case mythtv.ErrUnreachable:
			return &apiError{status: http.StatusBadGateway, msg: "MythTV is unreachable", detail: err.Error()}
		default:
			return &apiError{status: http.StatusBadGateway, msg: "MythTV returned an error", detail: err.Error()}
		}
	}
	return &apiError{status: http.StatusInternalServerError, msg: "internal error", detail: err.Error()}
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
		slog.Warn("request failed", "status", e.status, "error", e.msg, "detail", e.detail)
	}
	writeJSON(w, e.status, guide.ErrorReply{Error: e.msg, Detail: e.detail})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"internal error","detail":%q}`, err.Error()), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write(data)
}
