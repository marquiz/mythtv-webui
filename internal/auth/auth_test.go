package auth

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
	"golang.org/x/oauth2"
)

const (
	clientID     = "guide"
	clientSecret = "client-secret"
	loginCode    = "login-code"
)

// provider is a test provider with a token endpoint, which oidctest lacks.
type provider struct {
	*httptest.Server
	key *rsa.PrivateKey
	// signKey signs the ID tokens; it is key unless a test changes it.
	signKey *rsa.PrivateKey
	// claims are changes to the claims of the ID token.
	claims map[string]any
	// login has the parameters that the user was sent to the provider with.
	login url.Values
}

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func newProvider(t *testing.T) *provider {
	t.Helper()
	key := newKey(t)
	p := &provider{key: key, signKey: key, claims: map[string]any{}}
	base := &oidctest.Server{PublicKeys: []oidctest.PublicKey{
		{PublicKey: key.Public(), KeyID: "key", Algorithm: oidc.RS256},
	}}
	mux := http.NewServeMux()
	mux.Handle("/", base)
	mux.HandleFunc("POST /token", p.token)
	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Close)
	base.SetIssuer(p.URL)
	return p
}

func (p *provider) token(w http.ResponseWriter, r *http.Request) {
	id, secret, _ := r.BasicAuth()
	challenge := oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier"))
	if id != clientID || secret != clientSecret || r.FormValue("code") != loginCode ||
		p.login.Get("code_challenge_method") != "S256" || challenge != p.login.Get("code_challenge") {
		http.Error(w, `{"error": "invalid_grant"}`, http.StatusBadRequest)
		return
	}
	claims := map[string]any{
		"iss": p.URL, "aud": clientID, "sub": "user-1", "preferred_username": "alice",
		"nonce": p.login.Get("nonce"),
		"iat":   time.Now().Unix(), "exp": time.Now().Add(time.Minute).Unix(),
	}
	for name, value := range p.claims {
		claims[name] = value
	}
	raw, _ := json.Marshal(claims)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"access_token": "access", "token_type": "Bearer",
		"id_token": oidctest.SignIDToken(p.signKey, "key", oidc.RS256, string(raw)),
	})
}

// browser keeps the session cookie between requests to the app.
type browser struct {
	app    http.Handler
	cookie *http.Cookie
}

func (b *browser) get(path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	if b.cookie != nil {
		r.AddCookie(b.cookie)
	}
	w := httptest.NewRecorder()
	b.app.ServeHTTP(w, r)
	for _, c := range w.Result().Cookies() {
		b.cookie = c
	}
	return w
}

// startLogin goes to the provider, and returns the path of the callback that
// a successful login leads to.
func (b *browser) startLogin(t *testing.T, p *provider) string {
	t.Helper()
	w := b.get("/auth/login")
	if w.Code != http.StatusFound {
		t.Fatalf("login: got %d %s", w.Code, w.Body)
	}
	u, err := url.Parse(w.Header().Get("Location"))
	if err != nil || !strings.HasPrefix(u.String(), p.URL+"/") {
		t.Fatalf("login leads to %v, %v", u, err)
	}
	p.login = u.Query()
	return "/auth/callback?" + url.Values{"code": {loginCode}, "state": {p.login.Get("state")}}.Encode()
}

func (b *browser) wantAPI(t *testing.T, status int) {
	t.Helper()
	if w := b.get("/api/guide"); w.Code != status {
		t.Errorf("API: got %d, want %d", w.Code, status)
	}
}

func wantFailed(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	if w.Code < 400 || !strings.Contains(w.Body.String(), `href="/auth/login"`) {
		t.Errorf("want an error page, got %d %s", w.Code, w.Body)
	}
}

func newApp(t *testing.T, issuer, redirectURL string) (*Auth, *browser) {
	t.Helper()
	a, err := New(Config{IssuerURL: issuer, ClientID: clientID, ClientSecret: clientSecret, RedirectURL: redirectURL})
	if err != nil {
		t.Fatal(err)
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _ := UserFrom(r.Context())
		fmt.Fprintf(w, "user:%s sub:%s", user.Name, user.Subject)
	})
	return a, &browser{app: a.Handler(next)}
}

const redirectURL = "http://guide.example/auth/callback"

