package mythtv

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
)

// login keeps a MythTV session for a client that has credentials.
type login struct {
	username, password string

	// mu makes parallel calls log in once.
	mu    sync.Mutex
	token string
}

// UseLogin makes the client log in to MythTV before its first call. Call it
// before using the client.
func (c *Client) UseLogin(username, password string) {
	c.login = &login{username: username, password: password}
}

// sessionToken returns the token of the current session, or logs in if there
// is none or MythTV has rejected it. Without credentials it returns "".
func (c *Client) sessionToken(ctx context.Context, rejected string) (string, error) {
	l := c.login
	if l == nil {
		return "", nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	// Another call may already have replaced the rejected token.
	if l.token != "" && l.token != rejected {
		return l.token, nil
	}
	l.token = ""

	const path = "Myth/LoginUser"
	params, err := json.Marshal(map[string]string{"UserName": l.username, "Password": l.password})
	if err != nil {
		return "", err
	}
	body, err := c.send(ctx, http.MethodPost, path, nil, params, "")
	if err != nil {
		return "", err
	}
	// The reply is not in the errors, as it has the token.
	var reply struct {
		String string `json:"String"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return "", &Error{Kind: ErrBackend, Detail: path + ": invalid JSON"}
	}
	// MythTV answers a wrong password with 200 and no token.
	if reply.String == "" {
		return "", &Error{Kind: ErrLogin, Detail: "wrong username or password"}
	}
	slog.Info("logged in to MythTV", "username", l.username)
	l.token = reply.String
	return l.token, nil
}
