package crawler

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/goplease-game/client/grid"
)

// farmRun is a run with the farm on level depth, and the party beside; nil if it is not there.
func farmRun(seed int64, depth int, what FarmCase) *Run {
	r := NewRun(seed, 1)
	r.farmCame = true // no other
	for r.Depth() < depth {
		r.descend()
	}
	r.bringFarm(rand.New(rand.NewPCG(uint64(seed), 1))) //nolint:gosec // a test
	if r.farm == nil {
		return nil
	}
	r.farm.Case = what
	for _, c := range r.farm.Cells {
		if free := nearest(c, 1, r.Level.IsFloor, r.vacant); len(free) > 0 && grid.Distance(c, free[0]) == 1 {
			r.heroes[0] = walker{cell: free[0]}
			r.look()
			return r
		}
	}

	return nil
}

func anyFarm(t *testing.T, what FarmCase) *Run {
	t.Helper()
	for seed := range int64(50) {
		if r := farmRun(seed, 3, what); r != nil {
			return r
		}
	}
	t.Fatal("no farm")

	return nil
}

// The farm stands in a room in place of the foes, and leaves others on the level for the key.
func TestFarmFindsARoom(t *testing.T) {
	for depth := farmFrom; depth <= MaxDepth; depth += 2 {
		found := 0
		for seed := range int64(10) {
			r := farmRun(seed, depth, CaseHat)
			if r == nil {
				continue
			}
			found++
			if len(r.packs) == 0 {
				t.Errorf("level %d: nobody is left to have the key", depth)
			}
			for i, c := range r.farm.Cells {
				if !r.Level.IsFloor(c) || r.enemyAt(c) || slices.Index(r.farm.Cells, c) != i {
					t.Errorf("level %d: number %d stands on %v", depth, i, c)
				}
			}
		}
		if found < 7 {
			t.Errorf("level %d: there is room for it %d times of 10", depth, found)
		}
	}
}

// Every case may end in a battle, with a friend, and in coins.
func TestFarmVerdicts(t *testing.T) {
	for what := range farmCases {
		fights, friends, pays := 0, 0, 0
		for n := range what.Judgements() {
			r := anyFarm(t, what)
			coins, foes := r.Coins(), len(r.packs)
			r.TakeFound()
			j, ok := r.JudgeFarm(n)
			if !ok || r.farm != nil {
				t.Fatalf("case %d, verdict %d is not taken", what, n)
			}
			ev := r.Tick()
			switch {
			case len(j.Fight) > 0:
				fights++
				b, _ := r.Battlefield()
				if ev != EventEncounter || len(b.Foes) != len(j.Fight) || !r.EndBattleWon() || len(r.packs) != foes {
					t.Errorf("case %d: %v fight, not %v", what, b.Foes, j.Fight)
				}
			case j.Joins != "":
				friends++
				if f, _ := r.Friend(); f.ID != j.Joins || ev != EventNone {
					t.Errorf("case %d: %q goes along, not %q", what, r.friend, j.Joins)
				}
			default:
				pays++
				things, paid := r.TakeFound()
				if r.Coins() != coins+farmPay+farmPayStep*r.Level.Depth || paid != r.Coins()-coins || len(things) != 1 {
					t.Errorf("case %d: the farmer pays %d coins and %v", what, r.Coins()-coins, things)
				}
			}
			if _, again := r.JudgeFarm(n); again {
				t.Error("judged twice")
			}
		}
		if fights == 0 || friends == 0 || pays == 0 {
			t.Errorf("case %d: %d fights, %d friends, %d pay", what, fights, friends, pays)
		}
	}
}

// EndBattleWon wins the battle with nobody hurt.
func (r *Run) EndBattleWon() bool {
	out := make([]HeroOutcome, len(r.heroes))
	for i := range out {
		out[i] = HeroOutcome{HP: r.stats[i].HP, Cell: r.heroes[i].cell}
	}

	return len(r.EndBattle(true, out)) == 0
}

// The friend is in every battle, and so is a cat that always joins, each on a cell of their own.
func TestAlliesJoin(t *testing.T) {
	r := anyFarm(t, CaseHat)
	r.JudgeFarm(2)
	r.lore.Joins = 100
	r.facing, r.fighting = 0, true
	friends := 0
	for n := range 200 {
		r.tally.Battles = n
		b, _ := r.Battlefield()
		at := map[[2]int]bool{}
		for _, a := range b.Allies {
			if a.ID == FoeGoat {
				friends++
			}
			at[[2]int{a.Cell.Q, a.Cell.R}] = true
		}
		if len(b.Allies) == 0 || b.Allies[0].ID != FoeCat || len(at) != len(b.Allies) {
			t.Fatalf("%+v join", b.Allies)
		}
	}
	if friends != 200 {
		t.Errorf("the goat joins %d battles of 200", friends)
	}
}
