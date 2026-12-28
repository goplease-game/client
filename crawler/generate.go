package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// The size of a level grows with its depth: the first is small enough to
// cross in a minute, the last is a maze of rooms. Fights are fought
// on the level itself, so its rooms are large enough for a battle and its
// corridors two cells wide, for units to pass each other.
const (
	// fullDepth is the level from which on they are no larger and hold no more foes: only
	// the foes get tougher, so that the last levels do not drag on.
	fullDepth = 7

	baseCols      = 68 // offset columns of the first level, walls included
	colsPerDepth  = 7
	baseRows      = 45
	rowsPerDepth  = 6
	baseRooms     = 10 // rooms a level tries to have, and more each level down
	roomsPerDepth = 2
	roomMargin    = 3 // cells of rock kept between two rooms
	placeTries    = 1200

	// A rectangular room is roomW to roomW+roomWSpread-1 cells wide, and
	// wider deeper down; roomH and roomHSpread are its height.
	roomW       = 7
	roomWSpread = 6
	roomH       = 5
	roomHSpread = 4
	// A round hall is hallRadius to hallRadius+hallSpread-1 cells from its
	// middle to its edge, and larger deeper down.
	hallRadius = 3
	hallSpread = 2

	// chokeChance is the chance a short corridor, of at most chokeMaxLen
	// cells between the rooms it joins, is one cell wide: a choke point.
	chokeChance = 0.2
	chokeMaxLen = 6
	// diagonalChance is the chance a corridor runs along the grid's diagonals
	// in place of up and down a column.
	diagonalChance = 0.6
	// loopChance is the chance a room gets a second corridor, to a room
	// near it, so that the level is not a tree and has loops to circle.
	loopChance = 0.3
	// hexRoomChance is the chance a room is a round hall instead of a
	// rectangle.
	hexRoomChance = 0.3
	// smallRoom is how many cells at most a small room has: it gets a pillar
	// for each pillarArea of them. In a larger one, one cell in rockShare is
	// rock: pillars, walls and islands of up to maxRock cells.
	smallRoom  = 48
	pillarArea = 20
	rockShare  = 7
	maxRock    = 5
	// pillarChance is the chance a piece of rock in a larger room is a mere
	// pillar.
	pillarChance = 0.2
)

// hexSides is how many neighbors a cell has.
const hexSides = 6

// rect is a rectangle of offset cells, inclusive.
type rect struct {
	x0, y0, x1, y1 int
}

// overlaps reports whether r and o come closer than margin cells.
func (r rect) overlaps(o rect, margin int) bool {
	return r.x0-margin <= o.x1 && o.x0-margin <= r.x1 &&
		r.y0-margin <= o.y1 && o.y0-margin <= r.y1
}

// toAxial converts offset coordinates (odd rows shoved right, as the
// pointy-top board is drawn) to axial ones.
func toAxial(col, row int) ds.HexCoord {
	return ds.HexCoord{Q: col - (row-(row&1))/2, R: row}
}

// toOffset is the inverse of toAxial.
func toOffset(c ds.HexCoord) (col, row int) {
	return c.Q + (c.R-(c.R&1))/2, c.R
}

// Generate builds level depth of the dungeon from seed. The same seed and
// depth always give the same level.
func Generate(seed int64, depth int) *Level {
	depth = max(1, depth)

	// A level the rooms did not fit in is tried again with the next stream.
	for stream := uint64(0); ; stream++ {
		rng := rand.New(rand.NewPCG(uint64(seed), uint64(depth)<<32|stream)) //nolint:gosec // a game's map, not a secret
		if l := generate(rng, seed, depth); l != nil {
			return l
		}
	}
}

// mapSize returns how large the map of level depth is: those below fullDepth are as large as it.
func mapSize(depth int) (cols, rows int) {
	depth = min(depth, fullDepth)

	return baseCols + colsPerDepth*depth, baseRows + rowsPerDepth*depth
}

