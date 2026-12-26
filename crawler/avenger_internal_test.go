package crawler

import (
	"slices"
	"testing"

	"github.com/goplease-game/client/grid"
)

// avengedRun is a party of two on level depth, with the avenger after it. Nobody else is there.
func avengedRun(t *testing.T, seed int64, depth int) *Run {
	t.Helper()
	r := NewRun(seed, 2)
	r.revenge = depth
	r.enter(depth)
	r.packs = nil
	r.Tick()
	if r.hunter() >= 0 {
		t.Fatalf("seed %d: he is there at once", seed)
	}
	r.seenFloor = r.floorToSee()
	r.Tick()
	n := r.hunter()
	if n < 0 {
		t.Fatalf("seed %d: he does not come", seed)
	}
	if e := r.packs[n].Enemies[0]; e.Foe != FoeChuk || r.Visible(e.Cell) || !r.Level.IsFloor(e.Cell) || r.Level.inVault(e.Cell) || r.revenge != 0 {
		t.Fatalf("seed %d: he comes as %+v", seed, e)
	}

	return r
}

// Whoever beats the thief has his brother to face, on one of the next levels.
func TestTheThiefIsAvenged(t *testing.T) {
	due := map[int]bool{}
	for seed := range int64(20) {
		r := NewRun(seed, 1)
		r.packs = []Pack{{Room: thiefPack, hidden: true, prize: ItemChalk, Enemies: []Enemy{{Foe: FoeChok, Cell: r.Level.Exit, Aggro: minAggro}}}}
		r.facing, r.fighting = 0, true
		r.Escape([]HeroOutcome{{HP: 5, Cell: r.Hero(0)}}, [][]FoeOutcome{{{HP: 1, Cell: r.Level.Exit}}})
		if r.revenge != 0 {
			t.Fatal("he is avenged alive")
		}
		r.facing, r.fighting = 0, true
		r.EndBattle(true, []HeroOutcome{{HP: 5, Cell: r.Hero(0)}})
		if r.revenge < 2 || r.revenge > 1+avengerWait {
			t.Fatalf("seed %d: the avenger comes on level %d", seed, r.revenge)
		}
		due[r.revenge] = true
	}
	if len(due) != avengerWait {
		t.Errorf("he comes on levels %v only", due)
	}

	r := NewRun(1, 1)
	r.enter(MaxDepth)
	r.swearRevenge()
	if r.revenge != 0 {
		t.Errorf("he comes on level %d of %d", r.revenge, MaxDepth)
	}
}

func TestTheAvengerHuntsTheParty(t *testing.T) {
	for seed := range int64(20) {
		r := avengedRun(t, seed, 2)
		from := r.packs[0].Enemies[0].Cell
		for range 300 {
			r.Tick()
		}
		if r.packs[0].Enemies[0].Cell != from {
			t.Fatalf("seed %d: he goes while the party stands", seed)
		}
		for n := 0; !r.Fighting(); n++ {
			if n > 400*TicksPerSecond {
				at, next, _, _, _ := r.Hunter()
				t.Fatalf("seed %d: he does not get to the party, being on %v on the way to %v", seed, at, next)
			}
			pace(r)
		}
		e := r.packs[r.facing].Enemies[0]
		if d := min(grid.Distance(e.Cell, r.Hero(0)), grid.Distance(e.Cell, r.Hero(1))); e.Foe != FoeChuk || d > minAggro+1 { // a hero ends the step they are taking
			t.Fatalf("seed %d: the party fights %+v from %d cells away", seed, e, d)
		}

		// Once they have fought he is a foe as any other.
		at := e.Cell
		r.Escape([]HeroOutcome{{HP: 5, Cell: r.Hero(0)}, {HP: 5, Cell: r.Hero(1)}}, [][]FoeOutcome{{{HP: 3, Cell: at}}})
		if r.hunter() >= 0 || len(r.packs) != 1 {
			t.Fatalf("seed %d: he hunts on: %+v", seed, r.packs)
		}
	}
}

// He is fat: the party can walk away from him.
func TestTheAvengerIsSlow(t *testing.T) {
	if avengerStepTicks <= StepTicks {
		t.Errorf("he takes %d ticks to a cell, a hero %d", avengerStepTicks, StepTicks)
	}
}

// Left behind, he comes on the next level, but not to a place to rest; and a save keeps him.
func TestTheAvengerDoesNotGiveUp(t *testing.T) {
	r := avengedRun(t, 5, 3)
	r = reload(t, r)
	if r.hunter() < 0 {
		t.Fatal("he is gone after a save")
	}
	r.arrive(newRest(r.Seed, 3, KeeperSmith))
	r.seenFloor = r.floorToSee()
	r.Tick()
	if r.hunter() >= 0 || r.revenge == 0 {
		t.Fatalf("he is in the place to rest: %+v, %d", r.packs, r.revenge)
	}
	r = reload(t, r)
	r.enter(4)
	r.seenFloor = r.floorToSee()
	r.Tick()
	if !slices.ContainsFunc(r.packs, func(p Pack) bool { return p.Room == avengerPack && p.Hunting() }) {
		t.Error("he does not come after the party")
	}
}
