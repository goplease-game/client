package crawler

import (
	"cmp"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// Toward returns where the party is to go to come nearer to c, which it cannot be sent to: c may
// be in the dark, or in a wall. A step on the way has to bring it half a cell nearer at least,
// so it does not go a long way round for little. It never leads down the stairs. ok is
// false if there is nowhere better than where the party is.
func (r *Run) Toward(c ds.HexCoord) (to ds.HexCoord, ok bool) {
	i := slices.IndexFunc(r.stats, func(s Stats) bool { return s.HP > 0 })
	if i < 0 || i >= len(r.heroes) {
		return ds.HexCoord{}, false
	}
	from := r.heroes[i].from()
	cost := func(at ds.HexCoord, steps int) int { return 2*grid.Distance(at, c) + steps } //nolint:mnd
	to, least := from, cost(from, 0)
	for at, n := range stepsFrom(from, func(at ds.HexCoord) bool { return r.CanWalkTo(at) && !r.Level.IsStairs(at) }) {
		if k := cost(at, n); k < least || k == least && at != to && to != from && cmp.Or(at.R-to.R, at.Q-to.Q) < 0 {
			to, least = at, k
		}
	}

	return to, to != from
}

// Noticed returns how many of the packs on the level the party has seen: it
// stops as it sees one more.
func (r *Run) Noticed() int {
	n := 0
	for _, p := range r.packs {
		if p.noticed {
			n++
		}
	}

	return n
}
