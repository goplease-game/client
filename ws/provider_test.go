package ws_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goplease-game/client/ws"
)

// A new match gets a new connection, and so a new ticket, even when the
// previous connection is still open: the player may have chosen another
// party in between, and the game server only reads it from the ticket.
func TestConnectFreshAsksForNewTicket(t *testing.T) {
	var party atomic.Value
	party.Store("first")
	got := make(chan string, 16) //nolint:mnd

	p := ws.NewClientProvider(func(context.Context) (string, error) {
		select {
		case got <- party.Load().(string):
		default:
		}
		return "", nil
	})
	p.SwitchToReal()

	old := p.Get().(*ws.WSClient)
	// Pretend the earlier match left the connection open.
	ws.SetStatus(old, ws.StatusConnected)

	party.Store("second")
	p.ConnectFresh("player")
	t.Cleanup(p.Get().Disconnect)

	if p.Get() == old {
		t.Fatal("ConnectFresh reused the open client")
	}
	if old.Status() != ws.StatusDisconnected {
		t.Fatalf("old client status %v, want disconnected", old.Status())
	}

	select {
	case ticketParty := <-got:
		if ticketParty != "second" {
			t.Fatalf("ticket asked for with party %q, want %q", ticketParty, "second")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no ticket was asked for")
	}
}
