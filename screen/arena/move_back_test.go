package arena_test

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/screen/arena"
)

// The client moves its unit before the server answers. When the server
// refuses and sends the unit back, the move back arrives while the first
// one still plays: it has to start where the first one ends, or the unit
// is left on both cells.
func TestMoveBackStartsWhereQueuedMoveEnds(t *testing.T) {
	from := ds.HexCoord{Q: 0, R: 0}
	to := ds.HexCoord{Q: 1, R: 0}

	u := &ds.Unit{ID: "shoo", Name: "Shoo", Pos: from}
	board := ds.Board{Cells: ds.BoardCells{from: {Unit: u}, to: {}}}

	firstFrom, backFrom := arena.MoveStarts(board, u, to, from)
	if firstFrom != from {
		t.Errorf("the move starts at %v, want %v", firstFrom, from)
	}
	if backFrom != to {
		t.Errorf("the move back starts at %v, want %v", backFrom, to)
	}
}
