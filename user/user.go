// Package user keeps the player's sign-in state and the persisted session.
package user

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/goplease-game/client/content-client"
)

// Status is where the player is in the sign-in flow.
type Status int

// Sign-in states.
const (
	StatusGuest Status = iota
	StatusPendingAuth
	StatusAuthenticated
)

var (
	errLoginTimedOut = errors.New("device auth timed out or was cancelled")
	errNoToken       = errors.New("server approved request but returned no token")
	errNoUser        = errors.New("server approved request but returned no user")
	errLoginDenied   = errors.New("login was denied")
	errLoginExpired  = errors.New("login code expired")
	errBadStatus     = errors.New("unexpected device auth status")
)

const (
	pollInterval    = 5 * time.Second
	deviceAuthTTL   = 10 * time.Minute
	maxPollInterval = 30 * time.Second
	logoutTimeout   = 10 * time.Second
)

// User holds client-side auth state: guest, mid-login, or authenticated.
// Safe for concurrent use — Status()/Username() are read every frame from
// the UI goroutine while StartLogin() polls on its own goroutine.
type User struct {
	mu       sync.RWMutex
	status   Status
	username string
	token    string

	cl         *contentclient.Client
	cancelPoll context.CancelFunc

	// OnAuthError is called on the polling goroutine if login fails or is
	// denied. UI code should set this to show an error and reset to Guest.
	OnAuthError func(err error)

	// OnVerificationURI is called with the browser URL the user should open
	// (e.g. via game.OpenURL). Also receives the human-readable user_code as
	// a fallback for manual entry.
	OnVerificationURI func(uri, userCode string)
}

// Load restores a persisted session token, if any, and returns a User in
// the Authenticated or Guest state accordingly.
func Load(cl *contentclient.Client) *User {
	u := &User{cl: cl, status: StatusGuest}

	token, username, ok := loadPersistedSession()
	if ok {
		u.token = token
		u.username = username
		u.status = StatusAuthenticated
	}

	return u
}

// Status returns the current sign-in state.
func (u *User) Status() Status {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.status
}

// Username returns the signed-in username, or "" for a guest.
func (u *User) Username() string {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.username
}

// Token returns the session token, or "" for a guest.
func (u *User) Token() string {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.token
}

// StartLogin begins the device authorization flow: requests a code pair,
// notifies the caller of the verification URL via OnVerificationURI, and
// starts polling in the background. Safe to call again to retry after a
// failure (cancels any in-flight poll first).
func (u *User) StartLogin() {
	u.mu.Lock()
	if u.cancelPoll != nil {
		u.cancelPoll()
	}
	u.status = StatusPendingAuth
	u.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), deviceAuthTTL)

	u.mu.Lock()
	u.cancelPoll = cancel
	u.mu.Unlock()

	go u.runLogin(ctx)
}

// CancelLogin aborts an in-progress login and returns to the Guest state.
func (u *User) CancelLogin() {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.cancelPoll != nil {
		u.cancelPoll()
		u.cancelPoll = nil
	}
	if u.status == StatusPendingAuth {
		u.status = StatusGuest
	}
}

// GameTicket returns a fresh ticket for connecting to the game server, or ""
// for a guest. Tickets are single-use, so call it before every connection
// attempt.
//
// If the content server rejects the session, it is dropped locally and the
// user becomes a guest, so the UI stops showing them as signed in.
func (u *User) GameTicket(ctx context.Context) (string, error) {
	token := u.Token()
	if token == "" || u.Status() != StatusAuthenticated {
		return "", nil
	}

	ticket, err := u.cl.CreateGameTicket(ctx, token)
	if errors.Is(err, contentclient.ErrUnauthorized) {
		u.dropSession(token)
		return "", fmt.Errorf("session expired, signed out: %w", err)
	}
	if err != nil {
		return "", fmt.Errorf("get game ticket: %w", err)
	}

	return ticket, nil
}

// Logout clears the session, both in memory and in persisted storage, and
// asks the server to invalidate it. The local state is reset immediately;
// the server request is best-effort and runs in the background.
func (u *User) Logout() {
	u.mu.Lock()
	token := u.token
	u.token = ""
	u.username = ""
	u.status = StatusGuest
	u.mu.Unlock()

	clearPersistedSession()

	if token == "" {
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), logoutTimeout)
		defer cancel()

		err := u.cl.SignOut(ctx, token)
		if err != nil && !errors.Is(err, contentclient.ErrSignOutUnsupported) {
			log.Printf("sign out: %v", err)
		}
	}()
}

// dropSession forgets token if it is still the current one. Unlike Logout,
// it does not call the server: the server already considers it invalid.
func (u *User) dropSession(token string) {
	u.mu.Lock()
	if u.token != token {
		u.mu.Unlock()
		return
	}
	u.token = ""
	u.username = ""
	u.status = StatusGuest
	u.mu.Unlock()

	clearPersistedSession()
}

func (u *User) runLogin(ctx context.Context) {
	authReq, err := u.cl.CreateDeviceAuthRequest(ctx)
	if err != nil {
		u.failLogin(fmt.Errorf("start device auth: %w", err))
		return
	}

	if u.OnVerificationURI != nil {
		u.OnVerificationURI(authReq.VerificationURI, authReq.UserCode)
	}

	interval := pollInterval
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			u.failLogin(errLoginTimedOut)
			return
		case <-ticker.C:
		}

		res, err := u.cl.ConsumeDeviceAuthRequest(ctx, authReq.DeviceCode)
		if err != nil {
			// Transient network error — keep polling rather than aborting
			// the whole login on one failed request.
			continue
		}

		switch res.Status {
		case "pending":
			continue
		case "approved":
			if res.AuthToken == nil {
				u.failLogin(errNoToken)
				return
			}
			if res.User == nil {
				u.failLogin(errNoUser)
				return
			}
			u.completeLogin(*res.AuthToken, res.User.Username)
			return
		case "denied":
			u.failLogin(errLoginDenied)
			return
		case "expired":
			u.failLogin(errLoginExpired)
			return
		case "slow_down":
			interval = min(interval*2, maxPollInterval)
			ticker.Reset(interval)
		default:
			u.failLogin(fmt.Errorf("%w: %s", errBadStatus, res.Status))
			return
		}
	}
}

func (u *User) completeLogin(token, username string) {
	persistSession(token, username)

	u.mu.Lock()
	u.token = token
	u.username = username
	u.status = StatusAuthenticated
	u.cancelPoll = nil
	u.mu.Unlock()
}

func (u *User) failLogin(err error) {
	u.mu.Lock()
	u.status = StatusGuest
	u.cancelPoll = nil
	u.mu.Unlock()

	if u.OnAuthError != nil {
		u.OnAuthError(err)
	}
}
