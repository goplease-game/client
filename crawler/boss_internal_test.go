package crawler

import (
	"reflect"
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/game-server/ability"
)

// Whoever waits at the end depends on the adventure alone, and the rare one is rare.
func TestSomebodyWaitsAtTheEnd(t *testing.T) {
	const seeds = 5000
	met := map[FoeID]int{}
	for seed := range int64(seeds) {
		met[BossOf(seed, MaxDepth)]++
	}
	for i, f := range Bosses {
		share, want := 100*met[f.ID]/seeds, (100-rareBoss)/(len(Bosses)-1)
		if i == len(Bosses)-1 {
			want = rareBoss
		}
		if share < want-3 || share > want+3 {
			t.Errorf("%s waits in %d%% of adventures, want about %d%%", f.Name, share, want)
		}
		if got, ok := FoeByID(f.ID); !ok || got != f || slices.ContainsFunc(Foes, func(o Foe) bool { return o.ID == f.ID }) {
			t.Errorf("%s is not apart from the others", f.Name)
		}
		for _, e := range append([]Enemy{{Foe: f.ID, Skills: courts[f.ID].skills}}, courts[f.ID].guards...) {
			for _, id := range e.Abilities(MaxDepth) {
				if ability.ByID(id).ID != id {
					t.Errorf("%s with %s can do %q", e.Foe, f.Name, id)
				}
			}
		}
	}
}

func TestTheBossIsInTheHallWithTheWayOut(t *testing.T) {
	t.Parallel()

	for seed := range int64(90) {
		depth := MaxDepth * int(1+seed%3)
		l := Generate(seed, depth)
		packs := Packs(l)
		if !reflect.DeepEqual(packs, Packs(l)) {
			t.Fatal("the same level has another boss")
		}
		if n := len(l.Rooms[l.RoomAt(l.Exit)].Cells); n != 1+3*lastHall*(lastHall+1) {
			t.Errorf("seed %d: the hall has %d cells", seed, n)
		}
		found := 0
		for _, p := range packs {
			boss, ok := p.Boss()
			if !ok {
				continue
			}
			found++
			if boss.Foe != BossOf(seed, depth) || grid.Distance(boss.Cell, l.Exit) != 1 || len(p.Enemies) != 1+len(courts[boss.Foe].guards) {
				t.Errorf("seed %d: %+v wait at %v", seed, p.Enemies, l.Exit)
			}
			for _, e := range p.Enemies {
				if !l.IsFloor(e.Cell) || e.Cell == l.Exit || e.Boss {
					t.Errorf("seed %d: %+v stands wrong", seed, e)
				}
			}
		}
		if found != 1 {
			t.Errorf("seed %d: %d bosses", seed, found)
		}
	}
	for _, depth := range []int{MaxDepth - 1, MaxDepth + 1, 2*MaxDepth - 1} {
		for _, p := range Packs(Generate(1, depth)) {
			if _, ok := p.Boss(); ok {
				t.Errorf("a boss has come to level %d", depth)
			}
		}
	}
}

// Below the last level another boss waits each time.
func TestAnotherBossWaitsBelow(t *testing.T) {
	met := map[FoeID]bool{}
	for seed := range int64(200) {
		for depth := 2 * MaxDepth; depth <= 6*MaxDepth; depth += MaxDepth {
			id := BossOf(seed, depth)
			met[id] = true
			if id == BossOf(seed, depth-MaxDepth) {
				t.Fatalf("seed %d: %s waits on level %d again", seed, id, depth)
			}
		}
	}
	if len(met) != len(Bosses) {
		t.Errorf("only %v are met", met)
	}
}

// The stairs from the hall of a boss below the last level lead on down.
func TestExitBelowIsShutUntilTheBossIsBeaten(t *testing.T) {
	r := NewRun(3, 1)
	r.enter(2 * MaxDepth)
	if !r.Sealed() || len(r.Level.Stairs()) != 1 {
		t.Fatal("there is a way round the boss")
	}
	if ev := takeStairs(r); ev != EventDescended || r.Sealed() || r.Depth() != 2*MaxDepth+1 {
		t.Errorf("event %d, on level %d", ev, r.Depth())
	}
}

func TestTheWayOutIsShutUntilTheBossIsBeaten(t *testing.T) {
	r := NewRun(3, 1)
	r.enter(MaxDepth)
	exit := r.Level.Exit
	boss := slices.IndexFunc(r.packs, func(p Pack) bool { _, ok := p.Boss(); return ok })
	r.packs = r.packs[boss : boss+1]
	from := nearest(exit, 1, r.Level.IsFloor, func(c ds.HexCoord) bool { return grid.Distance(c, exit) == 3 })
	r.heroes[0].cell = from[0]
	r.look()
	if !r.seen[exit] || !r.Sealed() || r.CanWalkTo(exit) || r.WalkTo(exit) {
		t.Fatal("the way out is open")
	}

	// Got away from, the boss still keeps it.
	r.facing, r.fighting = 0, true
	foes := make([]FoeOutcome, len(r.packs[0].Enemies))
	for i, e := range r.packs[0].Enemies {
		foes[i] = FoeOutcome{HP: 5, Cell: e.Cell}
	}
	r.Escape([]HeroOutcome{{HP: 5, Cell: from[0]}}, [][]FoeOutcome{foes})
	if !r.Sealed() {
		t.Fatal("the way out has opened with the boss alive")
	}

	// Won where the way out is, the hero still has to take it.
	r.facing, r.fighting = 0, true
	r.EndBattle(true, []HeroOutcome{{HP: 5, Cell: exit}})
	if r.Sealed() || r.heroes[0].cell == exit || !r.WalkTo(exit) {
		t.Fatalf("the way out is shut, the hero is on %v", r.heroes[0].cell)
	}
	for range 10 * StepTicks {
		if r.Tick() == EventWon {
			return
		}
	}
	t.Error("the adventure goes on")
}
