package arena

import (
	"testing"

	"github.com/goplease-game/client/ds"
)

// playOut runs the arena's animations to the end.
func playOut(t *testing.T, s *Screen) {
	t.Helper()
	for range 1000 {
		if len(s.unitMoveAnimQueue) == 0 && len(s.activeFxAnims) == 0 && len(s.delayedActions) == 0 {
			return
		}
		s.updateDelayedActions()
		s.updateMoveAnimations()
		s.updateFxAnims()
	}
	t.Fatal("the animations never end")
}

// An endless enemy enters a cell as soon as the server frees it, which may be
// while the unit that leaves is still seen there. However that unit leaves,
// the cell stays the enemy's: otherwise it can't be targeted.
func TestNewcomerKeepsCellOthersLeave(t *testing.T) {
	a, b := ds.HexCoord{Q: 0, R: 0}, ds.HexCoord{Q: 1, R: 0}
	cell, far := ds.HexCoord{Q: 2, R: 0}, ds.HexCoord{Q: 3, R: 0}

	for _, tc := range []struct {
		name  string
		start ds.HexCoord
		leave func(s *Screen, u *ds.Unit)
	}{
		{name: "teleport", start: cell, leave: func(s *Screen, u *ds.Unit) {
			playShadowStepFx(s, u, far, func() {})
		}},
		{name: "two moves", start: b, leave: func(s *Screen, u *ds.Unit) {
			s.addMoveAnim(s.moveUnitAnim(u, cell))
			s.addMoveAnim(s.moveUnitAnim(u, far))
		}},
		{name: "walk, then teleport", start: a, leave: func(s *Screen, u *ds.Unit) {
			s.addMoveAnim(s.walkUnitAnim(u, cell))
			playShadowStepFx(s, u, far, func() {})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			leaver := &ds.Unit{ID: "leaver", Pos: tc.start}
			newcomer := &ds.Unit{ID: "newcomer", IsOpponent: true, Pos: cell}
			s := &Screen{
				board:      ds.Board{Cells: ds.BoardCells{a: {}, b: {}, cell: {}, far: {}}},
				unitsQueue: []*ds.Unit{leaver, newcomer},
			}
			s.board.Cells[tc.start].Unit = leaver

			tc.leave(s, leaver)
			s.board.Cells[cell].Unit = newcomer
			playOut(t, s)

			want := map[ds.HexCoord]*ds.Unit{cell: newcomer, far: leaver}
			for coord, c := range s.board.Cells {
				if c.Unit != want[coord] {
					t.Errorf("cell %v holds %v, want %v", coord, c.Unit, want[coord])
				}
			}
			if leaver.Pos != far {
				t.Errorf("the unit that left is at %v, want %v", leaver.Pos, far)
			}
		})
	}
}

// A unit may walk onto a cell while the one that teleported off it fades out.
func TestWalkOntoCellBeingTeleportedFrom(t *testing.T) {
	a, cell, far := ds.HexCoord{Q: 1, R: 0}, ds.HexCoord{Q: 2, R: 0}, ds.HexCoord{Q: 3, R: 0}
	walker, leaver := &ds.Unit{ID: "walker", Pos: a}, &ds.Unit{ID: "leaver", Pos: cell}

	s := &Screen{
		board:      ds.Board{Cells: ds.BoardCells{a: {Unit: walker}, cell: {Unit: leaver}, far: {}}},
		unitsQueue: []*ds.Unit{walker, leaver},
	}
	s.addMoveAnim(s.walkUnitAnim(walker, cell))
	for range moveDuration - 5 { // the walker arrives before the fade ends
		s.updateMoveAnimations()
	}
	playShadowStepFx(s, leaver, far, func() {})
	playOut(t, s)

	if got := s.board.Cells[cell].Unit; got != walker {
		t.Errorf("the cell holds %v, want the walker", got)
	}
	if got := s.board.Cells[far].Unit; got != leaver {
		t.Errorf("the far cell holds %v, want the unit that teleported", got)
	}
}
