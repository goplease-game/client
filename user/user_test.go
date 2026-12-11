//go:build !js

package user_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/user"
)

// signedIn returns a user signed in with token "tok", talking to a content
// server that answers every request with status. The persisted session goes
// to a temporary config dir, so the real one is left alone.
func signedIn(t *testing.T, status int) *user.User {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // Linux
	t.Setenv("HOME", dir)            // macOS

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"parties":[],"limit":3}`))
	}))
	t.Cleanup(srv.Close)

	return user.NewSignedIn(contentclient.NewWithURL(srv.URL), "tok", "alice")
}

func TestCheckSessionDropsRejectedSession(t *testing.T) {
	u := signedIn(t, http.StatusUnauthorized)

	u.CheckSessionNow(context.Background(), "tok")

	if u.Status() != user.StatusGuest || u.Token() != "" || u.Username() != "" {
		t.Fatalf("status %v, token %q, username %q; want a guest", u.Status(), u.Token(), u.Username())
	}
	if user.HasPersistedSession() {
		t.Fatal("persisted session was not cleared")
	}
}

func TestCheckSessionKeepsSession(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusInternalServerError} {
		u := signedIn(t, status)

		u.CheckSessionNow(context.Background(), "tok")

		if u.Status() != user.StatusAuthenticated || u.Token() != "tok" {
			t.Fatalf("server answered %d: status %v, token %q; want still signed in", status, u.Status(), u.Token())
		}
	}
}

func TestCheckSessionThrottles(t *testing.T) {
	u := signedIn(t, http.StatusUnauthorized)

	// Just signed in, so there is nothing to check yet.
	u.CheckSession()

	if u.Checking() {
		t.Fatal("CheckSession started a check right after sign-in")
	}
}
