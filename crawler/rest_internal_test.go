package crawler

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
)

func TestRestAfterEveryThirdLevel(t *testing.T) {
	for _, tc := range []struct{ from, to, after int }{
		{1, 2, 0}, {2, 3, 0}, {3, 4, 3}, {4, 5, 0}, {6, 7, 6}, {9, 10, 9},
		{1, 3, 0}, {2, 4, 3}, {3, 5, 3}, {4, 6, 0}, {5, 7, 6}, // by the stairs of a secret room
	} {
		if depth, ok := restAfter(tc.from, tc.to); ok != (tc.after > 0) || ok && depth != tc.after {
			t.Errorf("from level %d to %d there is a rest after %d (%v), want %d", tc.from, tc.to, depth, ok, tc.after)
		}
	}
}

// takeStairs has the first hero step on the stairs, and returns what happens.
func takeStairs(r *Run) Event {
	c := r.Level.Exit
	for _, n := range c.Neighbors() {
		if r.Level.IsFloor(n) {
			r.heroes[0] = walker{cell: n, path: []ds.HexCoord{c}}
			break
		}
	}
	r.packs, r.facing = nil, -1

	return ticks(r, StepTicks)
}

// The party goes down the whole dungeon, and rests on the way after levels 3, 6
// and 9.
func TestTheWayDownHasPlacesToRest(t *testing.T) {
	r := NewRun(1, 2)
	r.Strangers = 3
	var rests, levels []int
	for range MaxDepth + 3 {
		if r.Level.Rest {
			rests = append(rests, r.Depth())
		} else {
			levels = append(levels, r.Depth())
		}
		r.stats[0].HP = 1
		event := takeStairs(r)
		if event == EventWon {
			break
		}
		if event != EventDescended || r.Stats(0).HP != r.Stats(0).MaxHP {
			t.Fatalf("on the stairs of level %d: event %d, %+v", r.Depth(), event, r.Stats(0))
		}
	}
	if !r.Won() || !slices.Equal(rests, []int{3, 6, 9}) || len(levels) != MaxDepth || levels[MaxDepth-1] != MaxDepth {
		t.Fatalf("the levels were %v, the rests after %v", levels, rests)
	}
}

func TestRestHasAMerchantAndNoFoes(t *testing.T) { //nolint:gocyclo // a list of checks
	met := map[Keeper]int{}
	chests, guests, hideouts := 0, 0, 0
	const runs = 400
	for seed := range int64(runs) {
		r := NewRun(seed, PartySize)
		r.Strangers = 3
		before := slices.Clone(r.goods)
		r.arrive(newRest(seed, 1, r.restKeeper(1)))
		if _, ok := r.Stranger(); ok || len(r.Packs()) > 0 {
			t.Fatal("there is somebody it should not have")
		}
		if _, ok := r.Whisperer(); ok {
			t.Fatal("there are no secrets here to sell")
		}
		if r.Heroes() != PartySize || !r.Cleared() || r.Level.Name() != restName || slices.Equal(r.goods, before) {
			t.Fatal("the place is not as it should be")
		}
		posts := r.Keepers()
		if h := r.Level.Hideout; h != nil {
			hideouts++
			if h.has.foes || h.has.stairs || h.has.keeper && (h.keeper == KeeperHealer ||
				slices.ContainsFunc(posts, func(p KeeperPost) bool { return p.Keeper == h.keeper })) {
				t.Fatalf("in the secret room there is %+v, %d", h.has, h.keeper)
			}
		}
		if len(posts) == 3 {
			guests++
			if g := posts[2].Keeper; g == posts[0].Keeper || g == posts[1].Keeper || g == KeeperHealer {
				t.Fatalf("those there are %v", posts)
			}
			posts = posts[:2]
			if !r.WalkTo(r.Level.Exit) {
				t.Fatal("the guest is in the way")
			}
			r.Stop()
		}
		for _, c := range r.Chests() {
			chests++
			if !r.Level.IsFloor(c.Cell) || r.SomeoneAt(c.Cell) {
				t.Fatalf("a chest is on %v", c.Cell)
			}
		}
		if len(posts) != 2 || posts[0].Keeper != KeeperMerchant || posts[1].Keeper == KeeperMerchant || posts[1].Keeper == KeeperHealer {
			t.Fatalf("those there are %v", posts)
		}
		met[posts[1].Keeper]++
		for _, p := range posts {
			if !r.Level.surrounded(p.Cell) || !r.WalkTo(p.Cell) {
				t.Fatalf("there is no going up to the one on %v", p.Cell)
			}
			for range 100 {
				if e := ticks(r, 6); e != EventNone {
					if e != keeperEvents[p.Keeper] {
						t.Fatalf("keeper %d: event %d", p.Keeper, e)
					}
					break
				}
			}
		}
		if !r.WalkTo(r.Level.Exit) {
			t.Fatal("there is no way to the stairs")
		}
	}
	for name, n := range map[string]int{"a chest": chests, "a guest": guests, "a secret room": hideouts} {
		if got := 100 * n / runs; got < 6 || got > 14 {
			t.Errorf("%d%% have %s", got, name)
		}
	}
	if len(met) != 3 {
		t.Errorf("besides the merchant there are %v", met)
	}

	r := NewRun(1, 1)
	r.noGambler = true
	for depth := range 50 {
		if r.restKeeper(depth) == KeeperGambler {
			t.Fatal("the gambler is met again")
		}
	}
}

// Chalk is of no use where all is in sight.
func TestNoChalkIsUsedAtRest(t *testing.T) {
	r := NewRun(1, 1)
	r.arrive(newRest(1, 3, KeeperSmith))
	r.bag = []ItemID{ItemChalk}
	if r.Use(0) || len(r.bag) != 1 {
		t.Fatal("chalk is wasted")
	}
}

// With the gambler gone and all the others there, a secret room has nobody in it, but
// has a chest. What is found there counts.
func TestSecretRoomAtRest(t *testing.T) {
	r := NewRun(1, 1)
	r.noGambler = true
	r.arrive(newRest(1, 3, KeeperSmith))
	r.chests, r.Level.Hideout = nil, nil
	r.Level.Posts = append(r.Level.Posts[:2:2], KeeperPost{KeeperTeacher, r.Level.Rooms[0].Center})
	for seed := range uint64(50) {
		r.digSecret(rand.New(rand.NewPCG(seed, 1)))
		h := r.Level.Hideout
		if h == nil || h.has.keeper || h.chests == 0 {
			t.Fatalf("the secret room is %+v", h)
		}
		if h.Sign == SignButton && r.SomeoneAt(h.Button) {
			t.Fatal("somebody stands on the button")
		}
	}
	before := r.Tally()
	r.openHideout()
	for _, c := range slices.Concat(r.Level.Hideout.Passage, r.Level.Hideout.Cells) {
		r.seen[c] = true
	}
	if !r.OpenChest(r.Chests()[0].Cell) {
		t.Fatal("there is no way to the chest")
	}
	ticks(r, 60*StepTicks)
	after := r.Tally()
	if after.HideoutsFound != before.HideoutsFound+1 || after.ChestsOpened == before.ChestsOpened || after.Visited != before.Visited {
		t.Fatalf("it came to %+v", after)
	}
}
