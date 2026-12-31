package crawler

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/goplease-game/client/grid"
)

// placed returns the rooms of a level with nothing dug between them but the doorways.
func placed(seed uint64, depth int) *layout {
	cols, rows := mapSize(depth)
	size := min(depth, fullDepth)
	p := &layout{
		l:   &Level{Depth: depth, Floor: cellsOf(Room{})},
		rng: rand.New(rand.NewPCG(seed, 1)), corners: rand.New(rand.NewPCG(seed, 2)), //nolint:gosec // a test
		cols: cols, rows: rows,
	}
	p.placeRooms(size, baseRooms+roomsPerDepth*size)

	return p
}

// The rooms of a doorway have one cell of wall between them, and one walks from one to
// the other through it alone. No doorway leads to the hall of a boss.
func TestDoorways(t *testing.T) {
	t.Parallel()

	doors, dense, levels := 0, 0, 0
	for seed := range uint64(60) {
		for depth := 1; depth <= MaxDepth; depth += 3 {
			p := placed(seed, depth)
			levels++
			doors += len(p.doors)
			if 2*len(p.doors) > len(p.l.Rooms) {
				dense++
			}
			for i := range p.boxes {
				for j := range i {
					if p.boxes[i].overlaps(p.boxes[j], 1) {
						t.Fatalf("seed %d depth %d: rooms %d and %d have no wall between them", seed, depth, j, i)
					}
				}
			}
			for _, d := range p.doors {
				if p.l.HasBoss() && slices.Contains(d[:], 0) {
					t.Fatalf("seed %d depth %d: a doorway to the hall of the boss", seed, depth)
				}
				if !p.boxes[d[0]].overlaps(p.boxes[d[1]], 2) { //nolint:mnd
					t.Fatalf("seed %d depth %d: rooms %v are apart", seed, depth, d)
				}
				if _, ok := p.l.distances(p.l.Rooms[d[0]].Center)[p.l.Rooms[d[1]].Center]; !ok {
					t.Fatalf("seed %d depth %d: no way through the doorway of %v", seed, depth, d)
				}
			}
		}
	}
	if share := 100 * dense / levels; doors == 0 || share < 15 || share > 45 {
		t.Errorf("%d%% of the levels have most rooms wall to wall", share)
	}
}

// Rocks stay in the rooms they are of, whatever the doorways, and off their middles.
func TestRocksStayInTheirRooms(t *testing.T) {
	t.Parallel()

	for seed := range int64(40) {
		for depth := 1; depth <= MaxDepth; depth++ {
			l := Generate(seed, depth)
			for i, room := range l.Rooms {
				if !l.IsFloor(room.Center) {
					t.Errorf("seed %d depth %d: the middle of room %d is rock", seed, depth, i)
				}
			}
			for c := range l.Rocks {
				if l.RoomAt(c) < 0 {
					t.Errorf("seed %d depth %d: a rock at %v is in no room", seed, depth, c)
				}
			}
		}
	}
}

// Huge rooms are rare, and never two on a level; long ones lie both ways.
func TestRoomSizes(t *testing.T) {
	t.Parallel()

	const levels = 400
	huge, wide, tall, rooms := 0, 0, 0, 0
	for seed := range uint64(levels) {
		p := placed(seed, 1+int(seed%(MaxDepth-1))) //nolint:gosec // small
		here := 0
		for _, room := range p.l.Rooms {
			box := boxOf(room.Cells)
			w, h := box.x1-box.x0+1, box.y1-box.y0+1
			rooms++
			switch {
			case len(room.Cells) >= hugeCells:
				here++
			case w >= longRoom && h < narrowRoom+narrowSpread:
				wide++
			case h >= longRoom && w < narrowRoom+narrowSpread:
				tall++
			}
		}
		if here > 1 {
			t.Errorf("seed %d: %d huge rooms", seed, here)
		}
		huge += here
	}
	if share := 100 * huge / levels; share < 10 || share > 30 {
		t.Errorf("%d%% of the levels have a huge room", share)
	}
	for _, n := range []int{wide, tall} {
		if share := 100 * n / rooms; share < 3 || share > 15 {
			t.Errorf("%d wide and %d tall of %d rooms are long", wide, tall, rooms)
		}
	}
}

