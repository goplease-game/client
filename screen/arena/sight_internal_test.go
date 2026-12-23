package arena

import (
	"testing"

	"github.com/goplease-game/client/ds"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/ability"
)

// A foe behind a wall is no target, however near.
func TestNoTargetBehindAWall(t *testing.T) {
	me := &ds.Unit{ID: "me", OwnerID: "me", Pos: ds.HexCoord{}}
	foe := &ds.Unit{ID: "foe", OwnerID: "foe", Pos: ds.HexCoord{Q: 2}}
	s := &Screen{
		activeUnitID: "me",
		unitsQueue:   []*ds.Unit{me, foe},
		board:        ds.Board{Cells: ds.BoardCells{me.Pos: {Unit: me}, foe.Pos: {Unit: foe}}},
	}
	ab := ability.ByID(ability.AdventureHuntersMark)
	if !s.isValidAbilityTarget(ab, foe.Pos) {
		t.Fatal("a foe in sight is no target")
	}
	s.board.Walls = server.Walls{{Q: 1}: true}
	if s.isValidAbilityTarget(ab, foe.Pos) {
		t.Fatal("a foe behind a wall is a target")
	}
}
