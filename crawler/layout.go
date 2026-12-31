package crawler

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// plan is how the rooms of a level lie, and what joins them.
type plan int

const (
	planScattered plan = iota // here and there, with corridors between those near each other
	planDense                 // most of them wall to wall, with doorways and hardly a corridor
	planCaves                 // caves, with winding tunnels
	planRing                  // in a circle: there are two ways to the exit
	planSpine                 // on both sides of a wide passage from end to end of the level
	planWings                 // in two halves with a single way from one to the other

	planCount = iota
)

// planWeights are how often levels are laid out by each plan, out of all the weights.
var planWeights = [planCount]int{28, 22, 14, 12, 12, 12}

const (
	// A room is put up against another, wall to wall, with denseAttach chance on a
	// dense level, and with attachChance on any other.
	denseAttach  = 0.95
	attachChance = 0.2
	// minShared is how many cells of wall at least two such rooms have in common,
	// corners aside. The doorway is minDoorway to minDoorway+doorwaySpread-1 wide.
	minShared     = 3
	minDoorway    = 2
	doorwaySpread = 3

	// hugeRoomChance is the chance a level has a huge room, never more than one.
	// There is none among caves.
	hugeRoomChance = 0.2

	// ringEdge is how many cells from the edges of the map the circle of rooms runs.
	// The middle of a room is ringInner to ringOuter of the way out to it.
	ringEdge  = 8
	ringInner = 0.72
	ringOuter = 1.1
	// spineReach is how many cells the wide passage reaches to each side of its middle
	// row, and spineGap how many from it no room is.
	spineReach = 1
	spineGap   = spineReach + 2
	// wingGap is how many columns at least each half keeps away from the middle.
	wingGap = 3
	// farApart is added to how far from each other rooms of two halves are.
	farApart = 1000

	// strayChance is the chance a step of a tunnel does not go straight on.
	strayChance = 0.45
)

// layout is the rooms of a level being placed.
type layout struct {
	l          *Level
	rng        *rand.Rand
	corners    *rand.Rand // see cutCorners
	cols, rows int
	plan       plan
	boxes      []rect       // of the rooms, in their order
	doors      [][2]int     // the rooms with a doorway between them, by their numbers
	hollow     map[int]bool // the rooms with rock in their middle
}

func randomPlan(rng *rand.Rand) plan {
	all := 0
	for _, w := range planWeights {
		all += w
	}
	n := rng.IntN(all)
	for p, w := range planWeights {
		if n -= w; n < 0 {
			return plan(p)
		}
	}

	return planScattered
}

// add puts room on the level.
func (p *layout) add(room Room, box rect) {
	p.boxes = append(p.boxes, box)
	p.l.Rooms = append(p.l.Rooms, room)
	for _, c := range room.Cells {
		p.l.Floor[c] = true
	}
}

// free reports whether box keeps margin cells away from every room.
func (p *layout) free(box rect, margin int) bool {
	return !slices.ContainsFunc(p.boxes, func(b rect) bool { return b.overlaps(box, margin) })
}

// suits reports whether a room may be in box by the plan of the level.
func (p *layout) suits(box rect) bool {
	switch p.plan {
	case planRing:
		x, y := p.fromMiddle(box)
		d := math.Hypot(x, y)

		return d >= ringInner && d <= ringOuter
	case planSpine:
		return box.y1 < p.rows/2-spineGap || box.y0 > p.rows/2+spineGap
	case planWings:
		return box.x1 < p.cols/2-wingGap || box.x0 > p.cols/2+wingGap
	case planScattered, planDense, planCaves:
	}

	return true
}

// fromMiddle returns how far the middle of box is from that of the map, the circle of
// planRing being 1 away.
func (p *layout) fromMiddle(box rect) (x, y float64) {
	w, h := float64(p.cols)/2, float64(p.rows)/2 //nolint:mnd

	return (float64(box.x0+box.x1)/2 - w) / (w - ringEdge), (float64(box.y0+box.y1)/2 - h) / (h - ringEdge) //nolint:mnd
}

// apart puts a room of shape s off by itself, if it fits where chance has it.
func (p *layout) apart(s shape) {
	room, box, ok := s.anywhere(p.rng, p.cols, p.rows)
	if !ok || !p.free(box, roomMargin) || !p.suits(box) {
		return
	}
	room.cutCorners(p.corners, box)
	p.hollow[len(p.boxes)] = s.hollow
	p.add(room, box)
}

