package crawler

import (
	"cmp"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// minUnexplored is how many cells of floor not seen there are at least where the party has
// not gone on: fewer are but a dark corner, or what a pillar hides.
const minUnexplored = 3

// waysApart is how many cells there are at least between two places where the party has
// not gone on to the same dark part: rocks in a room break its edge up.
const waysApart = 6

// SeenFloor returns how many cells of the level's floor the party has seen.
func (r *Run) SeenFloor() int { return r.seenFloor }

// Unexplored returns the places the party has not gone on from: the floor it has seen
// goes on there to some it has not. There is one cell for each, the last seen on the
// way there. A locked door is none, nor is a secret room not found: neither is floor.
func (r *Run) Unexplored() []ds.HexCoord {
	l := r.Level
	var out []ds.HexCoord
	done := map[ds.HexCoord]bool{}
	for c := range l.Floor {
		if !l.IsFloor(c) || r.seen[c] || done[c] {
			continue
		}
		dark := spread(c, done, func(c ds.HexCoord) bool { return l.IsFloor(c) && !r.seen[c] })
		if len(dark) < minUnexplored {
			continue
		}
		edge := map[ds.HexCoord]bool{}
		for _, d := range dark {
			for _, nb := range d.Neighbors() {
				if l.IsFloor(nb) && r.seen[nb] {
					edge[nb] = true
				}
			}
		}
		// It may be come to from several sides: the widest of those near each other counts.
		var sides [][]ds.HexCoord
		told := map[ds.HexCoord]bool{}
		for e := range edge {
			if !told[e] {
				sides = append(sides, spread(e, told, func(c ds.HexCoord) bool { return edge[c] }))
			}
		}
		slices.SortFunc(sides, func(a, b []ds.HexCoord) int {
			return cmp.Or(len(b)-len(a), byPlace(middleOf(a), middleOf(b)))
		})
		var ways []ds.HexCoord
		for _, side := range sides {
			at := middleOf(side)
			if !slices.ContainsFunc(ways, func(w ds.HexCoord) bool { return grid.Distance(w, at) < waysApart }) {
				ways = append(ways, at)
			}
		}
		out = append(out, ways...)
	}
	slices.SortFunc(out, byPlace)

	return out
}

// spread returns c and the cells one can get to from it over those that is accepts, and
// adds them to done.
func spread(c ds.HexCoord, done map[ds.HexCoord]bool, is func(ds.HexCoord) bool) []ds.HexCoord {
	done[c] = true
	cells := []ds.HexCoord{c}
	for i := 0; i < len(cells); i++ {
		for _, nb := range cells[i].Neighbors() {
			if !done[nb] && is(nb) {
				done[nb] = true
				cells = append(cells, nb)
			}
		}
	}

	return cells
}

// middleOf returns the one of cells that is nearest to all the others.
func middleOf(cells []ds.HexCoord) ds.HexCoord {
	far := func(c ds.HexCoord) int {
		sum := 0
		for _, o := range cells {
			sum += grid.Distance(c, o)
		}

		return sum
	}

	return slices.MinFunc(cells, func(a, b ds.HexCoord) int { return cmp.Or(far(a)-far(b), byPlace(a, b)) })
}

// byPlace orders cells by where they are on the map.
func byPlace(a, b ds.HexCoord) int { return cmp.Or(a.R-b.R, a.Q-b.Q) }
