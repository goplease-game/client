package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// What a room is like: most are rectangles and round halls, but there are more.
const (
	// longRoomChance is the chance a room is long and narrow: as often from side to
	// side as up and down. It is longRoom to longRoom+longSpread-1 cells long, more
	// deeper down, and narrowRoom to narrowRoom+narrowSpread-1 wide.
	longRoomChance = 0.18
	longRoom       = 15
	longSpread     = 6
	narrowRoom     = 5
	narrowSpread   = 2

	// jointRoomChance is the chance a room is of two bars that make an L, a T or a
	// cross: barLen to barLen+barSpread-1 cells long, and as wide as a narrow room.
	jointRoomChance = 0.13
	barLen          = 11
	barSpread       = 4

	// hollowRoomChance is the chance a room goes round a rock that fills its middle:
	// a hall with hollowRadius to hollowRadius+hollowSpread-1 cells from the middle to
	// the edge, the first pitRadius of them rock.
	hollowRoomChance = 0.05
	hollowRadius     = 5
	hollowSpread     = 2
	pitRadius        = 2

	// caveRoomChance is the chance a room is a cave where most are not. It is made of
	// minBlobs to minBlobs+blobSpread-1 round hollows that run into each other; a cell
	// at its edge is dug away as well with frayChance.
	caveRoomChance = 0.06
	minBlobs       = 2
	blobSpread     = 3
	blobRadius     = 2
	frayChance     = 0.3

	// hugeHallChance is the chance a huge room is a round hall, not a rectangle.
	hugeHallChance = 0.3
	hugeW          = 20
	hugeWSpread    = 7
	hugeH          = 14
	hugeHSpread    = 5
	hugeRadius     = 8
	hugeHallSpread = 2
)

// shape is a room that has no place on the map yet: w×h cells, all of them its own if
// nothing else is set.
type shape struct {
	w, h int
	// radius is that of a round hall; 0 for none.
	radius int
	// bars are the rectangles it is made of, by the upper left corner of its box, and
	// midX, midY is where they meet.
	bars       []rect
	midX, midY int
	// form are its cells from its middle on, for a cave and a hollow hall. They are to
	// be a cell to the left or right of where they should, on odd rows: see at.
	form []ds.HexCoord
	// center is the cell of form where the stairs would go.
	center ds.HexCoord
	// hollow is whether there is rock in its middle.
	hollow bool
}

func hallShape(radius int) shape {
	return shape{w: 2*radius + 1, h: 2*radius + 1, radius: radius} //nolint:mnd
}

// randomShape picks what a room on level depth is like.
func randomShape(rng *rand.Rand, depth int) shape {
	n := rng.Float64()
	for _, kind := range [...]struct {
		chance float64
		make   func(*rand.Rand, int) shape
	}{
		{hexRoomChance, randomHall},
		{longRoomChance, longShape},
		{jointRoomChance, jointShape},
		{hollowRoomChance, hollowShape},
		{caveRoomChance, caveShape},
	} {
		if n -= kind.chance; n < 0 {
			return kind.make(rng, depth)
		}
	}

	return shape{w: roomW + rng.IntN(roomWSpread+depth/3), h: roomH + rng.IntN(roomHSpread+depth/4)} //nolint:mnd
}

func randomHall(rng *rand.Rand, depth int) shape {
	return hallShape(hallRadius + rng.IntN(hallSpread+depth/4)) //nolint:mnd
}

func longShape(rng *rand.Rand, depth int) shape {
	long, narrow := longRoom+rng.IntN(longSpread+depth/2), narrowRoom+rng.IntN(narrowSpread) //nolint:mnd
	if rng.IntN(2) == 0 {                                                                    //nolint:mnd
		return shape{w: long, h: narrow}
	}

	return shape{w: narrow, h: long}
}

// jointShape is a room of two bars: they cross somewhere, or one ends at the other.
func jointShape(rng *rand.Rand, _ int) shape {
	w, h := barLen+rng.IntN(barSpread), barLen+rng.IntN(barSpread)
	across, down := narrowRoom+rng.IntN(narrowSpread), narrowRoom+rng.IntN(narrowSpread)
	// Where the bar down begins on the one across, and the other way round: at an end
	// or in the middle. Two ends make an L, one a T, none a cross.
	x := [...]int{0, (w - down) / 2, w - down}[rng.IntN(3)]     //nolint:mnd
	y := [...]int{0, (h - across) / 2, h - across}[rng.IntN(3)] //nolint:mnd

	return shape{
		w: w, h: h,
		bars: []rect{{0, y, w - 1, y + across - 1}, {x, 0, x + down - 1, h - 1}},
		midX: x + down/2, midY: y + across/2, //nolint:mnd
	}
}

func hollowShape(rng *rand.Rand, _ int) shape {
	radius := hollowRadius + rng.IntN(hollowSpread)
	form := slices.DeleteFunc(disc(ds.HexCoord{}, radius), func(c ds.HexCoord) bool {
		return grid.Distance(c, ds.HexCoord{}) <= pitRadius
	})
	s := formShape(form, along(ds.HexCoord{}, ring[rng.IntN(hexSides)], (radius+pitRadius+1)/2)) //nolint:mnd
	s.hollow = true

	return s
}

