package arena

import (
	"cmp"
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
)

// A foe who joins a battle stood off the board: its cell is added to it, laid
// out with the rest.
func TestOpenCellAddsItToTheBoard(t *testing.T) {
	s := &Screen{board: ds.Board{Cells: ds.BoardCells{}}}
	s.snapshot.OpenBoard = true
	for q := range 3 {
		s.board.Cells[ds.HexCoord{Q: q, R: 1}] = &ds.BoardCell{}
	}
	s.createBoardContainer()
	s.cam.set = true

	c := ds.HexCoord{Q: 0, R: 0}
	s.openCell(c)
	s.openCell(c)
	s.openCell(ds.HexCoord{Q: 1, R: 1}) // on the board already
	if s.board.Cells[c] == nil || s.boardCellWidgets[c] == nil || len(s.boardWidgetRef.Children()) != 4 {
		t.Fatal("the cell is not on the board, or is on it twice")
	}
	if len(s.sortedCells) != 4 || !slices.IsSortedFunc(s.sortedCells, func(a, b *ui.HexCellWidget) int {
		return cmp.Or(cmp.Compare(a.Coord.R, b.Coord.R), cmp.Compare(a.Coord.Q, b.Coord.Q))
	}) {
		t.Fatalf("the board draws %d cells, or out of order", len(s.sortedCells))
	}
	if s.cam.set {
		t.Error("the cells are laid out from the old corner")
	}
}

func TestAdventureGoesOnAfterAnEscape(t *testing.T) {
	s := &Screen{}
	s.handleEscaped([]byte("{}"))
	if !s.Escaped || !s.matchOver || s.continueIn != continueDelay {
		t.Fatal("the battle got away from does not end")
	}
}
