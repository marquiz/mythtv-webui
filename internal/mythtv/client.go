package mythtv

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Reader is the read side of MythTV used by the app. Both the live Client
// and the replay client implement it.
type Reader interface {
	// ProgramGuide returns the visible channels with the programmes that
	// overlap [start, end).
	ProgramGuide(ctx context.Context, start, end time.Time) ([]Channel, error)
	// ProgramDetails returns one programme with full details.
	ProgramDetails(ctx context.Context, chanID int, start time.Time) (Program, error)
	// UpcomingList returns the scheduler's list in every status.
	UpcomingList(ctx context.Context) ([]Program, error)
}

// ErrorKind classifies a failed MythTV call.
type ErrorKind int

const (
	// ErrBackend means MythTV answered with an error.
	ErrBackend ErrorKind = iota
	// ErrUnreachable means MythTV could not be contacted.
	ErrUnreachable
	// ErrTimeout means MythTV did not answer in time.
	ErrTimeout
	// ErrNotFound means the requested item does not exist.
	ErrNotFound
	// ErrLogin means MythTV refused the username or password.
	ErrLogin
)

// Error is returned by every failed MythTV call.
type Error struct {
	Kind   ErrorKind
	Detail string
	// status is the HTTP status, if MythTV answered with an error.
	status int
}

func (e *Error) Error() string {
	return "mythtv: " + e.Detail
}

// KindOf returns the kind of a MythTV error, and false for other errors.
func KindOf(err error) (ErrorKind, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e.Kind, true
	}
	return 0, false
}

// Client calls the MythTV Services API. Its exported methods make only read
// (GET) calls, apart from the login; see WriteClient for writes.
type Client struct {
	baseURL *url.URL
	timeout time.Duration
	http    *http.Client
	// login is nil without credentials.
	login *login
}

// NewClient returns a client for the backend at baseURL, e.g.
// "http://mythtv.example:6544". Each call is aborted after timeout.
func NewClient(baseURL string, timeout time.Duration) (*Client, error) {
	u, err := url.Parse(baseURL)
	// The errors leave out the URL, as it can have a password.
	if err != nil {
		return nil, errors.New("invalid backend URL: it cannot be parsed")
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("invalid backend URL: it must be like http://mythtv.example:6544")
	}
	return &Client{baseURL: u, timeout: timeout, http: &http.Client{}}, nil
}

// timeParam formats a time as MythTV expects it in query parameters.
func timeParam(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05Z")
}

func (c *Client) ProgramGuide(ctx context.Context, start, end time.Time) ([]Channel, error) {
	q := url.Values{}
	q.Set("StartTime", timeParam(start))
	q.Set("EndTime", timeParam(end))
	q.Set("Details", "false")
	r, err := get[programGuideReply](ctx, c, "Guide/GetProgramGuide", q)
	if err != nil {
		return nil, err
	}
	return r.ProgramGuide.Channels, nil
}

func (c *Client) ProgramDetails(ctx context.Context, chanID int, start time.Time) (Program, error) {
	q := url.Values{}
	q.Set("ChanId", strconv.Itoa(chanID))
	q.Set("StartTime", timeParam(start))
	r, err := get[programDetailsReply](ctx, c, "Guide/GetProgramDetails", q)
	if err != nil {
		return Program{}, err
	}
	// An unknown programme comes back as 200 with every field null.
	if r.Program.StartTime.IsZero() {
		return Program{}, &Error{Kind: ErrNotFound, Detail: "no such programme"}
	}
	return r.Program, nil
}

func (c *Client) UpcomingList(ctx context.Context) ([]Program, error) {
	q := url.Values{}
	q.Set("ShowAll", "true")
	r, err := get[programListReply](ctx, c, "Dvr/GetUpcomingList", q)
	if err != nil {
		return nil, err
	}
	return r.ProgramList.Programs, nil
}

// get calls a MythTV read endpoint and decodes the JSON reply into T.
func get[T any](ctx context.Context, c *Client, path string, q url.Values) (T, error) {
	var out T
	body, err := c.GetRaw(ctx, path, q)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return out, &Error{Kind: ErrBackend, Detail: fmt.Sprintf("%s: invalid JSON: %v", path, err)}
	}
	return out, nil
}

// GetRaw calls a MythTV read endpoint and returns the raw JSON reply.
func (c *Client) GetRaw(ctx context.Context, path string, q url.Values) ([]byte, error) {
	return c.do(ctx, http.MethodGet, path, q, nil)
}

// do calls a MythTV endpoint, with a JSON body if reqBody is set. It is the
// one place for the timeout and the login.
func (c *Client) do(ctx context.Context, method, path string, q url.Values, reqBody []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	token, err := c.sessionToken(ctx, "")
	if err != nil {
		return nil, err
	}
	body, err := c.send(ctx, method, path, q, reqBody, token)
	var e *Error
	if token == "" || !errors.As(err, &e) || e.status != http.StatusUnauthorized {
		return body, err
	}
	// The session has ended. MythTV checks it before running the call, so
	// writes can be repeated too.
	if token, err = c.sessionToken(ctx, token); err != nil {
		return nil, err
	}
	return c.send(ctx, method, path, q, reqBody, token)
}

// send makes one request, with a session token unless it is empty. It is the
// one place for headers and error mapping.
func (c *Client) send(ctx context.Context, method, path string, q url.Values, reqBody []byte, token string) ([]byte, error) {
	u := c.baseURL.JoinPath(path)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		// MythTV expects the bare token, without a scheme.
		req.Header.Set("Authorization", token)
	}
	slog.Debug("mythtv request", "method", req.Method, "path", path, "query", u.RawQuery)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, requestError(ctx, path, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, requestError(ctx, path, err)
	}
	if resp.StatusCode != http.StatusOK {
		detail := fmt.Sprintf("%s: HTTP %d", path, resp.StatusCode)
		if msg := errorMessage(body); msg != "" {
			detail += ": " + msg
		}
		return nil, &Error{Kind: ErrBackend, Detail: detail, status: resp.StatusCode}
	}
	return body, nil
}

// requestError maps a failed request to a timeout or unreachable error.
func requestError(ctx context.Context, path string, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return &Error{Kind: ErrTimeout, Detail: path + ": timed out"}
	}
	return &Error{Kind: ErrUnreachable, Detail: fmt.Sprintf("%s: %v", path, err)}
}

var titleRE = regexp.MustCompile(`(?is)<title>(.*?)</title>`)

// errorMessage extracts the message from MythTV's HTML error page.
func errorMessage(body []byte) string {
	m := titleRE.FindSubmatch(body)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(html.UnescapeString(string(m[1])))
}
