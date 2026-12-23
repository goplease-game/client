package crawler

import (
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
)

// twoPacks is a battle with a pack of two, the first of a level's packs; the
// second pack is one foe.
func twoPacks(t *testing.T) *Run {
	t.Helper()
	r := NewRun(1, 1)
	cells := nearest(r.Level.Exit, 4, r.Level.IsFloor, func(c ds.HexCoord) bool { return c != r.Level.Exit })
	r.packs = []Pack{
		{Room: 1, Enemies: []Enemy{{Foe: FoeGoblin, Cell: cells[0], Aggro: 3}, {Foe: FoeBandit, Cell: cells[1], Aggro: 3}}},
		{Room: 2, Enemies: []Enemy{{Foe: FoeGoblin, Cell: cells[2], Aggro: 3}}},
	}
	r.facing, r.fighting = 0, true

	return r
}

func TestEscapeLeavesTheFoesAsTheyAre(t *testing.T) {
	r := twoPacks(t)
	to := r.packs[0].Enemies[1].Cell
	r.Escape([]HeroOutcome{{HP: 5, Cell: r.Hero(0)}}, [][]FoeOutcome{{{HP: 0}, {HP: 7, Cell: to}}, nil})
	if r.Fighting() || r.Lost() || len(r.packs) != 2 || r.Coins() != 0 || r.Stats(0).HP != 5 {
		t.Fatalf("%d packs left, %d coins, %d HP", len(r.packs), r.Coins(), r.Stats(0).HP)
	}
	p := r.packs[0]
	if len(p.Enemies) != 1 || p.Enemies[0].HP != 7 || p.Enemies[0].Cell != to || p.Enemies[0].Foe != FoeBandit || p.size() != 2 {
		t.Fatalf("the pack is %+v", p)
	}
	if _, facing := r.Facing(); facing || !r.WalkTo(anotherCell(r)) {
		t.Fatal("the party cannot go on")
	}
}

func TestBothPacksInABattleAreBeaten(t *testing.T) {
	r := twoPacks(t)
	if r.InBattle(1) {
		t.Fatal("the second pack fights already")
	}
	r.JoinBattle(1)
	if !r.InBattle(0) || !r.InBattle(1) {
		t.Fatal("the second pack has not joined")
	}
	r.EndBattle(true, []HeroOutcome{{HP: 5, Cell: r.Hero(0)}})
	if len(r.packs) != 0 || r.Coins() < 2*minCoins || r.InBattle(0) {
		t.Fatalf("%d packs left, %d coins", len(r.packs), r.Coins())
	}
}

func TestAPackBeatenInABattleGotAwayFromIsGone(t *testing.T) {
	r := twoPacks(t)
	r.JoinBattle(1)
	left := r.packs[0].Enemies
	out := []FoeOutcome{{HP: 1, Cell: left[0].Cell}, {HP: 1, Cell: left[1].Cell}}
	r.Escape([]HeroOutcome{{HP: 5, Cell: r.Hero(0)}}, [][]FoeOutcome{out, {{HP: 0}}})
	if len(r.packs) != 1 || r.packs[0].Room != 1 || r.Coins() < minCoins {
		t.Fatalf("the packs left are %+v, %d coins", r.packs, r.Coins())
	}
}

// The lookout answers as the party sees and as foes attack out of battle.
func TestLookoutAgreesWithTheRun(t *testing.T) {
	r := NewRun(3, 1)
	l := r.Lookout()
	hero := r.Hero(0)
	for c := range r.Level.Floor {
		if l.Sees(hero, c) != r.Visible(c) {
			t.Fatalf("%v: the lookout sees it: %v, the party: %v", c, l.Sees(hero, c), r.Visible(c))
		}
	}
	joined := 0
	for n, p := range r.packs {
		for c := range r.Level.Floor {
			r.heroes[0] = walker{cell: c}
			want := slices.ContainsFunc(p.Enemies, r.provokes)
			if l.Joins(n, []ds.HexCoord{c}) != want {
				t.Fatalf("pack %d and a hero on %v: want joined %v", n, c, want)
			}
			if want {
				joined++
			}
		}
	}
	if joined == 0 {
		t.Fatal("no pack is ever joined: pick another level")
	}
}

// anotherCell returns a floor cell the party may walk to, not its own.
func anotherCell(r *Run) ds.HexCoord {
	for c := range r.seen {
		if c != r.Hero(0) && r.CanWalkTo(c) && !r.Level.IsStairs(c) {
			return c
		}
	}

	return r.Hero(0)
}
