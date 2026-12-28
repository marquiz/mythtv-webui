package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/marquiz/mythtv-webui/internal/auth"
	"github.com/marquiz/mythtv-webui/internal/guide"
)

// maxBody limits the size of a write request.
const maxBody = 4096

var errCrossOrigin = &apiError{status: http.StatusForbidden, code: guide.ErrorCrossOrigin, msg: "cross-origin request"}

// writeFunc makes a write. It returns the parameters for the log, also when
// it fails.
type writeFunc func(ctx context.Context, r *http.Request) (guide.WriteReply, []any, error)

// write returns the handler of a write request, which is refused if writes
// are disabled or if it comes from another site. Every write is logged, with
// the user if there is a login.
func (s *Server) write(action string, f writeFunc) http.HandlerFunc {
	logger := func(r *http.Request) *slog.Logger {
		log := slog.With("action", action)
		if user, ok := auth.UserFrom(r.Context()); ok {
			log = log.With("user", user.Name, "sub", user.Subject)
		}
		return log
	}
	refuse := func(w http.ResponseWriter, r *http.Request, reason *apiError) {
		logger(r).Info("write refused", "reason", reason.msg,
			"method", r.Method, "path", r.URL.Path)
		writeError(w, reason)
	}
	sameOrigin := http.NewCrossOriginProtection()
	return func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.Scheduler == nil {
			refuse(w, r, errWritesDisabled)
			return
		}
		if err := sameOrigin.Check(r); err != nil {
			refuse(w, r, errCrossOrigin)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		// Finish the write, and log its result, even if the client goes away.
		reply, params, err := f(context.WithoutCancel(r.Context()), r)
		log := logger(r).With(params...)
		if err != nil {
			log.Warn("write failed", "error", err)
			writeError(w, toAPIError(err))
			return
		}
		log.Info("write done", "pending", reply.Pending)
		writeJSON(w, http.StatusOK, reply)
	}
}

func (s *Server) addRule(ctx context.Context, r *http.Request) (guide.WriteReply, []any, error) {
	var req guide.RuleRequest
	if err := decodeBody(r, &req); err != nil {
		return guide.WriteReply{}, nil, err
	}
	if req.Match != nil {
		return s.addCustomRule(ctx, req)
	}
	params := []any{"channelId", req.ChannelID, "start", req.Start, "type", req.Type, "options", req.Options}
	if err := checkProgramme(req.ChannelID, req.Start); err != nil {
		return guide.WriteReply{}, params, err
	}
	if req.Type == guide.RuleDontRecord {
		reply, err := s.cfg.Scheduler.Skip(ctx, req.ChannelID, req.Start.UTC())
		return reply, params, err
	}
	if !guide.CanRecord(req.Type) {
		return guide.WriteReply{}, params, badRequest("type", "must be single, all, one or dontRecord")
	}
	reply, err := s.cfg.Scheduler.Record(ctx, req.ChannelID, req.Start.UTC(), req.Type, req.Options)
	return reply, params, err
}

func (s *Server) addCustomRule(ctx context.Context, req guide.RuleRequest) (guide.WriteReply, []any, error) {
	params := []any{"match", req.Match, "type", req.Type, "options", req.Options}
	if req.Match.Kind == guide.MatchExpression && !s.cfg.Scheduler.AllowsExpressions() {
		return guide.WriteReply{}, params, &apiError{status: http.StatusForbidden, code: guide.ErrorExpressionsDisabled, msg: "own expressions are disabled"}
	}
	reply, err := s.cfg.Scheduler.RecordMatching(ctx, *req.Match, req.Type, req.Options)
	return reply, params, err
}

func (s *Server) removeRule(ctx context.Context, r *http.Request) (guide.WriteReply, []any, error) {
	params := []any{"ruleId", r.PathValue("id")}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return guide.WriteReply{}, params, badRequest("id", "must be a positive integer")
	}
	reply, err := s.cfg.Scheduler.RemoveRule(ctx, id)
	return reply, params, err
}

func decodeBody(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return &apiError{status: http.StatusBadRequest, code: guide.ErrorInvalidRequest, msg: "invalid request body", detail: err.Error()}
	}
	return nil
}

func checkProgramme(channelID int, start time.Time) error {
	if channelID <= 0 {
		return badRequest("channelId", "must be a positive integer")
	}
	if start.IsZero() {
		return badRequest("start", "missing")
	}
	return nil
}
