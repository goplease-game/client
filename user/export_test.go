//go:build !js

package user

import (
	"context"

	contentclient "github.com/goplease-game/client/content-client"
)

// NewSignedIn returns a user signed in as username with token, talking to
// the content server through cl.
func NewSignedIn(cl *contentclient.Client, token, username string) *User {
	u := &User{cl: cl}
	u.completeLogin(token, username)

	return u
}

// CheckSessionNow checks token with the content server right away, as
// CheckSession does in the background.
func (u *User) CheckSessionNow(ctx context.Context, token string) {
	u.checkSession(ctx, token)
}

// Checking reports whether a session check is in flight.
func (u *User) Checking() bool {
	u.mu.RLock()
	defer u.mu.RUnlock()

	return u.checking
}

// HasPersistedSession reports whether a session is saved for the next run.
func HasPersistedSession() bool {
	_, _, ok := loadPersistedSession()

	return ok
}
