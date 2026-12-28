package crawler

import (
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

func TestStrangersAreMetOnTheirLevels(t *testing.T) {
	t.Parallel()

	for seed := int64(1); seed <= 20; seed++ {
		r := NewRun(seed, 1)
		r.Strangers = 5
		for depth := 1; depth <= MaxDepth; depth++ {
			if depth > 1 {
				r.enter(depth)
			}
			c, ok := r.Stranger()
			if want := depth == 2 || depth == 5 || depth == 8; ok != want {
				t.Fatalf("seed %d level %d: a stranger is there: %v", seed, depth, ok)
			}
			if !ok {
				continue
			}
			if !r.Level.IsFloor(c) || !r.Level.surrounded(c) || c == r.Level.Exit || r.enemyAt(c) || r.CanWalkTo(c) {
				t.Fatalf("seed %d level %d: a stranger on %v", seed, depth, c)
			}
			hero, joined := r.Join(ItemLongbow, Stats{MaxHP: 20, ATK: 2, MP: 3})
			if !joined || r.Heroes() != hero+1 || r.Hero(hero) != c {
				t.Fatalf("seed %d level %d: the stranger did not join", seed, depth)
			}
			w := ItemByID(r.Gear(hero).In(SlotMainHand))
			if w.Icon != ItemByID(ItemLongbow).Icon || w.Level != depth {
				t.Fatalf("the stranger holds %s of level %d on level %d", w.Name, w.Level, depth)
			}
			for _, s := range []Slot{SlotBody, SlotLegs, SlotFeet} {
				if it := ItemByID(r.Gear(hero).In(s)); it == nil || it.Level != depth {
					t.Fatalf("the stranger wears %v as their %s", it, s.Name())
				}
			}
			if st := r.Stats(hero); st.HP != st.MaxHP || st.HP <= 20 {
				t.Fatalf("the stranger has %d of %d HP", st.HP, st.MaxHP)
			}
		}
		if r.Heroes() != PartySize {
			t.Fatalf("%d heroes at the end", r.Heroes())
		}
	}
}

// A full party meets a hero too, and one of it stays behind for them.
func TestStrangerForAFullParty(t *testing.T) {
	r := NewRun(3, PartySize)
	r.Strangers = 1
	r.enter(firstMeeting)
	at, ok := r.Stranger()
	if !ok {
		t.Fatal("a full party meets nobody")
	}
	join := func() (int, bool) { return r.Join(ItemGladius, Stats{HP: 20, MaxHP: 20, ATK: 2, MP: 3}) }
	if _, ok := join(); ok {
		t.Fatal("a fifth hero has joined")
	}
	r.stats[1].HP = 1
	left, ok := r.Swap(1, join)
	if c, here := r.Stranger(); !ok || !here || c != at || r.Heroes() != PartySize || r.Strangers != 1 {
		t.Fatalf("no swap: %d heroes, %d to meet", r.Heroes(), r.Strangers)
	}

	// Met again on another level, they have rested.
	r.drop(1)
	r.enter(firstMeeting + meetingStep)
	if i, ok := r.Rejoin(left); !ok || r.Stats(i).HP != r.Stats(i).MaxHP || r.Strangers != 0 {
		t.Fatalf("back with %+v", r.Stats(i))
	}
}

func TestPartyWalksUpToTheStranger(t *testing.T) {
	r := NewRun(3, 1)
	r.Strangers = 1
	r.enter(firstMeeting)
	r.packs = nil
	c, ok := r.Stranger()
	if !ok {
		t.Fatal("nobody to meet")
	}
	for f := range r.Level.Floor {
		r.seen[f] = true
	}

	if path := r.PlanPath(c); len(path) == 0 || grid.Distance(path[len(path)-1], c) != 1 {
		t.Fatalf("the walk to the stranger is %v", path)
	}
	// Sent elsewhere on the way, the party does not talk.
	r.WalkTo(c)
	r.WalkTo(r.Hero(0).Neighbors()[0])
	if r.talking {
		t.Fatal("the party still goes to talk")
	}

	if !r.WalkTo(c) {
		t.Fatal("no way to the stranger")
	}
	met := false
	for range 10000 {
		if r.Tick() == EventMet {
			met = true

			break
		}
	}
	if !met || grid.Distance(r.Hero(0), c) != 1 {
		t.Fatalf("met: %v, the hero is %d cells away", met, grid.Distance(r.Hero(0), c))
	}
	// Clicked again from right beside them, they talk where they stand.
	at := r.Hero(0)
	if !r.WalkTo(c) || r.Tick() != EventMet || r.Hero(0) != at {
		t.Fatal("no talk from beside the stranger")
	}

	r.Join(ItemGladius, Stats{MaxHP: 10})
	taken := map[ds.HexCoord]bool{r.Hero(0): true}
	if taken[r.Hero(1)] || !r.CanWalkTo(c) {
		t.Fatal("the stranger is still there")
	}
	if r.WalkTo(c); r.talking {
		t.Fatal("the party goes to talk to nobody")
	}
}

// Nobody but the fighters is on the board, and the cells of the others are free to
// stand on; whoever ends the battle there steps aside.
func TestStrangerMakesWayForBattles(t *testing.T) {
	for _, escaped := range []bool{false, true} {
		r := NewRun(3, 2)
		r.Strangers = 1
		r.enter(firstMeeting)
		c, _ := r.Stranger()
		r.facing, r.fighting = 0, true
		b, ok := r.Battlefield()
		if !ok || !slices.Contains(b.Cells, c) {
			t.Fatal("the stranger's cell is not on the board")
		}
		heroes := []HeroOutcome{{HP: 5, Cell: c}, {HP: 5, Cell: c.Neighbors()[0]}}
		if escaped {
			heroes[0].Cell = r.Hero(0)
			foes := make([][]FoeOutcome, len(r.packs))
			for range r.packs[0].Enemies {
				foes[0] = append(foes[0], FoeOutcome{})
			}
			foes[0][0] = FoeOutcome{HP: 1, Cell: c}
			r.Escape(heroes, foes)
			if at := r.packs[0].Enemies[0].Cell; at == c || !r.Level.IsFloor(at) || grid.Distance(at, c) > 2 {
				t.Errorf("the foe left stands on %v, the stranger on %v", at, c)
			}
		} else {
			r.EndBattle(true, heroes)
			if at := r.Hero(0); at == c || at == r.Hero(1) || !r.Level.IsFloor(at) || grid.Distance(at, c) > 2 {
				t.Errorf("the hero stands on %v, the stranger on %v, the other hero on %v", at, c, r.Hero(1))
			}
		}
		if at, ok := r.Stranger(); !ok || at != c {
			t.Error("the stranger has moved")
		}
	}
}

func TestNoWalkToAStrangerWithNoWay(t *testing.T) {
	r := NewRun(3, 1)
	r.Strangers = 1
	r.enter(firstMeeting)
	c, _ := r.Stranger()
	clear(r.seen) // nothing round them is known
	r.seen[c] = true
	if r.WalkTo(c) || r.PlanPath(c) != nil || r.talking || r.Walking() {
		t.Error("the party sets out with no way there")
	}
}

func TestPartyWalksBackToTheStairs(t *testing.T) {
	r := NewRun(3, 2)
	if r.seen[r.Level.Exit] || r.WalkToStairs() {
		t.Fatal("the party goes to stairs it has not found")
	}
	r.packs = nil
	for f := range r.Level.Floor {
		r.seen[f] = true
	}
	if !r.WalkToStairs() {
		t.Fatal("no way to the stairs")
	}
	for r.Walking() {
		if e := r.Tick(); e != EventNone {
			t.Fatalf("event %v on the way to the stairs", e)
		}
	}
	near := grid.Distance(r.Hero(0), r.Level.Exit) == 1 || grid.Distance(r.Hero(1), r.Level.Exit) == 1
	if !near || r.Depth() != 1 {
		t.Errorf("a hero by the stairs: %v, on level %d", near, r.Depth())
	}
}
