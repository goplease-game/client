package ws

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

// A new match gets a new connection, and so a new ticket, even when the
// previous connection is still open: the player may have chosen another
// party in between, and the game server only reads it from the ticket.
func TestConnectFreshAsksForNewTicket(t *testing.T) {
	var party atomic.Value
	party.Store("first")
	got := make(chan string, 16) //nolint:mnd

	p := NewClientProvider(func(context.Context) (string, error) {
		select {
		case got <- party.Load().(string):
		default:
		}
		return "", nil
	})
	p.SwitchToReal()

	old := p.Get().(*WSClient)
	// Pretend the earlier match left the connection open.
	old.mu.Lock()
	old.status = StatusConnected
	old.mu.Unlock()

	party.Store("second")
	p.ConnectFresh("player")
	t.Cleanup(p.Get().Disconnect)

	if p.Get() == old {
		t.Fatal("ConnectFresh reused the open client")
	}
	if old.Status() != StatusDisconnected {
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
