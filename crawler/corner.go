package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
)

const (
	// cutChance is the chance in a hundred that a corner of a rectangular room is
	// cut off, each on its own: more than half of the rooms have one cut or more.
	cutChance = 20
	// maxCut is how many cells at most go with a corner.
	maxCut = 3
	// cornerStream picks the corners to cut, apart from the level's own random
	// numbers.
	cornerStream = 0xC047
)

// cutCorners cuts some corners off room, if it fills its box: it is a rectangle,
// and not a round hall. A room keeps at least the cells of the smallest one, for a
// battle to fit in it.
func (room *Room) cutCorners(rng *rand.Rand, box rect) {
	if len(room.Cells) != (box.x1-box.x0+1)*(box.y1-box.y0+1) {
		return
	}
	for _, corner := range [...]struct{ x, y, dx, dy int }{
		{box.x0, box.y0, 1, 1}, {box.x1, box.y0, -1, 1},
		{box.x0, box.y1, 1, -1}, {box.x1, box.y1, -1, -1},
	} {
		if rng.IntN(100) >= cutChance { //nolint:mnd
			continue
		}
		// The very corner first, then those next to it along the walls.
		cut := [maxCut]ds.HexCoord{
			toAxial(corner.x, corner.y),
			toAxial(corner.x+corner.dx, corner.y),
			toAxial(corner.x, corner.y+corner.dy),
		}
		spare := len(room.Cells) - roomW*roomH
		gone := cut[:min(1+rng.IntN(maxCut), max(spare, 0))]
		room.Cells = slices.DeleteFunc(room.Cells, func(c ds.HexCoord) bool { return slices.Contains(gone, c) })
	}
}
