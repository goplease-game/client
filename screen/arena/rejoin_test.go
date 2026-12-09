package arena_test

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/screen/arena"
)

// Rejoining during placement: a deploy cell the player's unit already
// stands on is taken, so dragging the next unit neither clears it nor
// drops onto it.
func TestRejoinedDeployCellIsTaken(t *testing.T) {
	taken := ds.HexCoord{Q: -3, R: 1}
	free := ds.HexCoord{Q: -3, R: 2}

	board := ds.Board{Cells: ds.BoardCells{
		taken: {IsSafeZone: true, Unit: &ds.Unit{ID: "u1", OwnerID: "me", Name: "Bas", Pos: taken}},
		free:  {IsSafeZone: true},
	}}
	coords := []ds.HexCoord{taken, free}

	if !arena.DeployCellTaken(board, coords, taken) {
		t.Error("the deploy cell under the player's unit is free")
	}
	if arena.DeployCellTaken(board, coords, free) {
		t.Error("an empty deploy cell is taken")
	}
}