func TestLogin(t *testing.T) {
	var log bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)

	p := newProvider(t)
	_, b := newApp(t, p.URL, redirectURL)
	b.wantAPI(t, http.StatusUnauthorized)

	callback := b.startLogin(t, p)
	if got := p.login.Get("redirect_uri"); got != redirectURL {
		t.Errorf("redirect_uri is %q", got)
	}
	if age := b.cookie.MaxAge; age <= 0 || age > 601 {
		t.Errorf("the cookie of a login lasts %d s", age)
	}
	b.wantAPI(t, http.StatusUnauthorized)
	before := *b.cookie

	w := b.get(callback)
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/" {
		t.Fatalf("callback: got %d to %q: %s", w.Code, w.Header().Get("Location"), w.Body)
	}
	b.wantAPI(t, http.StatusOK)
	if days := b.cookie.MaxAge / 86400; days < 29 || days > 30 {
		t.Errorf("the session cookie lasts %d days", days)
	}

	stale := &browser{app: b.app, cookie: &before}
	if before.Value == b.cookie.Value {
		t.Error("the session token did not change at the login")
	}
	stale.wantAPI(t, http.StatusUnauthorized)

	// The same callback again fails, but the user stays signed in.
	wantFailed(t, b.get(callback))
	b.wantAPI(t, http.StatusOK)

	for _, secret := range []string{clientSecret, loginCode, before.Value, b.cookie.Value, "eyJ"} {
		if strings.Contains(log.String(), secret) {
			t.Errorf("%q is in the log: %s", secret, log.String())
		}
	}
	if !strings.Contains(log.String(), "alice") {
		t.Errorf("the login is not in the log: %s", log.String())
	}
}

func TestInvalidIDToken(t *testing.T) {
	for name, claims := range map[string]map[string]any{
		"nonce":    {"nonce": "other"},
		"audience": {"aud": "other"},
		"issuer":   {"iss": "https://other.example"},
		"expired":  {"exp": time.Now().Add(-time.Hour).Unix()},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProvider(t)
			p.claims = claims
			_, b := newApp(t, p.URL, redirectURL)
			wantFailed(t, b.get(b.startLogin(t, p)))
			b.wantAPI(t, http.StatusUnauthorized)
		})
	}
	t.Run("signature", func(t *testing.T) {
		p := newProvider(t)
		p.signKey = newKey(t)
		_, b := newApp(t, p.URL, redirectURL)
		wantFailed(t, b.get(b.startLogin(t, p)))
		b.wantAPI(t, http.StatusUnauthorized)
	})
}

func TestState(t *testing.T) {
	p := newProvider(t)
	_, b := newApp(t, p.URL, redirectURL)
	wantFailed(t, b.get("/auth/callback?code="+loginCode))
	wantFailed(t, b.get("/auth/callback?state=&code="+loginCode))

	// Two tabs: the login that started first fails, the other one works.
	first := b.startLogin(t, p)
	second := b.startLogin(t, p)
	wantFailed(t, b.get(first))
	b.wantAPI(t, http.StatusUnauthorized)
	b.get(second)
	b.wantAPI(t, http.StatusOK)

	// Another browser cannot use the callback.
	other := &browser{app: b.app}
	wantFailed(t, other.get(b.startLogin(t, p)))
	other.wantAPI(t, http.StatusUnauthorized)
}

func TestRefusedByProvider(t *testing.T) {
	p := newProvider(t)
	_, b := newApp(t, p.URL, redirectURL)
	b.startLogin(t, p)
	wantFailed(t, b.get("/auth/callback?error=access_denied&state="+p.login.Get("state")))
	b.wantAPI(t, http.StatusUnauthorized)
}

func TestProviderDown(t *testing.T) {
	p := newProvider(t)
	_, b := newApp(t, p.URL, redirectURL)
	b.get(b.startLogin(t, p))
	p.Close()
	b.wantAPI(t, http.StatusOK)
	other := &browser{app: b.app}
	wantFailed(t, other.get("/auth/login"))
}

func TestProviderDoesNotAnswer(t *testing.T) {
	done := make(chan struct{})
	p := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-done }))
	defer p.Close()
	defer close(done)
	a, b := newApp(t, p.URL, redirectURL)
	a.client.Timeout = 50 * time.Millisecond
	wantFailed(t, b.get("/auth/login"))
}

