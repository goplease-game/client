package crawler

import (
	"math/rand/v2"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// bareRoom is a level of one room of shape s, with no rock in it.
func bareRoom(s shape) *Level {
	room, _ := s.at(10, 10)

	return &Level{Floor: cellsOf(room), Rocks: map[ds.HexCoord]bool{}, Rooms: []Room{room}}
}

// Whatever its shape a room is in one piece, on its place, and the stairs fit in its middle.
func TestShapesAreWhole(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 1)) //nolint:gosec // a test
	for _, pick := range []func(*rand.Rand, int) shape{randomHall, longShape, jointShape, hollowShape, caveShape} {
		for n := range 300 {
			s := pick(rng, 1+n%fullDepth)
			room, box := s.at(10, 10+n%2)
			l := &Level{Floor: cellsOf(room), Rooms: []Room{room}}
			if !l.inOnePiece(room) || !l.surrounded(room.Center) {
				t.Fatalf("%+v is in pieces, or has no middle", s)
			}
			if box != boxOf(room.Cells) || box.x0 != 10 || box.y0 != 10+n%2 {
				t.Fatalf("%+v is in %v, not %v", s, boxOf(room.Cells), box)
			}
			if len(room.Cells) < roomW*roomH || len(room.Cells) >= hugeCells {
				t.Fatalf("%+v has %d cells", s, len(room.Cells))
			}
		}
	}
}

// Rocks set in a pattern leave the room in one piece and its middle free.
func TestPatterns(t *testing.T) {
	rng := rand.New(rand.NewPCG(2, 2)) //nolint:gosec // a test
	kinds := map[string]int{}
	for range 1500 {
		s := randomShape(rng, 5)
		if rng.IntN(10) == 0 {
			s = hugeShape(rng)
		}
		l := bareRoom(s)
		room := l.Rooms[0]
		rocks := l.patternIn(rng, room)
		cells := 0
		for _, rock := range rocks {
			l.stand(rock)
			cells += len(rock)
		}
		if !l.inOnePiece(room) || !l.surrounded(room.Center) {
			t.Fatalf("%+v is cut in pieces by %v", s, rocks)
		}
		if len(l.Rocks) != cells {
			t.Fatalf("rocks of %+v lie on each other: %v", s, rocks)
		}
		switch {
		case rocks == nil:
			kinds["none"]++
		case cells > len(rocks):
			kinds["walls"]++
		case grid.Distance(rocks[0][0], room.Center) == circleRadius && grid.Distance(rocks[len(rocks)-1][0], room.Center) == circleRadius:
			kinds["circle"]++
		default:
			kinds["rows"]++
		}
	}
	t.Log(kinds)
	for _, kind := range []string{"walls", "circle", "rows"} {
		if kinds[kind] == 0 {
			t.Errorf("no %s: %v", kind, kinds)
		}
	}
}
