package crawler

import (
	"slices"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
)

// TestMinimapFitsWholeLevel checks that a level seen all over fits the
// mini-map, margin kept, on every depth.
func TestMinimapFitsWholeLevel(t *testing.T) {
	for depth := 1; depth <= dungeon.MaxDepth; depth++ {
		cells := levelCells(dungeon.Generate(7, depth))
		var m minimap
		m.frame(cellBounds(cells))

		for _, c := range cells {
			x, y := m.toMap(world(float64(c.Q), float64(c.R)))
			if x < minimapPad-1 || y < minimapPad-1 || x > minimapW-minimapPad+1 || y > minimapH-minimapPad+1 {
				t.Fatalf("depth %d: %v is at (%.1f, %.1f), outside the %d×%d map", depth, c, x, y, minimapW, minimapH)
			}
		}
	}
}

// TestMinimapCentersSeen checks that what is seen sits in the map's middle
// and is not blown up past minimapMaxScale: the map tells nothing of where
// the level's edges are.
func TestMinimapCentersSeen(t *testing.T) {
	var m minimap
	m.frame(1000, 2000, 1200, 2100)
	if m.scale != minimapMaxScale {
		t.Fatalf("a small seen part is drawn %.3f to a pixel, not %.3f", m.scale, minimapMaxScale)
	}
	if x, y := m.toMap(1100, 2050); x != minimapW/2 || y != minimapH/2 {
		t.Fatalf("the seen part's middle is at (%.1f, %.1f)", x, y)
	}
}

func TestMinimapRectRightMiddle(t *testing.T) {
	var m minimap
	r := m.rect(1280, 720)
	if r.Max.X != 1280-hudPadding || r.Min.Y != (720-minimapH)/2 || r.Dx() != minimapW || r.Dy() != minimapH {
		t.Fatalf("mini-map at %v", r)
	}
}

// walkAll walks run's party to c, on past every stop at the sight of foes.
func walkAll(run *dungeon.Run, c ds.HexCoord) {
	for range 10 {
		run.WalkTo(c)
		for run.Walking() {
			run.Update(tick)
		}
	}
}

// foeSeen returns where a foe the party has seen stands.
func foeSeen(run *dungeon.Run) (at ds.HexCoord, ok bool) {
	for _, p := range run.Packs() {
		for _, e := range p.Enemies {
			if run.Seen(e.Cell) {
				return e.Cell, true
			}
		}
	}

	return ds.HexCoord{}, false
}

// frontier returns the cell nearest the hero with floor not seen yet by it,
// always the same one of those as near.
func frontier(run *dungeon.Run) ds.HexCoord {
	best, steps := run.Hero(0), 0
	for c := range run.Level.Floor {
		nbs := c.Neighbors()
		if !run.CanWalkTo(c) || c == run.Level.Exit || !slices.ContainsFunc(nbs[:], func(n ds.HexCoord) bool {
			return run.Level.IsFloor(n) && !run.Seen(n)
		}) {
			continue
		}
		n := len(run.PlanPath(c))
		if n > 0 && (steps == 0 || n < steps || n == steps && (c.Q < best.Q || c.Q == best.Q && c.R < best.R)) {
			best, steps = c, n
		}
	}

	return best
}

// TestMinimapMarksWhatIsFound checks that foes and closed chests are marked
// once the party has seen where they are, not before, and still are when out
// of sight.
func TestMinimapMarksWhatIsFound(t *testing.T) {
	outOfSight := 0
	for seed := int64(1); seed <= 20; seed++ {
		run := dungeon.NewRun(seed, 1)
		start := run.Hero(0)
		for range 100 {
			if _, ok := foeSeen(run); ok {
				break
			}
			run.WalkTo(frontier(run))
			for run.Walking() {
				run.Update(tick)
			}
		}
		// Seen from too near, the foe attacks, and there is no way back.
		walkAll(run, start)
		if at, ok := foeSeen(run); ok && !run.Visible(at) {
			outOfSight++
		}

		marked := map[ds.HexCoord]bool{}
		for _, m := range marksOf(run) {
			marked[m.at] = true
		}
		for _, p := range run.Packs() {
			for _, e := range p.Enemies {
				if marked[e.Cell] != run.Seen(e.Cell) {
					t.Errorf("seed %d: a foe, seen %v, is marked: %v", seed, run.Seen(e.Cell), marked[e.Cell])
				}
			}
		}
		if c, ok := run.Whisperer(); !ok || marked[c] != run.Seen(c) {
			t.Errorf("seed %d: the whisperer, seen %v, is marked: %v", seed, run.Seen(c), marked[c])
		}
		for _, c := range run.Chests() {
			if marked[c.Cell] != (run.Seen(c.Cell) && !c.Open) {
				t.Errorf("seed %d: a chest, seen %v, open %v, is marked: %v", seed, run.Seen(c.Cell), c.Open, marked[c.Cell])
			}
		}
	}
	if outOfSight == 0 {
		t.Error("no foe was found and left out of sight")
	}
	t.Logf("foes left out of sight on %d levels", outOfSight)
}
