package crawler

import (
	"encoding/json"
	"slices"
	"testing"
)

// deep is how far below the last level the tests go.
const deep = 3 * MaxDepth

// win puts the party of r on the way out of the last level, with nobody there to stop it.
func win(t *testing.T, r *Run) {
	t.Helper()
	r.enter(MaxDepth)
	if ev := takeStairs(r); ev != EventWon || !r.Won() {
		t.Fatalf("event %d, won %t", ev, r.Won())
	}
}

// A party that has won goes on below the last level, and rests there as above it. What it
// scored for getting out stays.
func TestPartyStaysInTheDungeon(t *testing.T) {
	r := NewRun(1, 2)
	r.Strangers = 5
	if r.Stay() || r.Endless() || r.Depth() != 1 {
		t.Fatal("it stays before it has won")
	}
	win(t, r)
	before := r.Tally()
	if !r.Stay() || r.Won() || !r.Endless() || r.Depth() != MaxDepth+1 || r.Level.Rest {
		t.Fatalf("on level %d, won %t", r.Depth(), r.Won())
	}
	if now := r.Tally(); now.Passed != before.Passed || now.Survivors != 2 || now.Score() < before.Score() {
		t.Errorf("%d levels are passed and %d heroes are out, for %d; it was %d, for %d",
			now.Passed, now.Survivors, now.Score(), before.Passed, before.Score())
	}

	var rests, met []int
	for r.Depth() < deep {
		if r.Level.Rest {
			rests = append(rests, r.Depth())
		}
		if _, ok := r.Stranger(); ok {
			met = append(met, r.Depth())
		}
		if ev := takeStairs(r); ev != EventDescended || r.Won() {
			t.Fatalf("on level %d: event %d", r.Depth(), ev)
		}
	}
	if want := []int{12, 15, 18, 21, 24, 27}; !slices.Equal(rests, want) {
		t.Errorf("the rests are after %v, not %v", rests, want)
	}
	if want := []int{11, 14, 17, 20, 23, 26, 29}; !slices.Equal(met, want) {
		t.Errorf("heroes are met on %v, not %v", met, want)
	}

	data, err := json.Marshal(r) //nolint:errchkjson // it writes itself out
	if err != nil {
		t.Fatal(err)
	}
	var again Run
	err = json.Unmarshal(data, &again)
	if err != nil || again.Depth() != deep || !again.Endless() {
		t.Errorf("read from a save it is on level %d: %v", again.Depth(), err)
	}
}

// Played over from the journal, the party stays too.
func TestStayingIsWrittenDown(t *testing.T) {
	r, over := NewRun(1, 1), NewRun(1, 1)
	win(t, r)
	win(t, over)
	r.Stay()
	cmds := r.Journal().Commands
	last := cmds[len(cmds)-1]
	if last.Do != DoStay {
		t.Fatalf("the last thing written down is %s", last.Do)
	}
	err := over.Do(last)
	if err != nil || over.Depth() != r.Depth() {
		t.Errorf("on level %d, not %d: %v", over.Depth(), r.Depth(), err)
	}
}

// The levels below the last are whole, no larger than it, and have foes and stairs. The foes
// get tougher and tougher.
func TestLevelsBelowTheLast(t *testing.T) {
	const edge = 3 // a corridor may bend round outside of the map
	for seed := range int64(15) {
		for depth := MaxDepth + 1; depth <= deep; depth += 2 {
			l := Generate(seed, depth)
			if l.Depth != depth || l.IsLast() || !l.connected() || len(l.Rooms) > baseRooms+roomsPerDepth*fullDepth {
				t.Fatalf("seed %d: level %d is %d, last %t, whole %t, of %d rooms",
					seed, depth, l.Depth, l.IsLast(), l.connected(), len(l.Rooms))
			}
			cols, rows := mapSize(MaxDepth)
			for c := range l.Floor {
				if x, y := toOffset(c); x < -edge || y < -edge || x >= cols+edge || y >= rows+edge {
					t.Fatalf("seed %d: level %d is larger than the last: floor at %d, %d of %d by %d", seed, depth, x, y, cols, rows)
				}
			}
			packs := Packs(l)
			if len(packs) == 0 {
				t.Errorf("seed %d: nobody is on level %d", seed, depth)
			}
			for _, p := range packs {
				if len(p.Enemies) > maxPack {
					t.Errorf("seed %d: on level %d are %d foes together", seed, depth, len(p.Enemies))
				}
			}
		}
	}
	for i := range Foes {
		e := Enemy{Foe: Foes[i].ID}
		hp, atk := e.StatsOn(MaxDepth)
		if deepHP, deepATK := e.StatsOn(deep); deepHP <= hp || deepATK <= atk {
			t.Errorf("%s has %d HP and %d ATK on level %d, %d and %d on level %d", e.Name(), hp, atk, MaxDepth, deepHP, deepATK, deep)
		}
	}
}

// The avenger comes to a party below the last level, but does not follow it there.
func TestAvengerBelowTheLast(t *testing.T) {
	r := NewRun(1, 1)
	r.enter(MaxDepth + 4)
	r.swearRevenge()
	if r.revenge <= r.Depth() || r.revenge > r.Depth()+avengerWait {
		t.Errorf("he comes on level %d to a party on %d", r.revenge, r.Depth())
	}
}
