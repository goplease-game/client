package ws

import (
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/goplease-game/client/ds"
)

const (
	// leaveTimeout is how long LeaveMatch waits for the server before
	// giving up.
	leaveTimeout = 30 * time.Second
	// leaveStatusEvery is how often LeaveMatch looks whether the connection
	// failed.
	leaveStatusEvery = 200 * time.Millisecond
)

// LeaveMatch leaves the online match of rejoinToken, which the player then
// loses, in the background and on a connection of its own, so the screens
// carry on meanwhile. It is best-effort: when the server cannot be reached
// it gives up quietly, and the server ends the match by itself once it
// stops waiting for the player.
func (p *ClientProvider) LeaveMatch(rejoinToken string) {
	go leaveMatch(NewWSClient(p.tickets), rejoinToken, leaveTimeout)
}

// leaveMatch sends the leave request on c and waits for the server's
// answer, a failed connection or the timeout, then disconnects.
func leaveMatch(c Client, rejoinToken string, timeout time.Duration) {
	defer c.Disconnect()

	// Sent messages wait in the outbox until the connection is up.
	c.Send(OutMessage{
		Action: RejoinMatchAction,
		Data:   ds.RejoinMatchPayload{Token: rejoinToken, Abandon: true},
	})
	c.Connect(uuid.New().String())

	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	tick := time.NewTicker(leaveStatusEvery)
	defer tick.Stop()

	for {
		select {
		case msg := <-c.Inbox():
			switch msg.Action {
			case YouLose:
				log.Printf("[ws] left the match")
				return
			case RejoinFailedAction:
				log.Printf("[ws] leave the match: it has already ended")
				return
			case ErrorAction:
				log.Printf("[ws] leave the match: server error: %s", msg.Data)
				return
			}
		case <-tick.C:
			if c.Status() == StatusError {
				log.Printf("[ws] leave the match: no connection to the server")
				return
			}
		case <-deadline.C:
			log.Printf("[ws] leave the match: no answer from the server")
			return
		}
	}
}
