package arena

import (
	"slices"

	"github.com/goplease-game/client/ds"
)

// isReachableHex reports whether coord is present in the precomputed reachable list.
func isReachableHex(cells []ds.HexCoord, coord ds.HexCoord) bool {
	return slices.Contains(cells, coord)
}

// moveUnit updates the local board state to reflect a unit moving to to.
// It clears the unit from its current cell and places it on the destination cell.
// The unit's position fields are updated on the copy stored in the destination cell.
// Deploy cells follow the unit: the one it leaves is free again, the one it
// lands on is taken, so the next placement neither paints a stale unit color
// on the old cell nor offers the new one.
func (s *Screen) moveUnit(u *ds.Unit, to ds.HexCoord) {
	if cell := s.board.Cells[u.Pos]; cell != nil {
		cell.Unit = nil
	}
	s.restoreDropZoneCell(u.Pos)

	u.Pos = to
	if cell := s.board.Cells[to]; cell != nil {
		cell.Unit = u
	}
	s.occupySafeZoneCell(to, unitCellColor(u))
}
