package crawler

import (
	"slices"
	"testing"
	"time"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
)

func TestStopsFollowTheParty(t *testing.T) {
	leg := func(depth int, rest bool) dungeon.Leg { return dungeon.Leg{Depth: depth, Rest: rest} }
	h := func(name string, f fate, depth int) turn {
		return turn{Hero: Hero{Unit: party.Unit{Name: name}}, fate: f, depth: depth}
	}
	// The party went past level 4, and gave up at the rest after level 6.
	legs := []dungeon.Leg{leg(1, false), leg(2, false), leg(3, false), leg(3, true), leg(5, false), leg(6, false), leg(6, true)}
	all := stops(dungeon.MaxDepth, legs, []turn{h("a", fateJoined, 2), h("b", fateFell, 6), h("c", fateStayed, 6), h("d", fateEnded, 6)})

	if len(all) != dungeon.MaxDepth+(dungeon.MaxDepth-1)/3 {
		t.Fatalf("%d stops", len(all))
	}
	for _, st := range all {
		past := st.depth > 6
		if st.reached == past || (st.leg == nil) != (past || st.depth == 4) || st.last != (st.depth == 6 && st.rest) {
			t.Errorf("stop %d, rest %v: %+v", st.depth, st.rest, st)
		}
		up, down := 0, 0
		switch {
		case st.depth == 2:
			down = 1
		case st.depth == 6:
			up = 1 // who fell on the level, and who gave up at the rest
		}
		if len(st.above) != up || len(st.below) != down {
			t.Errorf("stop %d, rest %v: %d heroes over it, %d under", st.depth, st.rest, len(st.above), len(st.below))
		}
	}
}

func TestTurnsOfTheHeroes(t *testing.T) {
	h := func(n string) Hero { return Hero{Unit: party.Unit{Name: n, HP: 20}, Weapon: dungeon.ItemGladius} }
	s := NewScreen([]Hero{h("Bas"), h("Fletch")}, []Hero{h("Grit")}, func() int64 { return 1 })
	s.goOn([]int{1}, nil)
	turns := s.allTurns()
	if len(turns) != 2 || turns[0].Name != "Fletch" || turns[0].fate != fateFell || turns[0].depth != 1 {
		t.Fatalf("%+v", turns)
	}
	if turns[1].Name != "Bas" || turns[1].fate != fateEnded {
		t.Fatalf("%+v", turns[1])
	}
	if len(s.turns) != 1 {
		t.Fatal("asking for the turns adds to them")
	}
}

// A harder dungeon has more levels, and all of them are on the timeline.
func TestTimelineOfADeeperDungeon(t *testing.T) {
	h := func(n string) Hero { return Hero{Unit: party.Unit{Name: n, HP: 20}, Weapon: dungeon.ItemGladius} }
	s := NewScreen([]Hero{h("Bas"), h("Fletch"), h("Grit"), h("July")}, nil, func() int64 { return 1 })
	s.tell(h("Mist"), fateFell)
	for _, levels := range []int{1, 5, 10, 15, 20, 30, 45, 120} {
		w, high := s.timelineOf(levels).PreferredSize()
		if w > wayWidth+2*sideWidth || high > 160 {
			t.Errorf("of %d levels it is %d by %d", levels, w, high)
		}
	}
}

func TestCurvesAreByTheMost(t *testing.T) {
	var a, b dungeon.Tally
	a.Exploring, b.Exploring = time.Minute, 2*time.Minute
	a.CoinsFound, a.Winnings, b.CoinsEarned = 100, -50, 1
	most := scale{120, 0, 100}
	// The party went past the third stop, and has not come to the last.
	all := []stop{
		{leg: &dungeon.Leg{Tally: a}},
		{leg: &dungeon.Leg{Tally: b}, rest: true},
		{reached: true},
		{leg: &dungeon.Leg{Tally: a}},
		{},
	}
	c := chartOf(all, most, 10)
	want := chart{
		{{5, chartHeight / 2}, {15, chartHeight}, {35, chartHeight / 2}},
		{{5, 0}, {35, 0}}, // nobody is slain at a rest
		{{5, chartHeight}, {15, 0.4}, {35, chartHeight}},
	}
	for i := range want {
		if !slices.Equal(c[i], want[i]) {
			t.Errorf("%s: %v, want %v", measures[i].name, c[i], want[i])
		}
	}
	if got := c.top(20, 30); got != 35 { // time at 20, on its way down
		t.Errorf("the curves get to %d over the third stop", got)
	}
	if got := c.top(40, 50); got != 0 {
		t.Errorf("the curves get to %d over the last stop", got)
	}
}
