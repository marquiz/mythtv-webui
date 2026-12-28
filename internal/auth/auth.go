// Package auth signs users in with an OpenID Connect provider and keeps
// their sessions in memory.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/marquiz/mythtv-webui/internal/guide"
)

const (
	loginPath    = "/auth/login"
	callbackPath = "/auth/callback"

	// sessionLifetime is how long a user stays signed in.
	sessionLifetime = 30 * 24 * time.Hour
	// loginLifetime is how long a user has for signing in.
	loginLifetime = 10 * time.Minute
	// providerTimeout limits each call to the provider.
	providerTimeout = 10 * time.Second

	// Limits for starting logins, of all users together. Anyone can start one,
	// and each calls the provider and keeps a session for loginLifetime.
	loginBurst    = 20
	loginInterval = time.Second

	// hstsPolicy makes browsers use only HTTPS for a day after each visit. It
	// is short as it affects every port of the hostname.
	hstsPolicy = "max-age=86400"
)

// Keys of the session data. A session with a user is signed in; the others
// are there only during a login.
const (
	userKey     = "user"
	usernameKey = "username"
	stateKey    = "state"
	nonceKey    = "nonce"
	verifierKey = "verifier"
)

// User is a signed-in user.
type User struct {
	// Name is for reading only: it may change, or not be unique.
	Name string
	// Subject identifies the user at the provider.
	Subject string
}

// contextKey is the key of the User in a request's context.
type contextKey struct{}

// WithUser returns a context for a request from the signed-in user.
func WithUser(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, contextKey{}, user)
}

// UserFrom returns the user set with WithUser. There is none when no login is
// configured.
func UserFrom(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(contextKey{}).(User)
	return user, ok
}

// Config is the client registered at the provider.
type Config struct {
	IssuerURL    string
	ClientID     string
	ClientSecret string
	// RedirectURL is the public URL of /auth/callback.
	RedirectURL string
}

// Auth requires a login for the API.
type Auth struct {
	cfg      Config
	sessions *scs.SessionManager
	// hostname is the guide's, from the redirect URL.
	hostname string
	// https tells that the guide is served over HTTPS.
	https bool
	// client makes the calls to the provider.
	client *http.Client
	logins limiter
}

// New returns an Auth for cfg. It does not contact the provider.
func New(cfg Config) (*Auth, error) {
	u, err := url.Parse(cfg.RedirectURL)
	if err != nil {
		return nil, fmt.Errorf("invalid redirect URL: %w", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != callbackPath {
		return nil, fmt.Errorf("invalid redirect URL %q: it must be like https://guide.example%s", cfg.RedirectURL, callbackPath)
	}
	https := u.Scheme == "https"
	sessions := scs.New()
	sessions.Lifetime = sessionLifetime
	sessions.Cookie.Name = "mythtv_guide_session"
	sessions.Cookie.HttpOnly = true
	sessions.Cookie.SameSite = http.SameSiteLaxMode
	sessions.Cookie.Secure = https
	if https {
		// With this prefix, browsers refuse a cookie set by another site of
		// the same domain.
		sessions.Cookie.Name = "__Host-" + sessions.Cookie.Name
	}
	return &Auth{
		cfg:      cfg,
		sessions: sessions,
		hostname: u.Hostname(),
		https:    https,
		client:   &http.Client{Timeout: providerTimeout},
		logins:   limiter{burst: loginBurst, interval: loginInterval},
	}, nil
}

// Hostname returns the guide's hostname. The login works only with it.
func (a *Auth) Hostname() string {
	return a.hostname
}

// Handler adds the login to next, and requires it for everything under
// /api/. The rest, such as the SPA and the health check, stays open.
func (a *Auth) Handler(next http.Handler) http.Handler {
	login := http.NewServeMux()
	login.HandleFunc("GET "+loginPath, a.login)
	login.HandleFunc("GET "+callbackPath, a.callback)

	mux := http.NewServeMux()
	mux.Handle("/auth/", a.sessions.LoadAndSave(login))
	mux.Handle("/api/", a.sessions.LoadAndSave(a.requireUser(next)))
	mux.Handle("/", next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.https {
			w.Header().Set("Strict-Transport-Security", hstsPolicy)
		}
		mux.ServeHTTP(w, r)
	})
}

func (a *Auth) requireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.sessions.Exists(r.Context(), userKey) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(guide.ErrorReply{Code: guide.ErrorLoginRequired, Error: "login required"})
			return
		}
		user := User{
			Name:    a.sessions.GetString(r.Context(), usernameKey),
			Subject: a.sessions.GetString(r.Context(), userKey),
		}
		next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
	})
}

