package ws_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/ws"
)

var errNetwork = errors.New("connection refused")

func TestGuestWarning(t *testing.T) {
	tests := []struct {
		name      string
		ticketErr error
		connected string
		want      string
	}{
		{
			name:      "signed in",
			connected: `{"player_id":"p1","username":"leo"}`,
		},
		{
			name:      "guest",
			connected: `{"player_id":"p1"}`,
		},
		{
			name:      "session expired",
			ticketErr: fmt.Errorf("session expired, signed out: %w", contentclient.ErrUnauthorized),
			connected: `{"player_id":"p1"}`,
			want:      "Your session has expired, so you play as a guest. Log in again to play under your name.",
		},
		{
			name:      "account server unreachable",
			ticketErr: fmt.Errorf("get game ticket: %w", errNetwork),
			connected: `{"player_id":"p1"}`,
			want:      "Could not confirm your sign-in with the account server, so you play as a guest.",
		},
		{
			name:      "ticket rejected",
			connected: `{"player_id":"p1","auth_error":"bad signature"}`,
			want:      "The game server did not accept your sign-in, so you play as a guest.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := ws.NewTestClient(func(context.Context) (string, error) {
				return "ticket", tt.ticketErr
			})

			ws.ConnectWithTicket(c, tt.connected)

			if got := c.GuestWarning(); got != tt.want {
				t.Errorf("GuestWarning() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGuestWarningClearedOnReconnect(t *testing.T) {
	fail := true
	c := ws.NewTestClient(func(context.Context) (string, error) {
		if fail {
			return "", contentclient.ErrUnauthorized
		}
		return "ticket", nil
	})

	ws.ConnectWithTicket(c, `{"player_id":"p1"}`)
	if c.GuestWarning() == "" {
		t.Fatal("no warning after a failed ticket")
	}

	fail = false
	ws.ConnectWithTicket(c, `{"player_id":"p1"}`)
	if got := c.GuestWarning(); got != "" {
		t.Errorf("warning kept after a good ticket: %q", got)
	}
}
