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

// An endless enemy can enter a cell the moment the server frees it, while
// the unit that left it is still moving away. The move must not clear the
// newcomer off the cell: it would stand there as an empty cell, which can
// be neither attacked nor seen as an enemy.
func TestMoveKeepsUnitThatEnteredItsStart(t *testing.T) {
	from := ds.HexCoord{Q: 1, R: -4}
	to := ds.HexCoord{Q: 1, R: -3}
	mover := &ds.Unit{ID: "mover", OwnerID: "bot", IsOpponent: true, Pos: from}
	fuse := &ds.Unit{ID: "fuse", OwnerID: "bot", IsOpponent: true}
	board := ds.Board{Cells: ds.BoardCells{
		from: {Unit: mover},
		to:   {},
	}}

	board = arena.MoveWhileEntering(board, mover, fuse, to)

	if got := board.Cells[from].Unit; got != fuse {
		t.Errorf("the cell the mover left holds %v, want the unit that entered it", got)
	}
	if got := board.Cells[to].Unit; got != mover {
		t.Errorf("the mover's new cell holds %v, want the mover", got)
	}
}
