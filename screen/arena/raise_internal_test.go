package arena

import (
	"testing"

	"github.com/goplease-game/client/ds"
)

// A corpse raised is one of the queue again, and may fall once more.
func TestRaisedUnitHasItsTurnsBack(t *testing.T) {
	at := ds.HexCoord{Q: 1}
	u := &ds.Unit{ID: "fallen", Pos: at, BaseHP: 10, CurrentHP: 10, BaseAP: 1, BaseMP: 3, IsOpponent: true}
	s := &Screen{
		board:      ds.Board{Cells: ds.BoardCells{at: {Coord: at, Unit: u}}},
		unitsQueue: []*ds.Unit{{ID: "other"}, u},
	}
	for range 2 {
		s.applyStateImmediate(u, ds.ApplyState{ToUnitID: u.ID, IsDead: true})
		if !u.IsDead || len(s.unitsQueue) != 1 {
			t.Fatal("it is not dead")
		}
		hp := 5
		s.applyStateImmediate(s.unitByID(u.ID), ds.ApplyState{ToUnitID: u.ID, Raised: true, SetHP: &hp})
		if u.IsDead || u.CurrentHP != hp || len(s.unitsQueue) != 2 || s.unitsQueue[1] != u || s.corpses[u.ID] != nil || s.board.Cells[at].Unit != u {
			t.Fatalf("raised, it is %+v in a queue of %d", u, len(s.unitsQueue))
		}
	}
}