// generate builds a level with rng, or returns nil if fewer than two rooms
// fit in it, or there is no place for the vaults.
func generate(rng *rand.Rand, seed int64, depth int) *Level {
	cols, rows := mapSize(depth)
	size := min(depth, fullDepth) // what the rooms go by
	want := baseRooms + roomsPerDepth*size

	l := &Level{Depth: depth, Seed: seed, Floor: make(map[ds.HexCoord]bool), Rocks: make(map[ds.HexCoord]bool)}

	corners := rand.New(rand.NewPCG(uint64(seed), uint64(depth)<<32|cornerStream)) //nolint:gosec // a game's map, not a secret
	var boxes []rect
	if l.HasBoss() { // the first of the rooms: see placeStairs
		room, box := hallOf(rng, cols, rows)
		boxes = append(boxes, box)
		l.Rooms = append(l.Rooms, room)
		for _, c := range room.Cells {
			l.Floor[c] = true
		}
	}
	for try := 0; try < placeTries && len(l.Rooms) < want; try++ {
		room, box, ok := randomRoom(rng, size, cols, rows)
		if !ok || slices.ContainsFunc(boxes, func(b rect) bool { return b.overlaps(box, roomMargin) }) {
			continue
		}
		boxes = append(boxes, box)
		room.cutCorners(corners, box)
		l.Rooms = append(l.Rooms, room)
		for _, c := range room.Cells {
			l.Floor[c] = true
		}
	}
	if len(l.Rooms) < 2 { //nolint:mnd
		return nil
	}

	for _, e := range connections(rng, l.Rooms) {
		l.carveCorridor(rng, l.Rooms[e[0]].Center, l.Rooms[e[1]].Center)
	}

	l.addRocks(rng)
	l.joinRocks(rand.New(rand.NewPCG(uint64(seed), uint64(depth)<<32|cragStream))) //nolint:gosec // a game's map, not a secret
	l.placeStairs(rng)
	if !l.digVaults(cols, rows) {
		return nil
	}

	return l
}

// randomRoom makes a room of random shape and size inside a cols×rows map,
// with a cell of rock around it for the walls, and its bounding box.
func randomRoom(rng *rand.Rand, depth, cols, rows int) (Room, rect, bool) {
	if rng.Float64() < hexRoomChance {
		radius := hallRadius + rng.IntN(hallSpread+depth/4) //nolint:mnd
		cx := radius + 1 + rng.IntN(max(1, cols-2*radius-2))
		cy := radius + 1 + rng.IntN(max(1, rows-2*radius-2))
		box := rect{cx - radius, cy - radius, cx + radius, cy + radius}
		if box.x0 < 1 || box.y0 < 1 || box.x1 > cols-2 || box.y1 > rows-2 {
			return Room{}, rect{}, false
		}

		center := toAxial(cx, cy)
		var cells []ds.HexCoord
		for y := box.y0; y <= box.y1; y++ {
			for x := box.x0 - 1; x <= box.x1+1; x++ {
				if c := toAxial(x, y); grid.Distance(c, center) <= radius {
					cells = append(cells, c)
				}
			}
		}

		return Room{Cells: cells, Center: center}, box, true
	}

	w := roomW + rng.IntN(roomWSpread+depth/3) //nolint:mnd
	h := roomH + rng.IntN(roomHSpread+depth/4) //nolint:mnd
	x0 := 1 + rng.IntN(max(1, cols-w-2))
	y0 := 1 + rng.IntN(max(1, rows-h-2))
	box := rect{x0, y0, x0 + w - 1, y0 + h - 1}
	if box.x1 > cols-2 || box.y1 > rows-2 {
		return Room{}, rect{}, false
	}

	cells := make([]ds.HexCoord, 0, w*h)
	for y := box.y0; y <= box.y1; y++ {
		for x := box.x0; x <= box.x1; x++ {
			cells = append(cells, toAxial(x, y))
		}
	}

	return Room{Cells: cells, Center: toAxial((box.x0+box.x1)/2, (box.y0+box.y1)/2)}, box, true //nolint:mnd
}

// connections picks which rooms corridors join: a minimum spanning tree
// of the rooms by distance, so every room can be reached, and a few more
// to near rooms, for loops.
func connections(rng *rand.Rand, rooms []Room) [][2]int {
	dist := func(a, b int) int { return grid.Distance(rooms[a].Center, rooms[b].Center) }
	joined := func(edges [][2]int, a, b int) bool {
		return slices.Contains(edges, [2]int{a, b}) || slices.Contains(edges, [2]int{b, a})
	}

	// Prim's algorithm: grow the tree from room 0 by its nearest room out.
	in := make([]bool, len(rooms))
	in[0] = true
	var edges [][2]int
	for range len(rooms) - 1 {
		best, from, to := -1, 0, 0
		for a := range rooms {
			if !in[a] {
				continue
			}
			for b := range rooms {
				if in[b] {
					continue
				}
				if d := dist(a, b); best < 0 || d < best {
					best, from, to = d, a, b
				}
			}
		}
		in[to] = true
		edges = append(edges, [2]int{from, to})
	}

	for a := range rooms {
		if rng.Float64() >= loopChance {
			continue
		}
		// The nearest room a is not joined to yet.
		near := -1
		for b := range rooms {
			if b != a && !joined(edges, a, b) && (near < 0 || dist(a, b) < dist(a, near)) {
				near = b
			}
		}
		if near >= 0 {
			edges = append(edges, [2]int{a, near})
		}
	}

	return edges
}

