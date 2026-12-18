package screen

import (
	"log"

	"github.com/ebitenui/ebitenui"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/config"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/scenario"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// ArenaScreen wraps the arena package's Screen to satisfy the game.Screen interface.
type ArenaScreen struct {
	arena *arena.Screen
}

// practiceGame is a game played locally against the bot: a scenario, with
// the party the player plays it with. A restart plays it again.
type practiceGame struct {
	scenario scenario.Name
	lineup   party.Party
	// challenge is set for a game started from the Challenges screen, which
	// its game menu leads back to.
	challenge bool
}

// NewArenaScreen creates the arena screen for snap, wiring up exit and
// restart transitions depending on whether this is a practice match
// (against the mock client) or a real one against server. practice is the
// game in a practice match, which a restart plays again; nil for a real
// match.
func NewArenaScreen(ctx *game.Context, snap ds.GameSnapshot, practice *practiceGame) game.Screen {
	ar := arena.NewScreen(snap, ctx.Server.Get())
	ar.OnShowUnitDetails = func(u *ds.Unit, gameUI *ebitenui.UI, screenW, screenH int, onClose func()) func() {
		return openArenaUnitDetails(u, gameUI, screenW, screenH, onClose).close
	}
	ar.OnExitScreen = func() game.Screen {
		return NewMainScreen(ctx)
	}

	// A practice match has no arena on the server, so it is sent without one.
	matchID := snap.ArenaID
	if practice != nil {
		matchID = ""
	}
	match := &feedbackMatch{gameLog: ar.GameLog, screenshot: ar.Screenshot}
	ar.OnFeedback = func(gameUI *ebitenui.UI, screenW, screenH int, onClose func()) func() {
		return openFeedback(ctx, contentclient.FeedbackFromMatch, matchID, match, gameUI, screenW, screenH, onClose).close
	}

	if practice != nil {
		ar.OnRestartScreen = func() game.Screen {
			// An offline endless run goes online next time, if it can.
			if practice.scenario == scenario.Endless {
				return NewEndlessStartScreen(ctx, NewMainScreen(ctx))
			}
			return startPractice(ctx, *practice)
		}
		if practice.challenge {
			ar.OnChallengesScreen = func() game.Screen {
				return NewChallengesScreen(ctx, NewMainScreen(ctx))
			}
		}
	} else {
		ar.OnRestartScreen = func() game.Screen {
			if snap.Endless != nil {
				return NewEndlessStartScreen(ctx, NewMainScreen(ctx))
			}
			return NewSearchScreen(ctx, NewMainScreen(ctx))
		}
		watchOnlineMatch(ar, ctx, snap)
	}

	s := &ArenaScreen{
		arena: ar,
	}

	return s
}

// watchOnlineMatch remembers the online match while it lasts, so the player
// can get back into it after the game is closed, and reconnects to it when
// the connection drops mid-match.
func watchOnlineMatch(ar *arena.Screen, ctx *game.Context, snap ds.GameSnapshot) {
	if snap.RejoinToken == "" {
		return // a server without rejoin
	}

	err := config.SetActiveMatch(snap.ArenaID, snap.RejoinToken)
	if err != nil {
		log.Printf("remember the active match: %v", err)
	}

	ar.OnMatchOver = forgetActiveMatch
	ar.OnConnectionLost = func() game.Screen {
		return NewRejoinScreen(ctx, snap.RejoinToken)
	}
}

// Update implements game.Screen by delegating to the underlying arena screen.
func (s *ArenaScreen) Update(g *game.Game) (game.Screen, error) {
	return s.arena.Update(g)
}

// Draw implements game.Screen by delegating to the underlying arena screen.
func (s *ArenaScreen) Draw(screen *ebiten.Image) {
	s.arena.Draw(screen)
}