// A huge room has two or three packs, too far apart to come to each other's fights at once,
// and no two of the level leave the same things.
func TestHugeRoomsHaveMorePacks(t *testing.T) {
	t.Parallel()

	rooms, met := 0, map[int]int{}
	for seed := range int64(150) {
		depth := 1 + int(seed%(MaxDepth+2))
		l := Generate(seed, depth)
		packs, sources, roles := Packs(l), map[int]bool{}, rolesOf(l)
		for _, p := range packs {
			if sources[p.source()] {
				t.Errorf("seed %d depth %d: two packs of room %d are alike", seed, depth, p.Room)
			}
			sources[p.source()] = true
		}
		for i, room := range l.Rooms {
			var here []Pack
			for _, p := range packs {
				if p.Room == i {
					here = append(here, p)
				}
			}
			if len(room.Cells) < hugeCells {
				if len(here) > 1 && roles[i] != roleBarracks {
					t.Errorf("seed %d depth %d: %d packs in a room of %d cells", seed, depth, len(here), len(room.Cells))
				}
				continue
			}
			if room.Center == l.Start {
				if len(here) > 0 {
					t.Errorf("seed %d depth %d: foes where the party comes in", seed, depth)
				}
				continue
			}
			rooms++
			met[len(here)]++
			for n, p := range here {
				for _, o := range here[:n] {
					for _, e := range p.Enemies {
						for _, f := range o.Enemies {
							if d := grid.Distance(e.Cell, f.Cell); d < packsApart {
								t.Errorf("seed %d depth %d: two packs are %d cells apart", seed, depth, d)
							}
						}
					}
				}
			}
		}
	}
	if met[0]+met[1] > rooms/5 || met[2] == 0 || met[3] == 0 || met[2]+met[3]+met[0]+met[1] != rooms {
		t.Errorf("huge rooms by packs in them: %v", met)
	}
	t.Logf("huge rooms by packs in them: %v", met)
}

// Every plan makes whole levels, and of the kind it is to.
func TestPlans(t *testing.T) {
	t.Parallel()

	met := map[plan]int{}
	for seed := range uint64(300) {
		depth := 1 + int(seed%MaxDepth) //nolint:gosec // small
		p := placed(seed, depth)
		met[p.plan]++
		for i, box := range p.boxes {
			if !p.suits(box) {
				t.Errorf("seed %d depth %d: room %d is not where plan %d has it", seed, depth, i, p.plan)
			}
		}
		if want := baseRooms + roomsPerDepth*min(depth, fullDepth); 2*len(p.boxes) < want { // caves are large
			t.Errorf("seed %d depth %d: %d rooms of %d by plan %d", seed, depth, len(p.boxes), want, p.plan)
		}
		p.join()
		if !p.l.connected() {
			t.Errorf("seed %d depth %d: plan %d is in pieces", seed, depth, p.plan)
		}
		if p.plan == planWings && !p.oneWay() {
			t.Errorf("seed %d depth %d: there is more than one way between the wings", seed, depth)
		}
	}
	t.Log(met)
	for n := range plan(planCount) {
		if met[n] == 0 {
			t.Errorf("there are no levels by plan %d", n)
		}
	}
}

// oneWay reports whether the floor along the middle column of the map is one passage.
func (p *layout) oneWay() bool {
	parts, was := 0, false
	for y := -5; y < p.rows+5; y++ {
		is := p.l.Floor[toAxial(p.cols/2, y)]
		if is && !was {
			parts++
		}
		was = is
	}

	return parts == 1
}
