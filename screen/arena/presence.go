package arena

import (
	"time"

	"github.com/goplease-game/client/ws"
)

// activitySendInterval is the shortest time between two activity messages
// the client sends while the player uses the mouse or keyboard. The server
// uses them to tell the game log when a player is idling or back.
const activitySendInterval = 2 * time.Second

// presence tracks the player's own activity reports and connection.
type presence struct {
	lastActivitySent time.Time
	// connLost is set once the connection to the server dropped.
	connLost bool
}

// updatePresence reports the player's activity to the server and notices
// when the connection to the server drops. input tells whether the player
// used any input this tick.
func (s *Screen) updatePresence(input bool) {
	p := &s.presence
	// A match the player left is not rejoined: updateLeaving ends it.
	if p.connLost || s.gameOverVisible || s.leavingTo != nil {
		return
	}

	if s.server.Status() == ws.StatusDisconnected {
		p.connLost = true
		s.stopTurnTimer()

		// Reconnect and rejoin the match: the server keeps it waiting.
		if s.OnConnectionLost != nil {
			s.nextScreen = s.OnConnectionLost()
			return
		}

		s.setStatus("Connection to the server was lost")
		s.appendLogEntry(logMessage{
			Time: time.Now(),
			Kind: "system",
			Text: "Connection to the server lost",
		})
		return
	}

	if input && time.Since(p.lastActivitySent) >= activitySendInterval {
		p.lastActivitySent = time.Now()
		s.server.Send(ws.OutMessage{Action: ws.ActivityAction})
	}
}
