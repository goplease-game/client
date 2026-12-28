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
			run.Tick()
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
				run.Tick()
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

// Chalk draws the map in the order the party has found its way, and in no more than
// sketchTime, however much there is.
func TestChalkDrawsTheMapAsItWasFound(t *testing.T) {
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	s.follow(tick)
	first := len(s.mini.found)
	for range 30 {
		s.run.WalkTo(frontier(s.run))
		for s.run.Walking() {
			s.run.Tick()
			s.follow(tick)
		}
	}
	start := s.run.Level.Start
	if n := s.mini.found[start]; n != 0 || first == 0 || len(s.mini.found) <= first {
		t.Fatalf("the way in is cell %d, %d were seen from it, %d in all", n, first, len(s.mini.found))
	}

	s.mini.sketch()
	last, was := s.run.Hero(0), 0
	if !s.mini.onMap(start) && s.mini.sketchRate == 0 {
		t.Fatal("the map is not being drawn")
	}
	n := 0
	for ; s.mini.sketchRate > 0; n++ {
		drawn := 0
		for c := range s.mini.found {
			if s.mini.onMap(c) {
				drawn++
			}
		}
		if drawn < was || n > 0 && !s.mini.onMap(start) {
			t.Fatalf("%d cells are drawn after %d", drawn, was)
		}
		was = drawn
		s.follow(tick)
	}
	if secs := float64(n) * tick; secs > sketchTime+tick || secs < 0.5 {
		t.Errorf("the map took %.1f s", secs)
	}
	if !s.mini.onMap(last) {
		t.Error("not all of the map is drawn")
	}
}

func TestLargeMapTakesNoLonger(t *testing.T) {
	m := minimap{found: map[ds.HexCoord]int{}}
	for i := range 3000 {
		m.found[ds.HexCoord{Q: i}] = i
	}
	m.sketch()
	if secs := m.sketchEnd / m.sketchRate; secs > sketchTime {
		t.Errorf("the map takes %.1f s", secs)
	}
}

// explored is a party that has explored so much of a level, one way left.
type explored struct{ floor, percent int }

func (e *explored) SeenFloor() int            { return e.floor }
func (e *explored) Explored() int             { return e.percent }
func (e *explored) Unexplored() []ds.HexCoord { return []ds.HexCoord{{Q: 1}} }

// Where the party has not gone on is shown late, and only to one who finds nothing new.
func TestMinimapShowsOpenWaysLate(t *testing.T) {
	var m minimap
	e := &explored{floor: 100, percent: openExplored}
	wait := func(secs int) {
		for range secs {
			m.lookForOpen(e, 1)
		}
	}
	wait(openAfter * 2)
	if m.open != nil {
		t.Fatal("it shows with too little explored")
	}
	e.floor, e.percent = 101, openExplored+1
	wait(openAfter) // the first second is for what has just been seen
	if m.open != nil {
		t.Fatal("it shows too early")
	}
	wait(1)
	if len(m.open) == 0 || m.openAlpha() > 0.01 {
		t.Fatalf("%v shows, %.2f bright", m.open, m.openAlpha())
	}
	m.lookForOpen(e, openFlash/2)
	if m.openAlpha() < 0.99 {
		t.Fatalf("half a flash on it is %.2f bright", m.openAlpha())
	}
	for _, tc := range []struct {
		after  float64
		bright bool
	}{
		{1.5 * openFlash, true},
		{2.5 * openFlash, false},
		{openAfter - 0.1, false},
		{openAfter + openFlash/2, true},
		{openAfter + 2.5*openFlash, false},
	} {
		m.idle = openAfter + tc.after
		if got := m.openAlpha() > 0.99; got != tc.bright {
			t.Errorf("%.1f seconds on it is %.2f bright", tc.after, m.openAlpha())
		}
	}
	e.floor++
	wait(1)
	if m.open != nil {
		t.Fatal("it shows on after something new is seen")
	}
}
