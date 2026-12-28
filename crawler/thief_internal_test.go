package crawler

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// robbedRun is a party of two that has used its chalk, with the thief on his way.
func robbedRun(t *testing.T, seed int64) *Run {
	t.Helper()
	r := NewRun(seed, 2)
	r.hasMap = true
	r.sendThief(rand.New(rand.NewPCG(uint64(seed), 1)))
	if r.thief == nil {
		t.Fatalf("seed %d: no thief comes", seed)
	}
	if c := r.thief.cell; r.Visible(c) || !r.Level.IsFloor(c) || r.Level.inVault(c) {
		t.Fatalf("seed %d: he comes on %v", seed, c)
	}

	return r
}

// pace has the first hero walk to and fro by the way in, and ticks r.
func pace(r *Run) {
	if !r.Walking() {
		h := &r.heroes[0]
		for _, c := range h.cell.Neighbors() {
			if r.vacant(c) && (len(h.path) == 0 || grid.Distance(c, r.Level.Start) < grid.Distance(h.path[0], r.Level.Start)) {
				h.path = []ds.HexCoord{c}
			}
		}
	}
	r.Tick()
}

// tickUntil ticks r until done, the party walking, for four minutes at most.
func tickUntil(t *testing.T, r *Run, what string, done func() bool) {
	t.Helper()
	for range 240 * TicksPerSecond {
		if done() {
			return
		}
		pace(r)
	}
	t.Fatalf("seed %d: %s, the thief being %+v", r.Seed, what, r.thief)
}

func TestTheThiefTakesTheChalkAndHides(t *testing.T) {
	for seed := range int64(30) {
		r := robbedRun(t, seed)
		foes := r.foes
		tickUntil(t, r, "the chalk is not stolen", func() bool { return !r.HasMap() })
		if d := min(grid.Distance(r.thief.cell, r.Hero(0)), grid.Distance(r.thief.cell, r.Hero(1))); d > 1 || !r.thief.fled {
			t.Fatalf("seed %d: stolen from %d cells away: %+v", seed, d, r.thief)
		}
		from := r.thief.cell
		tickUntil(t, r, "he does not hide", func() bool { return r.thief == nil })
		i := slices.IndexFunc(r.Packs(), func(p Pack) bool { return p.Room == thiefPack })
		if i < 0 || r.foes != foes+1 {
			t.Fatalf("seed %d: he is no foe: %+v", seed, r.Packs())
		}
		e := r.Packs()[i].Enemies[0]
		if e.Foe != FoeChok || !r.Level.IsFloor(e.Cell) || e.Cell == from {
			t.Fatalf("seed %d: he is %+v, having run from %v", seed, e, from)
		}
		if !slices.ContainsFunc(r.Packs(), func(p Pack) bool {
			return p.Room != thiefPack && slices.ContainsFunc(p.Enemies, func(o Enemy) bool { return grid.Distance(o.Cell, e.Cell) <= 2 })
		}) {
			t.Fatalf("seed %d: he hides on %v, with no foes by", seed, e.Cell)
		}
		if !r.Visible(e.Cell) && !r.Packs()[i].Hiding() {
			t.Errorf("seed %d: he is told of before he is found", seed)
		}
		if slices.Contains(r.Bag(), ItemChalk) {
			t.Fatalf("seed %d: the chalk is in the bag", seed)
		}

		// Beaten, he gives it back, to be used as any other.
		r.facing, r.fighting, r.joined = i, true, nil
		r.EndBattle(true, []HeroOutcome{{HP: 5, Cell: r.Hero(0)}, {HP: 5, Cell: r.Hero(1)}})
		n := 0
		for _, id := range r.Bag() {
			if id == ItemChalk {
				n++
			}
		}
		if n != 1 || r.HasMap() || !r.Use(slices.Index(r.Bag(), ItemChalk)) || !r.HasMap() {
			t.Fatalf("seed %d: the party has %d chalks back", seed, n)
		}
	}
}