// provider reads the provider's configuration. This is done for each login,
// so that the server starts, and recovers, when the provider is down.
func (a *Auth) provider(ctx context.Context) (*oidc.Provider, *oauth2.Config, error) {
	provider, err := oidc.NewProvider(ctx, a.cfg.IssuerURL)
	if err != nil {
		return nil, nil, err
	}
	return provider, &oauth2.Config{
		ClientID:     a.cfg.ClientID,
		ClientSecret: a.cfg.ClientSecret,
		RedirectURL:  a.cfg.RedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile"},
	}, nil
}

// login starts a new session and sends the user to the provider.
func (a *Auth) login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !a.logins.allow() {
		loginFailed(w, http.StatusTooManyRequests, errors.New("too many logins"))
		return
	}
	ctx := oidc.ClientContext(r.Context(), a.client)
	_, client, err := a.provider(ctx)
	if err != nil {
		loginFailed(w, http.StatusBadGateway, err)
		return
	}
	if err := a.sessions.Destroy(ctx); err != nil {
		loginFailed(w, http.StatusInternalServerError, err)
		return
	}
	state := rand.Text()
	nonce := rand.Text()
	verifier := oauth2.GenerateVerifier()
	a.sessions.Put(ctx, stateKey, state)
	a.sessions.Put(ctx, nonceKey, nonce)
	a.sessions.Put(ctx, verifierKey, verifier)
	a.sessions.SetDeadline(ctx, time.Now().Add(loginLifetime))
	http.Redirect(w, r, client.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), http.StatusFound)
}

// callback finishes the login when the provider sends the user back.
func (a *Auth) callback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ctx := oidc.ClientContext(r.Context(), a.client)

	// On a wrong state the session is kept, as it can be for a login in
	// another tab.
	state := a.sessions.GetString(ctx, stateKey)
	if state == "" || subtle.ConstantTimeCompare([]byte(r.FormValue("state")), []byte(state)) != 1 {
		loginFailed(w, http.StatusBadRequest, errors.New("wrong or missing state"))
		return
	}
	// They are used only once.
	a.sessions.Remove(ctx, stateKey)
	nonce := a.sessions.PopString(ctx, nonceKey)
	verifier := a.sessions.PopString(ctx, verifierKey)

	if r.FormValue("error") != "" {
		loginFailed(w, http.StatusForbidden,
			fmt.Errorf("refused by the provider: %s: %s", r.FormValue("error"), r.FormValue("error_description")))
		return
	}
	token, err := a.exchange(ctx, r.FormValue("code"), nonce, verifier)
	if err != nil {
		loginFailed(w, http.StatusBadGateway, err)
		return
	}
	var claims struct {
		Username string `json:"preferred_username"`
	}
	if err := token.Claims(&claims); err != nil {
		loginFailed(w, http.StatusBadGateway, err)
		return
	}
	username := claims.Username
	if username == "" {
		username = token.Subject
	}
	// The new token gets the full lifetime.
	if err := a.sessions.RenewToken(ctx); err != nil {
		loginFailed(w, http.StatusInternalServerError, err)
		return
	}
	a.sessions.Put(ctx, userKey, token.Subject)
	a.sessions.Put(ctx, usernameKey, username)
	slog.Info("signed in", "user", username, "sub", token.Subject)
	http.Redirect(w, r, "/", http.StatusFound)
}

// exchange gets the ID token for a login code, and verifies it.
func (a *Auth) exchange(ctx context.Context, code, nonce, verifier string) (*oidc.IDToken, error) {
	provider, client, err := a.provider(ctx)
	if err != nil {
		return nil, err
	}
	reply, err := client.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, err
	}
	raw, ok := reply.Extra("id_token").(string)
	if !ok {
		return nil, errors.New("the provider sent no ID token")
	}
	token, err := provider.Verifier(&oidc.Config{ClientID: a.cfg.ClientID}).Verify(ctx, raw)
	if err != nil {
		return nil, err
	}
	if subtle.ConstantTimeCompare([]byte(token.Nonce), []byte(nonce)) != 1 {
		return nil, errors.New("wrong nonce in the ID token")
	}
	return token, nil
}

const failedPage = `<!DOCTYPE html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light dark">
<title>Login failed</title>
<body style="font-family: system-ui, sans-serif; margin: 2rem">
<h1>Login failed</h1>
<p><a href="` + loginPath + `" style="display: inline-block; padding: 12px 0">Try again</a></p>
</body>
</html>
`

// loginFailed shows an error page. It does not restart the login, which could
// go on forever. The reason is only logged.
func loginFailed(w http.ResponseWriter, status int, err error) {
	slog.Warn("login failed", "error", err)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	io.WriteString(w, failedPage)
}
