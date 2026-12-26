package crawler

import (
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
)

// A hall with two ways out, one to a long corridor and one to a niche of two cells.
func TestUnexplored(t *testing.T) {
	r := NewRun(1, 1)
	hall := disc(ds.HexCoord{}, 2)
	r.Level = &Level{Floor: map[ds.HexCoord]bool{}, Rocks: map[ds.HexCoord]bool{}, Rooms: []Room{{Cells: hall}}}
	r.seen = map[ds.HexCoord]bool{}
	for _, c := range hall {
		r.Level.Floor[c], r.seen[c] = true, true
	}
	corridor := func(dir, n int) (cells []ds.HexCoord) {
		for i := range n {
			c := along(ds.HexCoord{}, ring[dir], 3+i)
			r.Level.Floor[c] = true
			cells = append(cells, c)
		}

		return cells
	}
	way := corridor(0, 6)
	corridor(3, minUnexplored-1)

	if got, want := r.Unexplored(), along(ds.HexCoord{}, ring[0], 2); !slices.Equal(got, []ds.HexCoord{want}) {
		t.Fatalf("not gone on from %v, want %v", got, want)
	}
	// The mark goes with the party, and is gone once it has seen where the way ends.
	r.seen[way[0]], r.seen[way[1]] = true, true
	if got := r.Unexplored(); !slices.Equal(got, way[1:2]) {
		t.Fatalf("half way there is %v, want %v", got, way[1])
	}
	for _, c := range way {
		r.seen[c] = true
	}
	if got := r.Unexplored(); len(got) != 0 {
		t.Fatalf("all is seen but %v", got)
	}
}

// Two ways to one dark place are two marks, but for those next to each other.
func TestUnexploredFromTwoSides(t *testing.T) {
	for _, apart := range [...]int{3, waysApart + 2} {
		r := NewRun(1, 1)
		r.Level = &Level{Floor: map[ds.HexCoord]bool{}, Rocks: map[ds.HexCoord]bool{}}
		r.seen = map[ds.HexCoord]bool{}
		for q := range apart + 2 {
			seen := ds.HexCoord{Q: q}
			r.Level.Floor[seen], r.seen[seen] = true, true
			r.Level.Floor[ds.HexCoord{Q: q - 1, R: 2}] = true
		}
		r.Level.Floor[ds.HexCoord{R: 1}], r.Level.Floor[ds.HexCoord{Q: apart, R: 1}] = true, true
		want := 1
		if apart > waysApart {
			want = 2
		}
		if got := r.Unexplored(); len(got) != want {
			t.Errorf("%d cells apart the ways are %v, want %d", apart, got, want)
		}
	}
}