// carveCorridor digs a corridor from a to b, in two legs: see squareLegs and
// diagonalLegs. It is two cells wide, but now and then a short one is a
// single cell wide, a choke point.
func (l *Level) carveCorridor(rng *rand.Rand, a, b ds.HexCoord) {
	legs := squareLegs
	if rng.Float64() < diagonalChance {
		legs = diagonalLegs
	}
	lane, second := legs(a, b, rng.IntN(2) == 0) //nolint:mnd

	// How long the corridor is between the rooms: the cells it digs, once
	// each.
	dug := map[ds.HexCoord]bool{}
	for _, c := range lane {
		if !l.Floor[c] {
			dug[c] = true
		}
	}
	narrow := len(dug) <= chokeMaxLen && rng.Float64() < chokeChance

	for _, c := range lane {
		l.Floor[c] = true
	}
	if !narrow {
		for _, c := range second {
			l.Floor[c] = true
		}
	}
}

// squareLegs returns the cells of a corridor from a to b along a's row, then
// down b's column (a zigzag on the hex grid, but every step is to a
// neighbor); flip has it go down first. second is the lane beside it: below
// a row, right of a column.
func squareLegs(a, b ds.HexCoord, flip bool) (lane, second []ds.HexCoord) {
	ax, ay := toOffset(a)
	bx, by := toOffset(b)

	cornerX, cornerY := bx, ay
	if flip {
		cornerX, cornerY = ax, by
	}
	for _, leg := range [2][4]int{{ax, ay, cornerX, cornerY}, {cornerX, cornerY, bx, by}} {
		sx, sy := 0, 1
		if leg[0] == leg[2] {
			sx, sy = 1, 0
		}
		walkLine(leg, func(x, y int) {
			lane = append(lane, toAxial(x, y))
			second = append(second, toAxial(x+sx, y+sy))
		})
	}

	return lane, second
}

// diagonalLegs returns the cells of a corridor from a to b along two of the
// grid's own three lines, a row and the two diagonals: the shortest way
// there, with one bend at most. flip swaps the legs. second is the lane
// beside it, on the same hand all along.
func diagonalLegs(a, b ds.HexCoord, flip bool) (lane, second []ds.HexCoord) {
	dq, dr := b.Q-a.Q, b.R-a.R
	// Steps that change q and r apart, and, where the two go opposite ways,
	// those that change both at once.
	legs := [2]struct {
		dir ds.HexCoord
		n   int
	}{
		{ds.HexCoord{Q: sign(dq)}, abs(dq)},
		{ds.HexCoord{R: sign(dr)}, abs(dr)},
	}
	if sign(dq) == -sign(dr) && dq != 0 {
		short, long := &legs[0], &legs[1]
		if short.n > long.n {
			short, long = long, short
		}
		long.n -= short.n
		short.dir = ds.HexCoord{Q: sign(dq), R: sign(dr)}
	}
	if flip {
		legs[0], legs[1] = legs[1], legs[0]
	}

	at := a
	for _, leg := range legs {
		if leg.n == 0 {
			continue
		}
		// The neighbor a sixth of a turn from the way the leg goes.
		side := ds.HexCoord{Q: -leg.dir.R, R: leg.dir.Q + leg.dir.R}
		for i := range leg.n + 1 {
			c := ds.HexCoord{Q: at.Q + i*leg.dir.Q, R: at.R + i*leg.dir.R}
			lane = append(lane, c)
			second = append(second, ds.HexCoord{Q: c.Q + side.Q, R: c.R + side.R})
		}
		at = lane[len(lane)-1]
	}

	return lane, second
}

// walkLine calls visit for each offset cell of a straight line along a row
// or a column, from (leg[0], leg[1]) to (leg[2], leg[3]), both included.
func walkLine(leg [4]int, visit func(x, y int)) {
	x0, y0, x1, y1 := leg[0], leg[1], leg[2], leg[3]
	dx, dy := sign(x1-x0), sign(y1-y0)
	for x, y := x0, y0; ; x, y = x+dx, y+dy {
		visit(x, y)
		if x == x1 && y == y1 {
			return
		}
	}
}