func TestTheThiefComesFiveTimesInAHundred(t *testing.T) {
	r := NewRun(3, 1)
	const n = 4000
	came := 0
	for i := range n {
		r.hasMap, r.thief, r.thiefCame, r.ticks = false, nil, false, i
		r.bag = []ItemID{ItemChalk}
		if !r.Use(0) || !r.HasMap() {
			t.Fatal("the chalk is not used")
		}
		if r.thief != nil {
			came++
		}
	}
	if came < n*3/100 || came > n*7/100 {
		t.Errorf("he came %d times of %d", came, n)
	}
}

// The way he goes is the same after a save, and he does not follow the party down.
func TestTheThiefIsSaved(t *testing.T) {
	for _, fled := range []bool{false, true} {
		r := robbedRun(t, 5)
		if fled {
			tickUntil(t, r, "the chalk is not stolen", func() bool { return !r.HasMap() })
		}
		for range 3 {
			pace(r)
		}
		got := reload(t, r)
		r.wake()
		if got.thief == nil || *got.thief != *r.thief {
			t.Fatalf("read back he is %+v, was %+v", got.thief, r.thief)
		}
		got.ticks = r.ticks
		for range 600 {
			pace(r)
			pace(got)
		}
		at, _, step, ok := r.Thief()
		if at2, _, step2, ok2 := got.Thief(); at != at2 || step != step2 || ok != ok2 || len(r.packs) != len(got.packs) {
			t.Errorf("he goes to %v and to %v", at, at2)
		}
	}
	r := robbedRun(t, 5)
	r.enter(2)
	if r.thief != nil {
		t.Error("he follows the party down")
	}
}

// He comes once in an adventure, on another level and after a save too.
func TestTheThiefComesOnce(t *testing.T) {
	r := robbedRun(t, 5)
	r.enter(2)
	r = reload(t, r)
	for i := range 1000 {
		r.hasMap, r.ticks, r.bag = false, i, []ItemID{ItemChalk}
		if r.Use(0); r.thief != nil {
			t.Fatal("he comes again")
		}
	}
}

// He stands while the party does, and is a tenth quicker than it.
func TestTheThiefMovesAsThePartyDoes(t *testing.T) {
	r := robbedRun(t, 5)
	from := r.thief.cell
	for range 300 {
		r.Tick()
	}
	if r.thief.cell != from || r.thief.step != 0 {
		t.Fatalf("the party stands, and he goes from %v to %v", from, r.thief.cell)
	}

	// He ends the step he is taking, but no other.
	pace(r)
	to := r.thief.next
	r.heroes[0].path, r.heroes[0].step = nil, 0
	for range 300 {
		r.Tick()
	}
	if to == from || r.thief.cell != to || r.thief.step != 0 {
		t.Fatalf("he stands on %v, having stepped from %v to %v", r.thief.cell, from, to)
	}
	owed := r.thief.owed

	steps := 0
	r.thief.cell, r.thief.next, r.thief.fled = from, from, false
	r.heroes[0].path = make([]ds.HexCoord, 100) // a long way, on the spot
	for i := range r.heroes[0].path {
		r.heroes[0].path[i] = r.heroes[0].cell
	}
	at := from
	for range owed + 9*StepTicks {
		r.Tick()
		if r.thief == nil || r.thief.fled {
			t.Fatal("he came too near for the test")
		}
		if r.thief.cell != at {
			at = r.thief.cell
			steps++
		}
	}
	if steps != 10 {
		t.Errorf("he takes %d steps while a hero takes 9", steps)
	}
}

// With nobody but those of a secret room left on the level the thief does not come, and one
// on his way leaves.
func TestTheThiefNeedsCompany(t *testing.T) {
	r := NewRun(5, 1)
	r.packs = nil
	for i := range 1000 {
		r.hasMap, r.ticks, r.bag = false, i, []ItemID{ItemChalk}
		if !r.Use(0) || r.thief != nil || r.thiefCame {
			t.Fatal("he comes to a level with no foes")
		}
	}

	r = robbedRun(t, 5)
	r.packs = nil
	if r.Tick(); r.thief != nil || !r.HasMap() {
		t.Error("he stays with no foes to run off to")
	}
}
