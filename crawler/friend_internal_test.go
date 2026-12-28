package crawler

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// The friend walks after the party wherever it goes, step by step, and stands by it on a cell of
// their own once it stops; on the next level they are there, too.
func TestFriendWalksWithTheParty(t *testing.T) {
	walks := 0
	for seed := range int64(12) {
		r := NewRun(seed, 1+int(seed)%PartySize)
		r.friend, r.packs, r.farm = FoeDonkey, nil, nil
		r.callMate()
		for c := range r.Level.Floor {
			r.seen[c] = true
		}
		for _, room := range r.Level.Rooms {
			if !r.CanWalkTo(room.Center) || r.Level.IsStairs(room.Center) {
				continue
			}
			r.WalkTo(room.Center)
			for n, stood := 0, 0; n < 400*StepTicks && stood < 10*StepTicks; n++ { // a few steps to come up
				was := r.mate.cell
				r.Tick()
				if stood++; r.Walking() {
					stood = 0
				}
				if d := grid.Distance(was, r.mate.cell); d > 1 || !r.Level.IsFloor(r.mate.cell) {
					t.Fatalf("seed %d: the friend goes %d cells at once, to %v", seed, d, r.mate.cell)
				}
			}
			walks++
			last := r.heroes[len(r.heroes)-1].cell
			if r.mate.next != r.mate.cell || !r.mateMayStand(r.mate.cell) || grid.Distance(r.mate.cell, last) > 3 {
				t.Errorf("seed %d: the friend is on %v, heading for %v, the last hero on %v", seed, r.mate.cell, r.mate.next, last)
			}
			r.packs = nil // the avenger, or who else has come
			r.fighting, r.facing = false, -1
		}
		r.enter(2)
		if r.mate.cell == (ds.HexCoord{}) || !r.mateMayStand(r.mate.cell) {
			t.Errorf("seed %d: the friend is on %v of the next level", seed, r.mate.cell)
		}
	}
	if walks < 40 {
		t.Errorf("only %d walks", walks)
	}
}
