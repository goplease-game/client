package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
)

// thiefScreen is a screen with an adventure where the first chalk used has brought the thief.
func thiefScreen(t *testing.T) *Screen {
	t.Helper()
	for seed := range int64(500) {
		s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, func() int64 { return seed })
		s.run.Stash(dungeon.ItemChalk)
		s.useChalk()
		if _, _, _, ok := s.run.Thief(); ok {
			return s
		}
	}
	t.Fatal("the thief never comes")

	return nil
}

// The mini-map stays once the chalk is stolen, with nothing new on it, and is drawn on from
// there once there is chalk again.
func TestTheMinimapStaysAsItWasStolen(t *testing.T) {
	s := thiefScreen(t)
	walk := func() {
		s.run.WalkTo(frontier(s.run))
		for i := 0; i == 0 || s.run.Walking(); i++ {
			s.run.Tick()
			s.follow(tick)
		}
	}
	for n := 0; s.run.HasMap(); n++ {
		if n > 200 || s.run.Fighting() {
			t.Skip("the thief did not come to the party on this level")
		}
		walk()
	}
	for s.mini.sketchRate > 0 {
		s.follow(tick)
	}
	drawn := func() (n int) {
		for c := range s.mini.found {
			if s.mini.onMap(c) {
				n++
			}
		}
		return n
	}
	was, found := drawn(), len(s.mini.found)
	for range 20 {
		walk()
	}
	if !s.mapShown() || was == 0 || drawn() != was || len(s.mini.found) <= found {
		t.Fatalf("shown %v: %d cells are drawn of %d, %d were of %d", s.mapShown(), drawn(), len(s.mini.found), was, found)
	}

	s.run.Stash(dungeon.ItemChalk)
	s.useChalk()
	s.follow(tick)
	if n := drawn(); n < was || n == len(s.mini.found) {
		t.Errorf("%d cells are drawn at first, %d were left", n, was)
	}
	for s.mini.sketchRate > 0 {
		s.follow(tick)
	}
	if drawn() != len(s.mini.found) {
		t.Error("not all of the map is drawn")
	}
}

// The chalk flies from the hero robbed to the thief, who has it on him then, the party
// standing meanwhile.
func TestTheTheftIsShown(t *testing.T) {
	s := thiefScreen(t)
	for n := 0; s.run.HasMap(); n++ {
		if n > 20000 || s.run.Fighting() {
			t.Skip("the thief did not come to the party on this level")
		}
		if !s.run.Walking() {
			s.run.WalkTo(frontier(s.run))
		}
		s.run.Tick()
	}
	s.robbed()
	if !s.theft.on || s.theft.hero != 0 || s.carried() {
		t.Fatalf("it is not shown: %+v", s.theft)
	}
	flew := 0
	for n := 0; s.theft.on; n++ {
		if n > 2/tick {
			t.Fatal("it does not end")
		}
		if _, ok := s.theft.flight(); ok {
			flew++
		}
		s.run.Tick()
		s.follow(tick)
	}
	if flew == 0 || s.run.Walking() || !s.carried() {
		t.Errorf("the chalk flew for %d ticks, the party walks: %v, he has it: %v", flew, s.run.Walking(), s.carried())
	}
}
