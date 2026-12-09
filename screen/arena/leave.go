package arena

import (
	"time"

	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/ws"
)

// leaveAnswerWait is how long leaving a match waits for the server to
// confirm the surrender before leaving anyway.
const leaveAnswerWait = 2 * time.Second

// leaving is where the player goes once the match they left is over.
type leaving struct {
	// next is the screen to go to; nil closes the game.
	next  func() game.Screen
	since time.Time
}

// leave takes the player out of the match, to next or, when next is nil,
// out of the game. A match still going is surrendered first, so the
// opponent wins at once instead of waiting for the player to come back.
func (s *Screen) leave(next func() game.Screen) {
	if s.matchOver {
		s.finishLeaving(next)
		return
	}
	if s.leavingTo != nil {
		return // already surrendered, waiting for the answer
	}

	s.leavingTo = &leaving{next: next, since: time.Now()}
	s.server.Send(ws.OutMessage{Action: ws.Surrender})
}

// updateLeaving leaves the match without the server's answer when it does
// not come in time, as when the connection is gone.
func (s *Screen) updateLeaving() {
	if s.leavingTo == nil || time.Since(s.leavingTo.since) < leaveAnswerWait {
		return
	}

	// The match is lost anyway: the server ends it when the player does
	// not come back, so there is nothing left to rejoin.
	s.stopTurnTimer()
	if s.OnMatchOver != nil {
		s.OnMatchOver()
	}
	s.finishLeaving(s.leavingTo.next)
}

// finishLeaving goes to next, or closes the game when next is nil.
func (s *Screen) finishLeaving(next func() game.Screen) {
	s.leavingTo = nil
	if next == nil {
		s.exitGame = true
		return
	}
	s.nextScreen = next()
}
