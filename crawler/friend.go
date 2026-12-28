package crawler

import (
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// mate is where the friend from the farm is: they walk after the party, step ticks on the way
// from cell to next, which is cell while they stand.
type mate struct {
	cell, next ds.HexCoord
	step       int
}

// Friend is the one of the farm who goes with the party, fights in all its battles as they
// like, and wears nothing. Beaten in one, they are back after it.
type Friend struct {
	Foe

	// At is the cell they are on, Next that they are stepping to, T of the way there, 0 to 1.
	At, Next ds.HexCoord
	T        float64
}

// Friend returns who of the farm goes with the party; ok is false if nobody does.
func (r *Run) Friend() (f Friend, ok bool) {
	foe, ok := farmFoe(r.friend)
	if !ok {
		return Friend{}, false
	}
	m := r.mate

	return Friend{Foe: foe, At: m.cell, Next: m.next, T: float64(m.step) / StepTicks}, true
}

// mateWalks reports whether the friend can pass over c. Heroes let them by.
func (r *Run) mateWalks(c ds.HexCoord) bool { return r.thiefWalks(c) && !r.Level.IsStairs(c) }

// mateSpot returns the free cell nearest to the last of the heroes, for the friend to stand on.
func (r *Run) mateSpot() (c ds.HexCoord, ok bool) {
	free := nearest(r.heroes[len(r.heroes)-1].cell, 1, r.Level.IsFloor, r.mateMayStand)
	if len(free) == 0 {
		return c, false
	}

	return free[0], true
}

// mateMayStand reports whether the friend is in nobody's way on c.
func (r *Run) mateMayStand(c ds.HexCoord) bool {
	return r.vacant(c) && !slices.ContainsFunc(r.heroes, func(w walker) bool { return w.end() == c })
}

// callMate has the friend stand by the party at once.
func (r *Run) callMate() {
	if r.friend == "" || len(r.heroes) == 0 {
		return
	}
	c, ok := r.mateSpot()
	if !ok {
		c = r.heroes[len(r.heroes)-1].cell
	}
	r.mate = mate{cell: c, next: c}
}

// moveMate has the friend go on for a tick: after the last of the heroes while the party walks,
// and to a cell of their own by it once it stands.
func (r *Run) moveMate() {
	if r.friend == "" || len(r.heroes) == 0 {
		return
	}
	m := &r.mate
	if m.next != m.cell {
		if m.step++; m.step < StepTicks {
			return
		}
		m.cell, m.step = m.next, 0
	}
	last := r.heroes[len(r.heroes)-1].cell
	to := last
	if r.Walking() {
		if grid.Distance(m.cell, last) <= 1 {
			return
		}
	} else {
		spot, ok := r.mateSpot()
		if !ok || r.mateMayStand(m.cell) && grid.Distance(m.cell, last) <= grid.Distance(spot, last) {
			return
		}
		to = spot
	}
	// The heroes may stand where the friend does not go.
	path := FindPath(m.cell, to, func(c ds.HexCoord) bool { return c == to || r.mateWalks(c) })
	if len(path) > 0 {
		m.next = path[0]
	}
}
