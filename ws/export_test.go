package ws

import (
	"context"
	"encoding/json"
)

// ConnectWithTicket runs what the client does around one connection: it
// asks tickets for a game ticket, then handles the server's connected
// message. Read the outcome with GuestWarning.
func ConnectWithTicket(c *WSClient, connected string) {
	c.ticket(context.Background())
	c.handleConnected(json.RawMessage(connected))
}

// NewTestClient returns a WSClient that gets its game tickets from tickets
// and never dials.
func NewTestClient(tickets TicketFunc) *WSClient {
	return &WSClient{tickets: tickets}
}