// addRocks stands rock in the rooms: pillars, and in the larger ones walls
// and islands too, cover and something to walk round. Rock never cuts the
// level in two, nor stands on or next to a room's middle, where the stairs
// go.
func (l *Level) addRocks(rng *rand.Rand) {
	for _, room := range l.Rooms {
		// left is how many more cells of rock the room is to get, in pieces of
		// up to most cells.
		left, most := len(room.Cells)/pillarArea, 1
		if len(room.Cells) > smallRoom {
			left, most = len(room.Cells)/rockShare, maxRock
		}

		spots := slices.Clone(room.Cells)
		rng.Shuffle(len(spots), func(i, j int) { spots[i], spots[j] = spots[j], spots[i] })
		// First whole pieces only; then, if there is room for no more of them,
		// what fits of one.
		for i := range 2 * len(spots) {
			if left == 0 {
				break
			}
			c, whole := spots[i%len(spots)], i < len(spots)
			n := 1
			if most > 1 && rng.Float64() >= pillarChance {
				n = 2 + rng.IntN(most-1) //nolint:mnd
			}
			rock := rockShape(rng, c, min(left, n))
			for len(rock) > 0 && !l.rockFits(rock, room.Center) {
				if whole {
					rock = nil
				} else {
					rock = rock[:len(rock)-1]
				}
			}
			for _, r := range rock {
				delete(l.Floor, r)
				l.Rocks[r] = true
			}
			left -= len(rock)
		}
	}
}

// rockShape returns n cells of rock from c on: a wall, straight or bent
// once, or an island, its cells close together.
func rockShape(rng *rand.Rand, c ds.HexCoord, n int) []ds.HexCoord {
	rock := []ds.HexCoord{c}
	if rng.IntN(2) == 0 { //nolint:mnd
		dir := rng.IntN(hexSides)
		bend := 1 + rng.IntN(maxRock) // the cell it bends at, if it is that long
		for len(rock) < n {
			if len(rock) == bend {
				dir = (dir + 1) % hexSides
			}
			rock = append(rock, rock[len(rock)-1].Neighbors()[dir])
		}

		return rock
	}

	for len(rock) < n {
		// Of the cells next to the island, one that touches the most of it.
		var best []ds.HexCoord
		most := 0
		for _, r := range rock {
			for _, nb := range r.Neighbors() {
				if slices.Contains(rock, nb) || slices.Contains(best, nb) {
					continue
				}
				touch := 0
				for _, t := range nb.Neighbors() {
					if slices.Contains(rock, t) {
						touch++
					}
				}
				if touch > most {
					best, most = nil, touch
				}
				if touch == most {
					best = append(best, nb)
				}
			}
		}
		rock = append(rock, best[rng.IntN(len(best))])
	}

	return rock
}

// rockFits reports whether rock may stand in the room with its middle at
// center: on floor, with floor all round it. Walking round it, the level
// stays in one piece.
func (l *Level) rockFits(rock []ds.HexCoord, center ds.HexCoord) bool {
	for _, c := range rock {
		if !l.Floor[c] || grid.Distance(c, center) <= 1 {
			return false
		}
		for _, nb := range c.Neighbors() {
			if !l.Floor[nb] && !slices.Contains(rock, nb) {
				return false
			}
		}
	}

	return true
}

// placeStairs puts the hero's entrance in a random room, and the stairs down
// in the room furthest from it to walk to. On a level with a boss the exit is in the hall, and
// the entrance is in the room furthest from that.
func (l *Level) placeStairs(rng *rand.Rand) {
	if l.HasBoss() {
		l.Exit = l.Rooms[0].Center
		l.Start = l.Rooms[l.furthest(0)].Center

		return
	}
	start := rng.IntN(len(l.Rooms))
	l.Start = l.Rooms[start].Center
	l.Exit = l.Rooms[l.furthest(start)].Center
}

// furthest returns the room furthest to walk to from room from.
func (l *Level) furthest(from int) int {
	dist := l.distances(l.Rooms[from].Center)
	far, best := -1, -1
	for i, r := range l.Rooms {
		if d, ok := dist[r.Center]; i != from && ok && d > best {
			far, best = i, d
		}
	}

	return far
}

// surrounded reports whether every neighbor of c is floor.
func (l *Level) surrounded(c ds.HexCoord) bool {
	for _, n := range c.Neighbors() {
		if !l.Floor[n] {
			return false
		}
	}

	return true
}

// connected reports whether every floor cell can be walked to from every
// other.
func (l *Level) connected() bool {
	for c := range l.Floor {
		return len(l.distances(c)) == len(l.Floor)
	}

	return true
}

// distances returns how many steps away from the cell from is every floor
// cell that can be walked to from it.
func (l *Level) distances(from ds.HexCoord) map[ds.HexCoord]int {
	dist := map[ds.HexCoord]int{from: 0}
	queue := []ds.HexCoord{from}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, n := range c.Neighbors() {
			if _, seen := dist[n]; !seen && l.Floor[n] {
				dist[n] = dist[c] + 1
				queue = append(queue, n)
			}
		}
	}

	return dist
}

func abs(x int) int { return max(x, -x) }

func sign(x int) int {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	}

	return 0
}