func TestSessionEnds(t *testing.T) {
	p := newProvider(t)
	a, b := newApp(t, p.URL, redirectURL)
	a.sessions.Lifetime = 200 * time.Millisecond
	b.get(b.startLogin(t, p))
	b.wantAPI(t, http.StatusOK)
	time.Sleep(300 * time.Millisecond)
	b.wantAPI(t, http.StatusUnauthorized)
}

func TestCookie(t *testing.T) {
	p := newProvider(t)
	for redirect, secure := range map[string]bool{redirectURL: false, "https://guide.example/auth/callback": true} {
		_, b := newApp(t, p.URL, redirect)
		callback := b.startLogin(t, p)
		c := b.cookie
		name := "mythtv_guide_session"
		if secure {
			name = "__Host-mythtv_guide_session"
		}
		if c.Name != name || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Secure != secure ||
			c.Path != "/" || c.Domain != "" {
			t.Errorf("%s: unexpected cookie %+v", redirect, c)
		}
		b.get(callback)
		b.wantAPI(t, http.StatusOK)
	}
}

func TestStrictTransportSecurity(t *testing.T) {
	p := newProvider(t)
	for redirect, want := range map[string]string{redirectURL: "", "https://guide.example/auth/callback": "max-age=86400"} {
		_, b := newApp(t, p.URL, redirect)
		for _, path := range []string{"/", "/api/mode", "/auth/login", "/auth/callback"} {
			if got := b.get(path).Header().Get("Strict-Transport-Security"); got != want {
				t.Errorf("%s: %s: got %q, want %q", redirect, path, got, want)
			}
		}
	}
}

// Too many logins are refused without a session or a call to the provider, and
// those who are signed in don't notice.
func TestLoginLimit(t *testing.T) {
	p := newProvider(t)
	a, b := newApp(t, p.URL, redirectURL)
	b.get(b.startLogin(t, p))
	a.logins = limiter{burst: 1, interval: time.Hour}

	other := &browser{app: b.app}
	other.startLogin(t, p)
	p.Close()
	refused := &browser{app: b.app}
	w := refused.get("/auth/login")
	wantFailed(t, w)
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("got %d", w.Code)
	}
	if refused.cookie != nil {
		t.Errorf("unexpected cookie %+v", refused.cookie)
	}
	b.wantAPI(t, http.StatusOK)
}

func TestUser(t *testing.T) {
	p := newProvider(t)
	for claim, want := range map[string]string{"alice": "user:alice sub:user-1", "": "user:user-1 sub:user-1"} {
		p.claims = map[string]any{"preferred_username": claim}
		_, b := newApp(t, p.URL, redirectURL)
		b.get(b.startLogin(t, p))
		if got := b.get("/api/guide").Body.String(); got != want {
			t.Errorf("claim %q: got %q, want %q", claim, got, want)
		}
	}
}

// Only the API needs a login, and only it and the login use the session.
func TestProtectedPaths(t *testing.T) {
	p := newProvider(t)
	_, b := newApp(t, p.URL, redirectURL)
	for path, want := range map[string]int{
		"/": 200, "/assets/index.js": 200, "/healthz": 200,
		"/api/": 401, "/api/mode": 401, "/%61pi/mode": 401, "/auth/other": 404,
	} {
		w := b.get(path)
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", path, w.Code, want)
		}
		if want == 200 && (w.Header().Get("Vary") != "" || len(w.Result().Cookies()) > 0) {
			t.Errorf("%s: unexpected headers %v", path, w.Header())
		}
	}
	// Not in the plain form: redirected to it, or refused.
	for _, path := range []string{"//api/mode", "/x/../api/mode", "/./api/mode"} {
		if w := b.get("http://guide.example" + path); w.Code == http.StatusOK {
			t.Errorf("%s: got %d %s", path, w.Code, w.Body)
		}
	}
}

func TestInvalidRedirectURL(t *testing.T) {
	for _, u := range []string{"", "guide.example/auth/callback", "https://guide.example/", "ftp://guide.example/auth/callback"} {
		if _, err := New(Config{RedirectURL: u}); err == nil {
			t.Errorf("%q: no error", u)
		}
	}
}
