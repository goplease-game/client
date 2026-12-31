package crawler

import (
	"math/rand/v2"
	"testing"

	"github.com/goplease-game/client/ds"
)

// theirHall is the hall of a player's screenshot, with small rocks all about.
func theirHall() *Level {
	l := &Level{Floor: map[ds.HexCoord]bool{}, Rocks: map[ds.HexCoord]bool{}}
	center := ds.HexCoord{Q: 20, R: 20}
	l.Rooms = []Room{{Cells: disc(center, 6), Center: center}}
	for _, c := range l.Rooms[0].Cells {
		l.Floor[c] = true
	}
	for _, c := range [...][2]int{
		{-1, -4}, {0, -4}, {-1, -3}, {2, -4}, {5, -5}, {5, -4}, {3, -2}, {-4, 0}, {-3, 0}, {-4, 1},
		{3, 0}, {4, 0}, {-1, 2}, {-3, 3}, {-3, 5}, {0, 4}, {-1, 5}, {0, 5},
	} {
		at := ds.HexCoord{Q: center.Q + c[0], R: center.R + c[1]}
		delete(l.Floor, at)
		l.Rocks[at] = true
	}

	return l
}

// Whatever the numbers, some of the many small rocks of a hall become a crag.
func TestSmallRocksOfAHallJoin(t *testing.T) {
	for seed := range uint64(100) {
		l := theirHall()
		l.joinRocks(rand.New(rand.NewPCG(seed, cragStream)), nil)
		most := 0
		for c := range l.Rocks {
			most = max(most, len(l.rockOf(c)))
		}
		if most < minCrag {
			t.Errorf("seed %d: the largest rock has %d cells", seed, most)
		}
		if !l.inOnePiece(l.Rooms[0]) || l.Rocks[l.Rooms[0].Center] {
			t.Errorf("seed %d: the hall is cut in two", seed)
		}
	}
}
