package crawler

import (
	"math"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

const (
	// revealTime is how many seconds a cell takes to fade in out of the fog.
	revealTime = 0.3
	// revealDelay is how much later a cell one step further from the hero
	// starts fading in: what the hero sees spreads out from them in a wave.
	revealDelay = 0.035
	// lightSmooth is how quickly a cell's light eases to how lit it should
	// be: in this many seconds it gets about two thirds of the way.
	lightSmooth = 0.12
	// lightSettle is how close to how lit it should be a cell's light
	// snaps there.
	lightSettle = 0.004
	// sightCache is how many cells' sight reveal keeps: those the heroes
	// stood on and stepped to lately.
	sightCache = 4 * dungeon.PartySize
)

// reveal eases the cells from one look to another as the hero walks: it
// fades in the cells they see for the first time, instead of popping them
// out of the fog, and dims the cells they lose sight of, or lights up
// those they see again, smoothly.
//
// The light follows the hero along each step: a cell is as lit as it is
// seen from the cell they leave, blended into how it is seen from the
// cell they step to as they go. Sight itself only changes cell by cell;
// blended so, the light changes all the while, and is eased on top.
type reveal struct {
	level *dungeon.Level
	sight map[ds.HexCoord]map[ds.HexCoord]bool // what the hero sees from a cell

	shown map[ds.HexCoord]bool // the cells drawn: fading in or done
	// fading holds how far the cells fading in are, 0 to 1; below 0 while
	// they wait for their turn in the wave.
	fading map[ds.HexCoord]float64

	// light holds how lit each cell with any light is: 1 for one the hero
	// sees, down to 0 for one seen before; a cell not in it is dim.
	light map[ds.HexCoord]float64
}

// update fades in what the hero is coming to see for the first time, eases
// the light of the cells toward how the hero sees them from where they
// are, and moves it all on by dt seconds.
func (v *reveal) update(run *dungeon.Run, dt float64) {
	if run.Level != v.level {
		v.level = run.Level
		v.sight = make(map[ds.HexCoord]map[ds.HexCoord]bool)
		v.shown = make(map[ds.HexCoord]bool)
		v.fading = make(map[ds.HexCoord]float64)
		v.light = make(map[ds.HexCoord]float64)
		v.recall(run)
	}

	// Each hero lights the cells as they see them along their step; a cell
	// is as lit as the hero who lights it most makes it.
	n := run.Heroes()
	heroes := make([]ds.HexCoord, n)
	from := make([]map[ds.HexCoord]bool, n)
	to := make([]map[ds.HexCoord]bool, n)
	ts := make([]float64, n)
	for i := range n {
		heroes[i] = run.Hero(i)
		var next ds.HexCoord
		next, ts[i], _ = run.NextStep(i)
		from[i], to[i] = v.sees(heroes[i]), v.sees(next)
	}
	target := func(c ds.HexCoord) float64 {
		best := 0.0
		for i := range n {
			best = max(best, (1-ts[i])*lit(from[i][c])+ts[i]*lit(to[i][c]))
		}

		return best
	}

	// What a hero will see from the cell they step to starts fading in as
	// the step starts: it is all in sight when they get there.
	for i := range n {
		v.uncover(from[i], heroes[i], target)
		v.uncover(to[i], heroes[i], target)
	}

	for c, f := range v.fading {
		if f += dt / revealTime; f >= 1 {
			delete(v.fading, c)
		} else {
			v.fading[c] = f
		}
	}

	// A dim cell coming into sight is not in light yet: it is put there to
	// be eased up.
	for i := range n {
		for _, sight := range []map[ds.HexCoord]bool{from[i], to[i]} {
			for c := range sight {
				if _, ok := v.light[c]; !ok {
					v.light[c] = 0
				}
			}
		}
	}
	ease := 1 - math.Exp(-dt/lightSmooth)
	for c, l := range v.light {
		want := target(c)
		if l += (want - l) * ease; math.Abs(want-l) < lightSettle {
			l = want
		}
		if l == 0 {
			delete(v.light, c)
		} else {
			v.light[c] = l
		}
	}
}

// recall shows at once what the party has seen of the level before and does not see now:
// there is some in an adventure loaded.
func (v *reveal) recall(run *dungeon.Run) {
	recall := func(c ds.HexCoord) {
		if run.Seen(c) && !run.Visible(c) {
			v.shown[c] = true
		}
	}
	for c := range run.Level.Floor {
		recall(c)
	}
	for _, c := range run.Level.Walls() {
		recall(c)
	}
}

// forgetSight has what the heroes see worked out anew: a door has opened.
func (v *reveal) forgetSight() { clear(v.sight) }

// sees returns the cells the hero sees from c, worked out once.
func (v *reveal) sees(c ds.HexCoord) map[ds.HexCoord]bool {
	if s, ok := v.sight[c]; ok {
		return s
	}
	if len(v.sight) >= sightCache {
		clear(v.sight)
	}
	s := dungeon.Visible(v.level, c, dungeon.SightRadius)
	v.sight[c] = s

	return s
}

// uncover starts fading in the cells of sight that are not drawn yet, the
// nearest to the hero first, lit as they should be.
func (v *reveal) uncover(sight map[ds.HexCoord]bool, hero ds.HexCoord, target func(ds.HexCoord) float64) {
	for c := range sight {
		if v.shown[c] {
			continue
		}
		v.shown[c] = true
		v.fading[c] = -float64(grid.Distance(c, hero)) * revealDelay / revealTime
		v.light[c] = target(c)
	}
}

// alpha returns how opaque c is drawn: 0 for a cell still in the fog, 1
// for one done fading in.
func (v *reveal) alpha(c ds.HexCoord) float64 {
	if !v.shown[c] {
		return 0
	}
	t, ok := v.fading[c]
	if !ok {
		return 1
	}
	t = max(0, t)

	return 1 - (1-t)*(1-t) // eases out: quick at first, settling at the end
}

// lightness returns how lit c is drawn: 0 for a cell the hero saw before
// and does not see now, 1 for one they see.
func (v *reveal) lightness(c ds.HexCoord) float64 {
	return v.light[c]
}

// lit is 1 for a cell in sight, 0 for one out of it.
func lit(inSight bool) float64 {
	if inSight {
		return 1
	}

	return 0
}
