package ws

import (
	"sync"

	game "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/ds"
)

// ClientProvider owns the active client and allows switching between
// a real WebSocket client and a mock client for practice mode.
// All screens hold a *ClientProvider instead of a Client directly.
type ClientProvider struct {
	mu      sync.Mutex
	current Client
	tickets TicketFunc
}

// NewClientProvider returns a provider with no active client.
// SwitchToReal is called by MainScreen on every entry.
// Real clients use tickets to sign in to the game server; nil means guest.
func NewClientProvider(tickets TicketFunc) *ClientProvider {
	return &ClientProvider{tickets: tickets}
}

// Get returns the current client.
func (p *ClientProvider) Get() Client {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.current
}

// SwitchToReal disconnects the current client if needed and installs a
// fresh WSClient. No-op if already on a real client.
func (p *ClientProvider) SwitchToReal() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, already := p.current.(*WSClient); already {
		return
	}
	if p.current != nil {
		p.current.Disconnect()
	}
	p.current = NewWSClient(p.tickets)
}

// Renew disconnects the current client and installs a fresh WSClient, for
// connecting again after the connection dropped: a WSClient that has been
// disconnected cannot connect again.
func (p *ClientProvider) Renew() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.current != nil {
		p.current.Disconnect()
	}
	p.current = NewWSClient(p.tickets)
}

// ConnectFresh renews the client and connects it, for starting a new
// match. A connection left open from an earlier match is not reused: the
// game server takes who the player is and which party they play from the
// ticket sent when connecting, and the player may have signed in or out or
// chosen another party since.
func (p *ClientProvider) ConnectFresh(playerID string) {
	p.Renew()
	p.Get().Connect(playerID)
}

// SwitchToMock disconnects the current client and installs a MockClient
// backed by the given session and player ID.
func (p *ClientProvider) SwitchToMock(session *game.Session, playerID ds.ID) *MockClient {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.current != nil {
		p.current.Disconnect()
	}
	m := NewMockClient(session, playerID)
	p.current = m
	return m
}
