package crawler

import (
	"math/rand/v2"
	"testing"

	"github.com/goplease-game/client/grid"
)

// catRun is a run with n heroes standing by the cat's room, which they see, if it is seed's to have.
func catRun(seed int64, n int) *Run {
	r := NewRun(seed, n)
	r.lore.Came = false
	r.bringCat(rand.New(rand.NewPCG(uint64(seed), 1))) //nolint:gosec // a test
	if r.cat == nil {
		return nil
	}
	r.packs = nil // only the chase is tried here
	for i, c := range nearest(r.cat.cell, 40, r.Level.IsFloor, r.vacant)[40-n:] {
		r.heroes[i] = walker{cell: c}
	}
	r.look()
	if !r.visible[r.cat.cell] {
		return nil
	}

	return r
}

// The cat runs from the party, but going straight at it over and over catches it.
func TestCatIsCaughtInTheEnd(t *testing.T) {
	const runs = 90
	for _, n := range []int{1, 4} {
		caught, tried, clicks, ticks := 0, 0, 0, 0
		for seed := range int64(runs) {
			r := catRun(seed, n)
			if r == nil {
				continue
			}
			tried++
			for i := 0; i < 60*TicksPerSecond; i++ {
				if i%(TicksPerSecond/2) == 0 {
					r.WalkTo(r.cat.cell)
					clicks++
				}
				ev := r.Tick()
				for _, w := range r.heroes {
					if w.cell == r.cat.cell {
						t.Fatalf("seed %d: a hero stands on the cat", seed)
					}
				}
				if !contains(r, r.cat) {
					t.Fatalf("seed %d: the cat left its room", seed)
				}
				if ev == EventCat {
					caught++
					ticks += i
					break
				}
			}
		}
		if caught < 10 {
			t.Fatal("never caught")
		}
		t.Logf("%d heroes: caught %d of %d, in %.1f s and %d clicks", n, caught, tried,
			float64(ticks)/float64(caught)/TicksPerSecond, clicks/tried)
		if caught < tried*9/10 {
			t.Errorf("%d heroes caught it %d times of %d", n, caught, tried)
		}
	}
}

func contains(r *Run, c *cat) bool {
	for _, x := range r.Level.Rooms[c.room].Cells {
		if x == c.cell {
			return true
		}
	}

	return false
}

// While the party stands, so does the cat.
func TestCatWaitsForTheParty(t *testing.T) {
	r := someCatRun(t, 1)
	at := r.cat.cell
	for range 10 * TicksPerSecond {
		r.Tick()
	}
	if r.cat.cell != at {
		t.Error("it went off")
	}
}

func TestCatLore(t *testing.T) {
	for name, c := range map[string]struct {
		deeds               []CatDeed
		chance, fed, joined int
	}{
		"petted":              {[]CatDeed{PetCat}, 0, 0, 50},
		"fed":                 {[]CatDeed{FeedCat}, 15, 1, 0},
		"fed, petted":         {[]CatDeed{FeedCat, PetCat}, 15, 1, 60},
		"fed five times":      {[]CatDeed{FeedCat, FeedCat, FeedCat, FeedCat, FeedCat, PetCat}, 55, 5, 100},
		"eaten":               {[]CatDeed{EatCat}, 0, 0, 0},
		"fed thrice, eaten":   {[]CatDeed{FeedCat, FeedCat, FeedCat, EatCat}, 35, 2, 0},
		"and eaten again":     {[]CatDeed{FeedCat, FeedCat, FeedCat, EatCat, EatCat}, 30, 1, 0},
		"petted, then fed":    {[]CatDeed{PetCat, FeedCat}, 15, 1, 50},
		"petted, fed, petted": {[]CatDeed{PetCat, FeedCat, PetCat}, 15, 1, 60},
	} {
		l := catLore{Chance: catChance, Came: true}
		for _, d := range c.deeds {
			l.did(d)
		}
		if l.next() != c.chance || l.Fed != c.fed || l.Joins != c.joined {
			t.Errorf("%s: %d%% to come, fed %d, %d%% to join; want %+v", name, l.next(), l.Fed, l.Joins, c)
		}
	}
}

// Eaten, the cat heals everyone, and leaves them with 1 HP at most less.
func TestEatCat(t *testing.T) {
	r := someCatRun(t, 2)
	r.SetStats(0, 20, 1, 3)
	r.SetStats(1, 1, 1, 3)
	r.stats[0].HP = 4
	if grid.Distance(r.heroes[0].cell, r.cat.cell) > 1 && r.HandleCat(EatCat) {
		t.Fatal("eaten from afar")
	}
	r.heroes[0].cell = r.cat.cell.Neighbors()[0]
	if !r.HandleCat(EatCat) || r.cat != nil {
		t.Fatal("not eaten")
	}
	if a, b := r.Stats(0), r.Stats(1); a.HP != 19 || a.MaxHP != 19 || b.HP != 1 || b.MaxHP != 1 {
		t.Errorf("%+v, %+v", a, b)
	}
	if r.HandleCat(PetCat) {
		t.Error("there is no cat any more")
	}
}

// The cat finds a room on nearly every level, and is met once, unless it is fed.
func TestCatComes(t *testing.T) {
	var rooms, levels [MaxDepth + 1]int
	for seed := range int64(20) {
		r := NewRun(seed, 1)
		r.lore = catLore{Chance: 100} //nolint:mnd // sure to come
		met := 0
		for !r.Level.IsLast() {
			r.descend()
			if r.cat != nil {
				met++
			}
			if r.Level.Rest {
				continue
			}
			r.cat = nil
			levels[r.Depth()]++
			if r.bringCat(rand.New(rand.NewPCG(uint64(seed), 1))); r.cat != nil { //nolint:gosec // a test
				rooms[r.Depth()]++
			}
			r.cat = nil
		}
		if met > 1 {
			t.Errorf("seed %d: %d cats", seed, met)
		}
	}
	t.Logf("there is room for it on %v levels of %v, by depth", rooms, levels)
	for d := range rooms {
		if rooms[d] < levels[d]*3/4 {
			t.Errorf("on level %d it finds a room %d times of %d", d, rooms[d], levels[d])
		}
	}
}

// someCatRun is catRun of the first seed that has such a room.
func someCatRun(t *testing.T, n int) *Run {
	t.Helper()
	for seed := range int64(100) {
		if r := catRun(seed, n); r != nil {
			return r
		}
	}
	t.Fatal("the cat's room is nowhere to be seen")

	return nil
}