// attach puts a room of shape s against another, with a doorway between them, if it
// fits where chance has it. None is put against the hall of a boss.
func (p *layout) attach(s shape) {
	first := 0
	if p.l.HasBoss() {
		first = 1
	}
	if len(p.boxes) <= first {
		p.apart(s)
		return
	}
	to := first + p.rng.IntN(len(p.boxes)-first)
	room, box := s.beside(p.rng, p.boxes[to])
	if !box.within(p.cols, p.rows) || !p.free(box, 1) || !p.suits(box) || first > 0 && p.boxes[0].overlaps(box, roomMargin) {
		return
	}
	room.cutCorners(p.corners, box)
	door := doorway(p.rng, p.l.Rooms[to], room)
	if door == nil {
		return
	}
	p.doors = append(p.doors, [2]int{to, len(p.l.Rooms)})
	p.hollow[len(p.boxes)] = s.hollow
	p.add(room, box)
	for _, c := range door {
		p.l.Floor[c] = true
	}
}

// placeRooms puts up to want rooms on the level, the hall of its boss first, if it has
// one: see placeStairs. size is what their sizes go by.
func (p *layout) placeRooms(size, want int) {
	p.plan, p.hollow = randomPlan(p.rng), map[int]bool{}
	for p.l.HasBoss() && len(p.boxes) == 0 {
		if hall, box := hallOf(p.rng, p.cols, p.rows); p.suits(box) {
			p.add(hall, box)
		}
	}
	attach := attachChance
	if p.plan == planDense {
		attach = denseAttach
	}
	if p.rng.Float64() < hugeRoomChance && p.plan != planCaves {
		// Before the others, while there is place for it.
		huge := hugeShape(p.rng)
		had := len(p.l.Rooms)
		for try := 0; try < placeTries && len(p.l.Rooms) == had; try++ {
			p.apart(huge)
		}
	}
	for try := 0; try < placeTries && len(p.l.Rooms) < want; try++ {
		pick := randomShape
		if p.plan == planCaves {
			pick = caveShape
		}
		if s := pick(p.rng, size); p.rng.Float64() < attach {
			p.attach(s)
		} else {
			p.apart(s)
		}
	}
}

// join digs the ways between the rooms, but for the doorways there are.
func (p *layout) join() {
	switch p.plan {
	case planSpine:
		p.digSpine()
		return
	case planRing:
		p.joinRing()
		return
	case planScattered, planDense, planCaves, planWings:
	}
	for _, e := range connections(p.rng, p.l.Rooms, p.doors, p.wing) {
		if !joined(p.doors, e[0], e[1]) {
			p.dig(e[0], e[1])
		}
	}
}

// wing returns which half of the level room i is in: they are all in one but by planWings.
func (p *layout) wing(i int) int {
	if p.plan == planWings && p.boxes[i].x0 > p.cols/2 {
		return 1
	}

	return 0
}

// dig joins rooms i and j by a way of the kind there is on the level.
func (p *layout) dig(i, j int) {
	from, to := p.mouthTo(i, p.l.Rooms[j].Center), p.mouthTo(j, p.l.Rooms[i].Center)
	switch {
	case p.plan == planCaves:
		p.l.carveTunnel(p.rng, from, to)
	case p.wing(i) != p.wing(j):
		p.l.carveStrait(p.rng, from, to)
	default:
		p.l.carveCorridor(p.rng, from, to)
	}
}

// mouthTo returns the cell of room i a way to c begins on: its middle or, not to cut
// through the rock there, the cell nearest to c.
func (p *layout) mouthTo(i int, c ds.HexCoord) ds.HexCoord {
	room := p.l.Rooms[i]
	if !p.hollow[i] {
		return room.Center
	}

	return slices.MinFunc(room.Cells, func(a, b ds.HexCoord) int {
		return cmp.Or(grid.Distance(a, c)-grid.Distance(b, c), byPlace(a, b))
	})
}

