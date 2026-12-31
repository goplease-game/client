package crawler

import (
	"math/rand/v2"

	"github.com/goplease-game/client/ds"
)

const (
	// patternChance is the chance the rocks of a larger room are set in a pattern, if it
	// has place for one, and not at random.
	patternChance = 0.35
	// pillarStep is how many cells apart the pillars of a row are.
	pillarStep = 3
	// minAisle is how many cells wide a room is at least to have two rows of pillars;
	// from wideAisle on the rows are a cell further from its walls.
	minAisle  = 7
	wideAisle = 12
	// minScreened is how long a room is at least to have two walls across it.
	minScreened = 12
	// circleRadius is how many cells from the middle a circle of pillars stands.
	circleRadius = 3
)

// patternIn picks pieces of rock that make a pattern in room: two rows of pillars, walls
// across it with ways round them and through the middle, or a circle of pillars. It returns
// nil if there is no place for any.
func (l *Level) patternIn(rng *rand.Rand, room Room) [][]ds.HexCoord {
	box := boxOf(room.Cells)
	w, h := box.x1-box.x0+1, box.y1-box.y0+1
	var can [][][]ds.HexCoord
	// The rows and the walls go by the box: only a rectangle fills it, but for the corners.
	if len(room.Cells) >= w*h-4*maxCut {
		can = append(can, colonnade(box), screens(box))
	}
	can = append(can, circle(room.Center))

	inside := cellsOf(room)
	for _, i := range rng.Perm(len(can)) {
		var fit [][]ds.HexCoord
		for _, rock := range can[i] {
			if l.rockFits(rock, inside, room.Center) {
				fit = append(fit, rock)
			}
		}
		// One with a gap or two is a pattern still.
		if len(fit) > 0 && 4*len(fit) >= 3*len(can[i]) { //nolint:mnd
			return fit
		}
	}

	return nil
}

// turned returns a cell by how far it is along the longer side of box and across it.
func turned(box rect, long, across int) ds.HexCoord {
	if box.x1-box.x0 >= box.y1-box.y0 {
		return toAxial(box.x0+long, box.y0+across)
	}

	return toAxial(box.x0+across, box.y0+long)
}

// sides returns how long the longer side of r is and the other.
func (r rect) sides() (long, short int) {
	w, h := r.x1-r.x0+1, r.y1-r.y0+1

	return max(w, h), min(w, h)
}

// colonnade returns two rows of pillars down the length of box.
func colonnade(box rect) [][]ds.HexCoord {
	long, short := box.sides()
	if short < minAisle {
		return nil
	}
	in := 2
	if short >= wideAisle {
		in++
	}
	var rocks [][]ds.HexCoord
	first := 1 + (long-3)%pillarStep/2 //nolint:mnd // as far from one end as from the other
	for at := first; at < long-1; at += pillarStep {
		rocks = append(rocks, []ds.HexCoord{turned(box, at, in)}, []ds.HexCoord{turned(box, at, short-1-in)})
	}

	return rocks
}

// screens returns walls across box: two, or one if it is short, each in two halves.
func screens(box rect) [][]ds.HexCoord {
	long, short := box.sides()
	at := []int{long / 3} //nolint:mnd
	if long >= minScreened {
		at = append(at, long-1-long/3) //nolint:mnd
	}
	middle := (short - 1) / 2 //nolint:mnd
	var rocks [][]ds.HexCoord
	for _, x := range at {
		var near, far []ds.HexCoord
		for y := 1; y < short-1; y++ {
			switch {
			case y < middle-(short+1)%2:
				near = append(near, turned(box, x, y))
			case y > middle+1:
				far = append(far, turned(box, x, y))
			}
		}
		for _, half := range [][]ds.HexCoord{near, far} {
			if len(half) > 0 {
				rocks = append(rocks, half)
			}
		}
	}

	return rocks
}

// circle returns pillars round center, every other cell of a ring.
func circle(center ds.HexCoord) [][]ds.HexCoord {
	var rocks [][]ds.HexCoord
	n := 0
	for side := range hexSides {
		at := along(center, ring[side], circleRadius)
		for range circleRadius {
			if n%2 == 0 {
				rocks = append(rocks, []ds.HexCoord{at})
			}
			at = along(at, ring[(side+2)%hexSides], 1) //nolint:mnd
			n++
		}
	}

	return rocks
}
