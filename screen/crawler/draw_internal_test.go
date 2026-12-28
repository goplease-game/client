package crawler

import (
	"math"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
)

func TestEdgeDirsMatchCorners(t *testing.T) {
	for i, d := range edgeDirs {
		x0, y0 := hexCorner(0, 0, hexR, i)
		x1, y1 := hexCorner(0, 0, hexR, i+1)
		x, y := world(float64(d.Q), float64(d.R))
		if math.Hypot(x0+x1-x, y0+y1-y) > 1 {
			t.Errorf("edge %d is not the one toward %v", i, d)
		}
	}
}

func TestCornersThatStickOutAreRounded(t *testing.T) {
	c := ds.HexCoord{}
	l := &dungeon.Level{Floor: map[ds.HexCoord]bool{c: true}, Rocks: map[ds.HexCoord]bool{}}
	if got := cornersOf(l, c, true); got != (corners{true, true, true, true, true, true}) {
		t.Errorf("a lone cell: %v", got)
	}

	// Floor to the right takes both corners of that edge.
	l.Floor[edgeDirs[1]] = true
	if got := cornersOf(l, c, true); got != (corners{true, false, false, true, true, true}) {
		t.Errorf("with floor on the right: %v", got)
	}

	// So does a rock on the left.
	l.Rocks[edgeDirs[4]] = true
	if got := cornersOf(l, c, true); got != (corners{true, false, false, true, false, false}) {
		t.Errorf("with a rock on the left: %v", got)
	}
}

func TestRocksAreRoundedWhereTheyDoNotJoin(t *testing.T) {
	c := ds.HexCoord{}
	l := &dungeon.Level{Floor: map[ds.HexCoord]bool{}, Rocks: map[ds.HexCoord]bool{c: true}}
	for _, d := range edgeDirs {
		l.Floor[d] = true
	}
	if got := rockCornersOf(l, c); got != (corners{true, true, true, true, true, true}) {
		t.Errorf("a pillar: %v", got)
	}

	delete(l.Floor, edgeDirs[1])
	l.Rocks[edgeDirs[1]] = true
	if got := rockCornersOf(l, c); got != (corners{true, false, false, true, true, true}) {
		t.Errorf("with more rock on the right: %v", got)
	}
}

func TestThoseFoundShowInTheFog(t *testing.T) {
	near, far, unseen := ds.HexCoord{}, ds.HexCoord{Q: 1}, ds.HexCoord{Q: 2}
	s := &Screen{}
	s.reveal.shown = map[ds.HexCoord]bool{near: true, far: true}
	s.reveal.light = map[ds.HexCoord]float64{near: 1}
	for c, want := range map[ds.HexCoord]float64{near: 1, far: fogAlpha, unseen: 0} {
		if got := s.tokenAlpha(c); got != want {
			t.Errorf("a foe on %v is %v opaque, want %v", c, got, want)
		}
	}
}
