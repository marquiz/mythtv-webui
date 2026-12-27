package mythtv

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// loginBackend is a MythTV that requires a login.
type loginBackend struct {
	mu sync.Mutex
	// token is the valid one; every login makes a new one.
	token  string
	logins int
	// calls are the other requests that were let in, with their bodies.
	calls []string
	// refused counts the requests without a valid token.
	refused int
	// broken makes every token invalid.
	broken bool
}

func (b *loginBackend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	defer b.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	if r.URL.Path == "/Myth/LoginUser" {
		b.logins++
		var params map[string]string
		json.Unmarshal(body, &params)
		token := ""
		if r.Method == http.MethodPost && params["UserName"] == "guide" && params["Password"] == "pass-word" {
			b.token = fmt.Sprintf("session-token-%d", b.logins)
			token = b.token
		}
		json.NewEncoder(w).Encode(map[string]string{"String": token})
		return
	}
	if b.broken || b.token == "" || r.Header.Get("Authorization") != b.token {
		b.refused++
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, "<HTML><HEAD><TITLE>Unauthorized</TITLE></HEAD></HTML>")
		return
	}
	b.calls = append(b.calls, r.Method+" "+r.URL.Path+" "+string(body))
	if r.Method == http.MethodPost {
		io.WriteString(w, `{"bool": true}`)
		return
	}
	io.WriteString(w, `{"ProgramList": {"Programs": []}}`)
}

func (b *loginBackend) endSession() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.token = ""
}

func loginClient(t *testing.T, password string) (*loginBackend, *Client) {
	t.Helper()
	backend := &loginBackend{}
	srv := httptest.NewServer(backend)
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL, 5*time.Second)
	if password != "" {
		c.UseLogin("guide", password)
	}
	return backend, c
}

func TestLogin(t *testing.T) {
	backend, c := loginClient(t, "pass-word")
	ctx := context.Background()
	read := func() {
		t.Helper()
		if _, err := c.UpcomingList(ctx); err != nil {
			t.Error(err)
		}
	}
	read()
	read()
	if backend.logins != 1 {
		t.Errorf("logged in %d times, want 1", backend.logins)
	}

	// An ended session is renewed, and a write is repeated with its body.
	backend.endSession()
	if err := NewWriteClient(c).RemoveRule(ctx, 7); err != nil {
		t.Error(err)
	}
	if backend.logins != 2 || backend.refused != 1 || len(backend.calls) != 3 {
		t.Errorf("got %d logins, %d refused, calls %q", backend.logins, backend.refused, backend.calls)
	}
	if want := `POST /Dvr/RemoveRecordSchedule {"RecordId":7}`; backend.calls[2] != want {
		t.Errorf("got %q, want %q", backend.calls[2], want)
	}
}

func TestParallelCallsLogInOnce(t *testing.T) {
	backend, c := loginClient(t, "pass-word")
	for round := 1; round <= 2; round++ {
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				if _, err := c.UpcomingList(context.Background()); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		if backend.logins != round {
			t.Errorf("round %d: %d logins", round, backend.logins)
		}
		backend.endSession()
	}
}

func TestLoginFailures(t *testing.T) {
	backend, c := loginClient(t, "wrong")
	_, err := c.UpcomingList(context.Background())
	if kind, _ := KindOf(err); kind != ErrLogin {
		t.Errorf("wrong password: got %v", err)
	}
	if backend.logins != 1 || backend.refused != 0 {
		t.Errorf("wrong password: %d logins, %d refused", backend.logins, backend.refused)
	}

	// A new session that is refused too is not retried further.
	backend, c = loginClient(t, "pass-word")
	backend.broken = true
	if _, err := c.UpcomingList(context.Background()); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("repeated 401: got %v", err)
	}
	if backend.logins != 2 || backend.refused != 2 {
		t.Errorf("repeated 401: %d logins, %d refused", backend.logins, backend.refused)
	}

	backend, c = loginClient(t, "")
	if _, err := c.UpcomingList(context.Background()); err == nil {
		t.Error("no credentials: want an error")
	}
	if backend.logins != 0 || backend.refused != 1 {
		t.Errorf("no credentials: %d logins, %d refused", backend.logins, backend.refused)
	}
}

func TestLoginSecretsAreNotLogged(t *testing.T) {
	var log bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)

	errs := ""
	for _, password := range []string{"pass-word", "wrong-word"} {
		backend, c := loginClient(t, password)
		for range 2 {
			if _, err := c.UpcomingList(context.Background()); err != nil {
				errs += err.Error()
			}
			backend.endSession()
		}
	}
	if !strings.Contains(log.String(), "Myth/LoginUser") {
		t.Fatal("the login request is not in the debug log")
	}
	for _, secret := range []string{"pass-word", "wrong-word", "session-token"} {
		if strings.Contains(log.String()+errs, secret) {
			t.Errorf("%q is in the log or an error", secret)
		}
	}
}
