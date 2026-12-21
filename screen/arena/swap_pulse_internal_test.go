package arena

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
)

// The pulse marks the active unit. When Translocation swaps it with another
// one, a corpse here, the pulse goes along and leaves the old cell.
func TestPulseFollowsSwappedUnit(t *testing.T) {
	from, to := ds.HexCoord{Q: 0, R: 0}, ds.HexCoord{Q: 1, R: 0}
	caster := &ds.Unit{ID: "caster", Pos: from}
	corpse := &ds.Unit{ID: "corpse", IsDead: true, Pos: to}

	cells := ds.BoardCells{from: {Unit: caster}, to: {Unit: corpse}}
	fromW, toW := ui.NewHexCellWidget(from, cells), ui.NewHexCellWidget(to, cells)
	s := &Screen{
		board:            ds.Board{Cells: cells},
		boardCellWidgets: map[ds.HexCoord]*ui.HexCellWidget{from: fromW, to: toW},
		unitsQueue:       []*ds.Unit{caster},
		activeUnitID:     caster.ID,
		pulseHexWidgets:  []*ui.HexCellWidget{fromW},
	}
	s.addCorpse(corpse)

	playTranslocationFx(s, caster, to, func() {})
	playOut(t, s)

	if len(s.pulseHexWidgets) != 1 || s.pulseHexWidgets[0] != toW {
		at := make([]ds.HexCoord, 0, len(s.pulseHexWidgets))
		for _, w := range s.pulseHexWidgets {
			at = append(at, w.Coord)
		}
		t.Errorf("cells %v pulse, want only %v", at, to)
	}
}
