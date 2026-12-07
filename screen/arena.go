package screen

import (
	"github.com/ebitenui/ebitenui"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// ArenaScreen wraps the arena package's Screen to satisfy the game.Screen interface.
type ArenaScreen struct {
	arena *arena.Screen
}

// NewArenaScreen creates the arena screen for snap, wiring up exit and
// restart transitions depending on whether this is a practice match
// (against the mock client) or a real one against server. practice is the
// player's party in a practice match, which a restart plays again; nil
// for a real match.
func NewArenaScreen(ctx *game.Context, snap ds.GameSnapshot, practice *party.Party) game.Screen {
	ar := arena.NewScreen(snap, ctx.Server.Get())
	if ctx.User != nil {
		ar.PlayerName = ctx.User.Username()
	}
	ar.OnShowUnitDetails = func(u *ds.Unit, gameUI *ebitenui.UI, screenW, screenH int, onClose func()) func() {
		return openArenaUnitDetails(u, gameUI, screenW, screenH, onClose).close
	}
	ar.OnExitScreen = func() game.Screen {
		return NewMainScreen(ctx)
	}

	if practice != nil {
		ar.OnRestartScreen = func() game.Screen {
			return newScenarioScreen(ctx, *practice)
		}
	} else {
		ar.OnRestartScreen = func() game.Screen {
			return NewSearchScreen(ctx, NewMainScreen(ctx))
		}
	}

	s := &ArenaScreen{
		arena: ar,
	}

	return s
}

// Update implements game.Screen by delegating to the underlying arena screen.
func (s *ArenaScreen) Update(g *game.Game) (game.Screen, error) {
	return s.arena.Update(g)
}

// Draw implements game.Screen by delegating to the underlying arena screen.
func (s *ArenaScreen) Draw(screen *ebiten.Image) {
	s.arena.Draw(screen)
}