func caveShape(rng *rand.Rand, _ int) shape {
	form := disc(ds.HexCoord{}, blobRadius+1)
	in := cellsOf(Room{Cells: form})
	add := func(c ds.HexCoord) {
		if !in[c] {
			in[c] = true
			form = append(form, c)
		}
	}
	blobs := minBlobs + rng.IntN(blobSpread)
	middles := make([]ds.HexCoord, 1, blobs+1)
	for range blobs {
		radius := blobRadius + rng.IntN(2) //nolint:mnd
		at := along(middles[rng.IntN(len(middles))], ring[rng.IntN(hexSides)], radius+rng.IntN(2)+1)
		middles = append(middles, at)
		for _, c := range disc(at, radius) {
			add(c)
		}
	}
	for _, c := range slices.Clone(form) {
		for _, nb := range c.Neighbors() {
			if !in[nb] && rng.Float64() < frayChance {
				add(nb)
			}
		}
	}

	return formShape(form, ds.HexCoord{})
}

func formShape(form []ds.HexCoord, center ds.HexCoord) shape {
	box := boxOf(form)

	return shape{w: box.x1 - box.x0 + 1, h: box.y1 - box.y0 + 1, form: form, center: center}
}

// hugeShape picks what a huge room is like.
func hugeShape(rng *rand.Rand) shape {
	if rng.Float64() < hugeHallChance {
		return hallShape(hugeRadius + rng.IntN(hugeHallSpread))
	}

	return shape{w: hugeW + rng.IntN(hugeWSpread), h: hugeH + rng.IntN(hugeHSpread)}
}

// boxOf returns the least box all of cells are in.
func boxOf(cells []ds.HexCoord) rect {
	x, y := toOffset(cells[0])
	box := rect{x, y, x, y}
	for _, c := range cells {
		x, y = toOffset(c)
		box = rect{min(box.x0, x), min(box.y0, y), max(box.x1, x), max(box.y1, y)}
	}

	return box
}

// at returns the room of shape s with the upper left corner of its box on x0, y0.
func (s shape) at(x0, y0 int) (Room, rect) {
	if s.form != nil {
		return s.formAt(x0, y0)
	}
	box := rect{x0, y0, x0 + s.w - 1, y0 + s.h - 1}
	center := toAxial((box.x0+box.x1)/2, (box.y0+box.y1)/2) //nolint:mnd
	if s.bars != nil {
		center = toAxial(x0+s.midX, y0+s.midY)
	}
	cells := make([]ds.HexCoord, 0, s.w*s.h)
	for y := range s.h {
		for x := range s.w {
			c := toAxial(x0+x, y0+y)
			if s.radius > 0 && grid.Distance(c, center) > s.radius ||
				s.bars != nil && !slices.ContainsFunc(s.bars, func(b rect) bool { return x >= b.x0 && x <= b.x1 && y >= b.y0 && y <= b.y1 }) {
				continue
			}
			cells = append(cells, c)
		}
	}

	return Room{Cells: cells, Center: center}, box
}

// formAt is at for a shape with a form. A form moved to an odd row may be a cell wider or
// narrower than it was: the box is that of the cells.
func (s shape) formAt(x0, y0 int) (Room, rect) {
	from := boxOf(s.form)
	by := toAxial(0, y0-from.y0)
	cells := make([]ds.HexCoord, len(s.form))
	for i, c := range s.form {
		cells[i] = ds.HexCoord{Q: c.Q + by.Q, R: c.R + by.R}
	}
	right := x0 - boxOf(cells).x0
	for i := range cells {
		cells[i].Q += right
	}

	return Room{
		Cells:  cells,
		Center: ds.HexCoord{Q: s.center.Q + by.Q + right, R: s.center.R + by.R},
	}, boxOf(cells)
}

// anywhere puts a room of shape s somewhere on a cols×rows map, with a cell of rock
// around it for the walls; not ok if it does not fit.
func (s shape) anywhere(rng *rand.Rand, cols, rows int) (Room, rect, bool) {
	room, box := s.at(1+rng.IntN(max(1, cols-s.w-1)), 1+rng.IntN(max(1, rows-s.h-1)))

	return room, box, box.within(cols, rows)
}

// beside puts a room of shape s against the box p, on a side of it picked at random,
// with one cell of wall between them.
func (s shape) beside(rng *rand.Rand, p rect) (Room, rect) {
	// along picks where the room begins on a side of p from lo to hi, itself size long.
	along := func(lo, hi, size int) int {
		first, last := lo-size+minShared, hi-minShared+1
		return first + rng.IntN(last-first+1)
	}
	switch rng.IntN(4) { //nolint:mnd // sides
	case 0:
		return s.at(p.x1+2, along(p.y0, p.y1, s.h)) //nolint:mnd
	case 1:
		return s.at(p.x0-s.w-1, along(p.y0, p.y1, s.h))
	case 2: //nolint:mnd
		return s.at(along(p.x0, p.x1, s.w), p.y1+2) //nolint:mnd
	}

	return s.at(along(p.x0, p.x1, s.w), p.y0-s.h-1)
}

// within reports whether r is on a cols×rows map, with a cell of rock around it.
func (r rect) within(cols, rows int) bool {
	return r.x0 >= 1 && r.y0 >= 1 && r.x1 <= cols-2 && r.y1 <= rows-2
}