// joinRing joins each room to the next one round the middle of the map.
func (p *layout) joinRing() {
	angle := func(i int) float64 {
		x, y := p.fromMiddle(p.boxes[i])
		return math.Atan2(y, x)
	}
	order := make([]int, len(p.boxes))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return cmp.Or(cmp.Compare(angle(a), angle(b)), a-b) })
	for k, i := range order {
		if next := order[(k+1)%len(order)]; !joined(p.doors, i, next) {
			p.dig(i, next)
		}
	}
}

// digSpine digs the wide passage, and a corridor to it from every room, but for those put
// against another.
func (p *layout) digSpine() {
	beside := map[int]bool{}
	for _, d := range p.doors {
		beside[d[1]] = true
	}
	middle := p.rows / 2 //nolint:mnd
	from, to := p.cols, 0
	for i, room := range p.l.Rooms {
		if beside[i] {
			continue
		}
		x, y := toOffset(room.Center)
		mouth := p.mouthTo(i, toAxial(x, middle))
		x, y = toOffset(mouth)
		lane, second := squareLegs(toAxial(x, y), toAxial(x, middle), false)
		for _, c := range slices.Concat(lane, second) {
			p.l.Floor[c] = true
		}
		from, to = min(from, x), max(to, x)
	}
	for x := from; x <= to+1; x++ {
		for y := middle - spineReach; y <= middle+spineReach; y++ {
			p.l.Floor[toAxial(x, y)] = true
		}
	}
}

// carveTunnel digs a winding tunnel from a to b, two cells wide or more.
func (l *Level) carveTunnel(rng *rand.Rand, a, b ds.HexCoord) {
	side := rng.IntN(hexSides)
	for at := a; ; {
		l.Floor[at] = true
		l.Floor[along(at, ring[side], 1)] = true
		l.Floor[along(at, ring[(side+1)%hexSides], 1)] = true
		if at == b {
			return
		}
		// A stray step never leads away: it goes round the end at worst.
		var on, stray []ds.HexCoord
		for _, nb := range at.Neighbors() {
			switch d := grid.Distance(nb, b) - grid.Distance(at, b); {
			case d < 0:
				on = append(on, nb)
			case d == 0:
				stray = append(stray, nb)
			}
		}
		if len(stray) > 0 && rng.Float64() < strayChance {
			on = stray
		}
		at = on[rng.IntN(len(on))]
	}
}

// carveStrait digs a corridor from a to b that is a single cell wide for chokeMaxLen
// cells, half way between the rooms.
func (l *Level) carveStrait(rng *rand.Rand, a, b ds.HexCoord) {
	lane, second := diagonalLegs(a, b, rng.IntN(2) == 0) //nolint:mnd
	var dug []int
	for i, c := range lane {
		if !l.Floor[c] {
			dug = append(dug, i)
		}
	}
	from := len(lane)
	if len(dug) > chokeMaxLen {
		from = dug[(len(dug)-chokeMaxLen)/2]
	}
	for i := range lane {
		l.Floor[lane[i]] = true
		if i < from || i >= from+chokeMaxLen {
			l.Floor[second[i]] = true
		}
	}
}

// doorway picks the cells to dig between a and b, two rooms with one cell of wall
// between them; nil if there is no place for one of minDoorway.
func doorway(rng *rand.Rand, a, b Room) []ds.HexCoord {
	inA, inB := cellsOf(a), cellsOf(b)
	var wall []ds.HexCoord
	for _, c := range a.Cells {
		for _, w := range c.Neighbors() {
			nbs := w.Neighbors()
			if !inA[w] && !slices.Contains(wall, w) && slices.ContainsFunc(nbs[:], func(n ds.HexCoord) bool { return inB[n] }) {
				wall = append(wall, w)
			}
		}
	}
	if len(wall) < minDoorway {
		return nil
	}

	start, width := rng.IntN(len(wall)), minDoorway+rng.IntN(doorwaySpread)
	door := []ds.HexCoord{wall[start]}
	for i := 0; i < len(door); i++ {
		for _, w := range wall {
			if len(door) < width && grid.Distance(w, door[i]) == 1 && !slices.Contains(door, w) {
				door = append(door, w)
			}
		}
	}
	if len(door) < minDoorway {
		return nil
	}

	return door
}

// cellsOf returns the cells of room as a set.
func cellsOf(room Room) map[ds.HexCoord]bool {
	in := make(map[ds.HexCoord]bool, len(room.Cells))
	for _, c := range room.Cells {
		in[c] = true
	}

	return in
}
