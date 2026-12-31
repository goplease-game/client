package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

const (
	// Some of the rocks of a large room grow together into a crag. In one of
	// spaciousRoom cells or more there always is one, and a second in cragChance of a
	// hundred; in a smaller one, one in cragChance of a hundred.
	cragChance   = 70
	spaciousRoom = 90
	// A crag grows until it has minCrag to maxCrag cells, or no rock is near it.
	// The last rock joined may take it past that, to hugeCrag at most.
	minCrag  = 8
	maxCrag  = 15
	hugeCrag = maxCrag + maxRock
	// cragGap is how many cells at most are filled on the way to the next rock.
	cragGap = 3
	// notchSides is how many sides of a cell a crag has to be on to fill it.
	notchSides = 3

	// cragStream picks the crags, apart from the level's own random numbers.
	cragStream = 0xC4A6
)

// joinRocks makes crags of some of the rocks that stand near each other, so that
// there are not only small ones about. As any rock, a crag has floor all
// round it, cuts off nothing, and keeps away from the middle of the room.
// Those of the rooms in set, by their numbers, stay as they are.
func (l *Level) joinRocks(rng *rand.Rand, set map[int]bool) {
	for i, room := range l.Rooms {
		if len(room.Cells) <= smallRoom || set[i] {
			continue
		}
		crags := 0
		if len(room.Cells) >= spaciousRoom {
			crags++
		}
		if rng.IntN(100) < cragChance { //nolint:mnd
			crags++
		}
		var rocks []ds.HexCoord
		for _, c := range room.Cells {
			if l.Rocks[c] {
				rocks = append(rocks, c)
			}
		}
		rng.Shuffle(len(rocks), func(i, j int) { rocks[i], rocks[j] = rocks[j], rocks[i] })
		// A rock with none near it stays as it is, and another is tried.
		for _, c := range rocks {
			if crags > 0 && len(l.rockOf(c)) < minCrag && l.growCrag(room, c, minCrag+rng.IntN(maxCrag-minCrag+1)) {
				crags--
			}
		}
	}
}

// growCrag joins the rock on c with those nearest to it, one by one, until it has
// size cells. It reports whether it has become a crag.
func (l *Level) growCrag(room Room, c ds.HexCoord, size int) bool {
	may := func(c ds.HexCoord) bool {
		nbs := c.Neighbors()
		return l.Floor[c] && grid.Distance(c, room.Center) > 1 && slices.Contains(room.Cells, c) &&
			!slices.ContainsFunc(nbs[:], func(nb ds.HexCoord) bool { return !l.Floor[nb] && !l.Rocks[nb] })
	}
	for crag := l.rockOf(c); len(crag) < size; crag = l.rockOf(c) {
		way := l.wayToRock(crag, may)
		if way == nil || !l.fill(room, way) {
			break
		}
		// What is left between the two is filled as well, or they hang by a thread.
		for _, n := range l.notches(l.rockOf(c), may) {
			if len(l.rockOf(c)) < maxCrag {
				l.fill(room, []ds.HexCoord{n})
			}
		}
	}

	return len(l.rockOf(c)) >= minCrag
}

// rockOf returns the cells of the rock c is a part of.
func (l *Level) rockOf(c ds.HexCoord) []ds.HexCoord {
	rock := []ds.HexCoord{c}
	for i := 0; i < len(rock); i++ {
		for _, nb := range rock[i].Neighbors() {
			if l.Rocks[nb] && !slices.Contains(rock, nb) {
				rock = append(rock, nb)
			}
		}
	}

	return rock
}

// wayToRock returns the cells between crag and the rock nearest to it, over those
// that may be filled; nil if there is none up to cragGap cells away, or all are too large to join.
func (l *Level) wayToRock(crag []ds.HexCoord, may func(ds.HexCoord) bool) []ds.HexCoord {
	seen := slices.Clone(crag)
	ways := [][]ds.HexCoord{}
	step := func(from ds.HexCoord, way []ds.HexCoord) {
		for _, nb := range from.Neighbors() {
			if !slices.Contains(seen, nb) && may(nb) {
				seen = append(seen, nb)
				ways = append(ways, append(slices.Clone(way), nb))
			}
		}
	}
	for _, c := range crag {
		step(c, nil)
	}
	for i := 0; i < len(ways); i++ { //nolint:intrange // they grow on the way
		last := ways[i][len(ways[i])-1]
		for _, nb := range last.Neighbors() {
			if l.Rocks[nb] && !slices.Contains(crag, nb) && len(crag)+len(ways[i])+len(l.rockOf(nb)) <= hugeCrag {
				return ways[i]
			}
		}
		if len(ways[i]) < cragGap {
			step(last, ways[i])
		}
	}

	return nil
}

// notches returns the cells that crag has on notchSides of their sides or more.
func (l *Level) notches(crag []ds.HexCoord, may func(ds.HexCoord) bool) []ds.HexCoord {
	var out []ds.HexCoord
	for _, c := range crag {
		for _, nb := range c.Neighbors() {
			if !may(nb) || slices.Contains(out, nb) {
				continue
			}
			sides := 0
			for _, s := range nb.Neighbors() {
				if slices.Contains(crag, s) {
					sides++
				}
			}
			if sides >= notchSides {
				out = append(out, nb)
			}
		}
	}

	return out
}

// fill makes rock of floor cells of room. It reports false, and changes nothing, if a
// part of the room would be cut off, or some rock have rock on every side: it
// would never be seen. Nor does it if the rock would be larger than hugeCrag.
func (l *Level) fill(room Room, cells []ds.HexCoord) bool {
	for _, c := range cells {
		delete(l.Floor, c)
		l.Rocks[c] = true
	}
	ok := len(l.rockOf(cells[0])) <= hugeCrag && l.inOnePiece(room)
	for _, c := range cells {
		nbs := c.Neighbors()
		for _, r := range append(nbs[:], c) {
			ok = ok && (l.Floor[r] || l.IsWall(r))
		}
	}
	if !ok {
		for _, c := range cells {
			l.Floor[c] = true
			delete(l.Rocks, c)
		}
	}

	return ok
}

// inOnePiece reports whether every floor cell of room can be walked to from its
// middle without leaving it.
func (l *Level) inOnePiece(room Room) bool {
	in := make(map[ds.HexCoord]bool, len(room.Cells))
	floor := 0
	for _, c := range room.Cells {
		in[c] = l.Floor[c]
		if in[c] {
			floor++
		}
	}
	in[room.Center] = false
	queue := []ds.HexCoord{room.Center}
	for i := 0; i < len(queue); i++ {
		for _, nb := range queue[i].Neighbors() {
			if in[nb] {
				in[nb] = false
				queue = append(queue, nb)
			}
		}
	}

	return len(queue) == floor
}
