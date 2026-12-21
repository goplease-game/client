package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// The size of a level grows with its depth: the first is small enough to
// cross in half a minute, the last is a maze of rooms. Fights are fought
// on the level itself, so its rooms are large enough for a battle and its
// corridors two cells wide, for units to pass each other.
const (
	baseCols     = 48 // offset columns of the first level, walls included
	colsPerDepth = 5
	baseRows     = 32
	rowsPerDepth = 4
	baseRooms    = 5 // rooms the first level tries to have
	maxRooms     = 14
	roomMargin   = 3 // cells of rock kept between two rooms
	placeTries   = 600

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
	// loopChance is the chance a room gets a second corridor, to a room
	// near it, so that the level is not a tree and has loops to circle.
	loopChance = 0.3
	// hexRoomChance is the chance a room is a round hall instead of a
	// rectangle.
	hexRoomChance = 0.3
	// pillarArea is how many floor cells of a large room there are for each
	// pillar it gets.
	pillarArea = 20
)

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
// pointy-top board is drawn) to axial ones. Rows stay non-negative here.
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
	depth = max(1, min(depth, MaxDepth))

	// A level the rooms did not fit in is tried again with the next stream.
	for stream := uint64(0); ; stream++ {
		rng := rand.New(rand.NewPCG(uint64(seed), uint64(depth)<<32|stream)) //nolint:gosec // a game's map, not a secret
		if l := generate(rng, seed, depth); l != nil {
			return l
		}
	}
}

// generate builds a level with rng, or returns nil if fewer than two rooms
// fit in it.
func generate(rng *rand.Rand, seed int64, depth int) *Level {
	cols := baseCols + colsPerDepth*depth
	rows := baseRows + rowsPerDepth*depth
	want := min(baseRooms+depth, maxRooms)

	l := &Level{Depth: depth, Seed: seed, Floor: make(map[ds.HexCoord]bool)}

	var boxes []rect
	for try := 0; try < placeTries && len(l.Rooms) < want; try++ {
		room, box, ok := randomRoom(rng, depth, cols, rows)
		if !ok || slices.ContainsFunc(boxes, func(b rect) bool { return b.overlaps(box, roomMargin) }) {
			continue
		}
		boxes = append(boxes, box)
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

	l.addPillars(rng)
	l.placeStairs(rng)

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

// carveCorridor digs a corridor from a to b: along a's row, then down b's
// column (a zigzag on the hex grid, but every step is to a neighbor), or
// the other way round. It is two cells wide: along a row it takes the row
// below too, down a column the column to the right. Now and then a short
// one is a single cell wide, a choke point.
func (l *Level) carveCorridor(rng *rand.Rand, a, b ds.HexCoord) {
	ax, ay := toOffset(a)
	bx, by := toOffset(b)

	cornerX, cornerY := bx, ay
	if rng.IntN(2) == 0 { //nolint:mnd
		cornerX, cornerY = ax, by
	}
	legs := [2][4]int{{ax, ay, cornerX, cornerY}, {cornerX, cornerY, bx, by}}

	// How long the corridor is between the rooms: the cells it digs, the
	// corner, on both legs, once.
	dug := map[ds.HexCoord]bool{}
	for _, leg := range legs {
		walkLine(leg, func(x, y int) {
			if c := toAxial(x, y); !l.Floor[c] {
				dug[c] = true
			}
		})
	}
	narrow := len(dug) <= chokeMaxLen && rng.Float64() < chokeChance

	for _, leg := range legs {
		// The side the second lane of the leg goes: below a row, right of a
		// column.
		sx, sy := 0, 1
		if leg[0] == leg[2] {
			sx, sy = 1, 0
		}
		walkLine(leg, func(x, y int) {
			l.Floor[toAxial(x, y)] = true
			if !narrow {
				l.Floor[toAxial(x+sx, y+sy)] = true
			}
		})
	}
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

// addPillars stands a few pillars in the larger rooms: cover, later, and
// something to walk round. A pillar never cuts the level in two, nor
// stands on a room's middle, where the stairs go.
func (l *Level) addPillars(rng *rand.Rand) {
	for _, room := range l.Rooms {
		n := len(room.Cells) / pillarArea
		if n == 0 {
			continue
		}

		// The cells deep enough in the room to stand a pillar on: all of
		// their neighbors are floor.
		var spots []ds.HexCoord
		for _, c := range room.Cells {
			if c == room.Center {
				continue
			}
			if l.surrounded(c) {
				spots = append(spots, c)
			}
		}
		rng.Shuffle(len(spots), func(i, j int) { spots[i], spots[j] = spots[j], spots[i] })

		for _, c := range spots {
			if n == 0 {
				break
			}
			if !l.Floor[c] || !l.surrounded(c) {
				continue // a pillar next to it stands there already
			}
			// Its six neighbors, all floor, ring it round: walking round the
			// pillar, the level stays in one piece.
			delete(l.Floor, c)
			n--
		}
	}
}

// placeStairs puts the hero's entrance in a random room, and the stairs down
// in the room furthest from it to walk to.
func (l *Level) placeStairs(rng *rand.Rand) {
	start := rng.IntN(len(l.Rooms))
	l.Start = l.Rooms[start].Center

	dist := l.distances(l.Start)
	exit, best := -1, -1
	for i, r := range l.Rooms {
		if d, ok := dist[r.Center]; i != start && ok && d > best {
			exit, best = i, d
		}
	}
	l.Exit = l.Rooms[exit].Center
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

func sign(x int) int {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	}

	return 0
}
