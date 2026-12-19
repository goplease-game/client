package ds_test

import (
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
)

// rowBoard is two rows of five cells, with units on the taken ones.
func rowBoard(taken ...ds.HexCoord) ds.Board {
	b := ds.Board{Cells: ds.BoardCells{}}
	for r := range 2 {
		for q := range 5 {
			c := ds.HexCoord{Q: q, R: r}
			b.Cells[c] = &ds.BoardCell{Coord: c}
		}
	}
	for _, c := range taken {
		b.Cells[c].Unit = &ds.Unit{ID: c.String(), Pos: c}
	}
	return b
}

func TestPathGoesAroundUnits(t *testing.T) {
	from, to := ds.HexCoord{Q: 1, R: 0}, ds.HexCoord{Q: 3, R: 0}

	free := rowBoard(from)
	if got, want := free.Path(from, to), []ds.HexCoord{from, {Q: 2, R: 0}, to}; !slices.Equal(got, want) {
		t.Errorf("path on a free board = %v, want %v", got, want)
	}

	blocked := rowBoard(from, ds.HexCoord{Q: 2, R: 0})
	want := []ds.HexCoord{from, {Q: 1, R: 1}, {Q: 2, R: 1}, to}
	if got := blocked.Path(from, to); !slices.Equal(got, want) {
		t.Errorf("path around a unit = %v, want %v", got, want)
	}
}

func TestPathIsNilWhenWalledOff(t *testing.T) {
	from, to := ds.HexCoord{Q: 1, R: 0}, ds.HexCoord{Q: 3, R: 0}
	b := rowBoard(from, ds.HexCoord{Q: 2, R: 0}, ds.HexCoord{Q: 2, R: 1})
	if got := b.Path(from, to); got != nil {
		t.Errorf("path = %v, want none", got)
	}
}

// Every cell offered to move to has a path within the unit's move points.
func TestReachableCellsHavePaths(t *testing.T) {
	from := ds.HexCoord{Q: 1, R: 0}
	b := rowBoard(from, ds.HexCoord{Q: 2, R: 0})
	u := b.Cells[from].Unit
	u.CurrentMP = 3

	cells := u.ReachableCells(b)
	if len(cells) == 0 {
		t.Fatal("no reachable cells")
	}
	for _, to := range cells {
		if steps := len(b.Path(from, to)) - 1; steps < 1 || steps > u.CurrentMP {
			t.Errorf("path to %v takes %d steps, want 1 to %d", to, steps, u.CurrentMP)
		}
	}
}
