// Package contentclient talks to the content server: sign-in, game tickets,
// parties and the leaderboard.
package contentclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"time"

	"github.com/goplease-game/client/config"
	"github.com/shirou/gopsutil/v3/host"
)

const (
	defaultTimeout = 10 * time.Second

	// sessionCookieName is the cookie the content server reads the session token from.
	sessionCookieName = "session"
)

// ErrSignOutUnsupported is returned by SignOut on platforms that cannot send
// the session cookie (the browser build).
var ErrSignOutUnsupported = errors.New("server sign-out is not supported on this platform")

// Client is an HTTP client for the content server API.
type Client struct {
	baseURL string
	cl      *http.Client
}

// New returns a client for the content server from the config.
func New() *Client {
	return &Client{
		baseURL: serverURL(),
		cl: &http.Client{
			Timeout: defaultTimeout,
		},
	}
}

// NewWithURL returns a client for the content server at baseURL, such as
// "http://127.0.0.1:8080".
func NewWithURL(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		cl: &http.Client{
			Timeout: defaultTimeout,
		},
	}
}

// DeviceAuthRequest is a started device authorization flow.
type DeviceAuthRequest struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
}

// User is the signed-in user as the content server returns it.
type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// ConsumeDeviceAuthResult is the state of a device authorization flow. User
// and AuthToken are set once it is approved.
type ConsumeDeviceAuthResult struct {
	Status    DeviceAuthRequestStatus `json:"status"`
	User      *User                   `json:"user,omitempty"`
	AuthToken *string                 `json:"auth_token,omitempty"` //nolint:gosec
}

// CreateDeviceAuthRequest starts a new device authorization flow, returning
// the codes the client needs to poll and the URL to open in a browser.
func (c *Client) CreateDeviceAuthRequest(ctx context.Context) (*DeviceAuthRequest, error) {
	req, err := c.newRequest(ctx, http.MethodPost, "/api/device-auth/code/", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("create device auth request: %w %d", errUnexpectedStatus, resp.StatusCode)
	}

	var out DeviceAuthRequest
	err = json.NewDecoder(resp.Body).Decode(&out)
	if err != nil {
		return nil, err
	}

	return &out, nil
}

// ConsumeDeviceAuthRequest polls the server once with the given device_code.
func (c *Client) ConsumeDeviceAuthRequest(ctx context.Context, deviceCode string) (*ConsumeDeviceAuthResult, error) {
	body, err := json.Marshal(map[string]string{"code": deviceCode})
	if err != nil {
		return nil, err
	}

	req, err := c.newRequest(ctx, http.MethodPost, "/api/device-auth/consume/", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	resp, err := c.cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("consume device auth request: %w %d", errUnexpectedStatus, resp.StatusCode)
	}

	var out ConsumeDeviceAuthResult
	err = json.NewDecoder(resp.Body).Decode(&out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// SignOut invalidates the session identified by token on the server.
//
// The server only exposes sign-out as a web route that reads the session
// from a cookie, so the token is sent as one. On success it redirects (302)
// to "/"; if the session is already gone it renders the sign-in page (200).
// Both mean the session is no longer valid, so both count as success.
// Redirects are not followed, so the status reflects the sign-out itself.
//
// In the browser (js/wasm) a manually set Cookie header is silently dropped
// by fetch, so the request could not carry the session; it is skipped and
// ErrSignOutUnsupported is returned.
func (c *Client) SignOut(ctx context.Context, token string) error {
	if runtime.GOOS == "js" {
		return ErrSignOutUnsupported
	}

	req, err := c.newRequest(ctx, http.MethodGet, "/users/sign-out/", nil)
	if err != nil {
		return err
	}
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})

	noRedirect := *c.cl
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	resp, err := noRedirect.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusFound, http.StatusOK:
		return nil
	default:
		return fmt.Errorf("sign out: %w %d", errUnexpectedStatus, resp.StatusCode)
	}
}

func (c *Client) newRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", userAgent())
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	return req, nil
}

// userAgent builds the User-Agent header for native clients: a
// human-readable string, ready to display as-is on the device-auth
// confirmation page. The server recognizes it by the "goplease-client"
// prefix and passes it through unparsed.
func userAgent() string {
	return "goplease-client on " + clientInfo()
}
func clientInfo() string {
	info, err := host.Info()
	if err != nil {
		return "unknown device"
	}

	return fmt.Sprintf("%s at %s", info.Platform, info.Hostname)
}

func serverURL() string {
	conf := config.Get()
	scheme := "http"
	if conf.ContentServer.Secure {
		scheme = "https"
	}

	return fmt.Sprintf("%s://%s", scheme, conf.ContentServer.Addr)
}
