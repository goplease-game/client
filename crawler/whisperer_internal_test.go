package crawler

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

func TestWhispererStandsOnEveryLevel(t *testing.T) {
	t.Parallel()

	for seed := int64(1); seed <= 20; seed++ {
		r := NewRun(seed, PartySize-1)
		r.Strangers = 5
		for depth := 1; depth <= MaxDepth; depth++ {
			if depth > 1 {
				r.enter(depth)
			}
			c, ok := r.Whisperer()
			if !ok || !r.Level.IsFloor(c) || !r.Level.surrounded(c) || c == r.Level.Exit || r.enemyAt(c) || r.CanWalkTo(c) || r.strangerAt(c) {
				t.Fatalf("seed %d level %d: the whisperer is there: %v, on %v", seed, depth, ok, c)
			}
			for i := range r.Heroes() {
				if r.Hero(i) == c {
					t.Fatalf("seed %d level %d: hero %d stands on the whisperer", seed, depth, i)
				}
			}
			for _, ch := range r.Chests() {
				if ch.Cell == c {
					t.Fatalf("seed %d level %d: the whisperer stands on a chest", seed, depth)
				}
			}
		}
	}
}

func TestPartyWalksUpToTheWhisperer(t *testing.T) {
	r := NewRun(3, 2)
	r.packs = nil
	for f := range r.Level.Floor {
		r.seen[f] = true
	}
	// From the other end of the level.
	r.heroes[0].cell = r.Level.Exit
	c, _ := r.Whisperer()
	if !r.WalkTo(c) {
		t.Fatal("no way to the whisperer")
	}
	for range 10000 {
		switch r.Tick() {
		case EventWhisper:
			if grid.Distance(r.Hero(0), c) != 1 && grid.Distance(r.Hero(1), c) != 1 {
				t.Fatal("the talk begins from afar")
			}

			return
		case EventNone:
		case EventMet, EventEncounter, EventDescended, EventWon:
			t.Fatal("something else happened")
		}
	}
	t.Fatal("the talk never begins")
}

func TestSecretsAreBoughtForTheLevel(t *testing.T) {
	r := NewRun(3, 1)
	if r.Buy(SecretLand) || r.Knows(SecretLand) {
		t.Fatal("a secret sold for nothing")
	}
	price := r.SecretPrice(SecretLand)
	r.AddCoins(price + 10)
	if !r.Buy(SecretLand) || !r.Knows(SecretLand) || r.Knows(SecretFoes) || r.Coins() != 10 {
		t.Fatalf("the secret is not bought, %d coins are left", r.Coins())
	}
	if got := r.SecretPrice(SecretFoes); got != price+10 {
		t.Errorf("the next secret costs %d, want %d", got, price+10)
	}
	r.AddCoins(price)
	if r.Buy(SecretLand) || r.Coins() != price+10 {
		t.Fatal("the same secret is sold twice")
	}
	r.enter(2)
	if got := r.SecretPrice(SecretFoes); got != 30 {
		t.Errorf("on the next level a secret costs %d, want 30", got)
	}
	if r.Knows(SecretLand) {
		t.Fatal("the secret of one level tells of the next")
	}
}

func TestWhatTheWhispererCounts(t *testing.T) {
	r := NewRun(3, 1)
	r.Level.Hideout = nil // it counts too, see TestHideoutContents
	r.foes, _ = r.FoesLeft()
	foes, chests := 0, len(r.chests)
	for _, p := range r.packs {
		foes += len(p.Enemies)
	}
	if left, all := r.FoesLeft(); foes == 0 || left != foes || all != foes {
		t.Fatalf("%d of %d foes left, want all %d", left, all, foes)
	}
	beaten := len(r.packs[0].Enemies)
	r.facing, r.fighting = 0, true
	r.EndBattle(true, []HeroOutcome{{HP: 5, Cell: r.Hero(0)}})
	if left, all := r.FoesLeft(); left != foes-beaten || all != foes {
		t.Errorf("%d of %d foes left, want %d of %d", left, all, foes-beaten, foes)
	}
	r.heroes[0].cell = r.chests[0].Cell
	r.opening, r.toOpen = true, r.chests[0].Cell
	r.openChest()
	if left, all := r.ChestsLeft(); left != chests-1 || all != chests {
		t.Errorf("%d of %d chests left, want %d of %d", left, all, chests-1, chests)
	}

	if p := r.Explored(); p <= 0 || p >= 100 {
		t.Fatalf("explored %d%% at the start", p)
	}
	last := ds.HexCoord{}
	for c := range r.Level.Floor {
		if r.heroes[0].cell = c; !r.seen[c] {
			last = c
			r.look()
		}
	}
	if p := r.Explored(); p != 100 {
		t.Errorf("explored %d%% with all of the level seen, %v the last", p, last)
	}
}

func TestJumpToTheStairsOfAClearedLevel(t *testing.T) {
	r := NewRun(3, PartySize)
	r.Level.Hideout = nil // it counts too, see TestHideoutContents
	clearLevel := []struct {
		name string
		do   func()
	}{
		{"foes", func() { r.packs = nil }},
		{"chests", func() {
			for i := range r.chests {
				r.chests[i].Open = true
			}
		}},
		{"land", func() {
			start := r.heroes[0].cell
			for c := range r.Level.Floor {
				if r.heroes[0].cell = c; !r.seen[c] {
					r.look()
				}
			}
			r.heroes[0].cell = start
		}},
	}
	for _, step := range clearLevel {
		if r.Cleared() || r.JumpToStairs() {
			t.Fatalf("the level is cleared before the %s", step.name)
		}
		step.do()
	}
	if !r.Cleared() || !r.JumpToStairs() || r.Walking() {
		t.Fatal("the party does not jump to the stairs of a cleared level")
	}
	taken := map[ds.HexCoord]bool{}
	for i := range r.Heroes() {
		c := r.Hero(i)
		if taken[c] || !r.Level.IsFloor(c) || c == r.Level.Exit || r.SomeoneAt(c) || grid.Distance(c, r.Level.Exit) > 3 {
			t.Errorf("hero %d is put on %v, the stairs are on %v", i, c, r.Level.Exit)
		}
		taken[c] = true
	}
	if e := ticks(r, TicksPerSecond); e != EventNone || r.Depth() != 1 {
		t.Errorf("event %v, level %d: the party went down by itself", e, r.Depth())
	}
}

// Where the secret room is can be asked for only on a level cleared, with all the
// other secrets bought and such a room there, and for many coins.
func TestWhispererHoldsTheSecretRoomBack(t *testing.T) {
	r := withHideout(t, 1, 2, SignCrack, contents{chests: true})
	hideout := r.SecretPrice(SecretHideout) + 3*secretMarkup
	r.AddCoins(3*r.SecretPrice(SecretLand) + 3*secretMarkup + hideout) // dearer by one and by two
	for _, s := range []Secret{SecretLand, SecretFoes, SecretChests} {
		if r.HoldsBack() || r.Buy(SecretHideout) {
			t.Fatal("the secret room is told of before the other secrets")
		}
		r.Buy(s)
	}
	if r.Coins() != hideout || !r.HoldsBack() {
		t.Fatalf("with %d coins left the party has no doubts", r.Coins())
	}

	r.packs = []Pack{{Enemies: []Enemy{{}}}}
	if r.HoldsBack() {
		t.Fatal("the party has doubts on a level not cleared")
	}
	r.packs = nil
	r.coins--
	if r.Buy(SecretHideout) || r.ToldHideout() != nil {
		t.Fatal("the secret is sold for less")
	}
	r.coins++
	if !r.Buy(SecretHideout) || r.Coins() != 0 || !r.HasMap() || len(r.ToldHideout()) == 0 || r.HoldsBack() {
		t.Fatalf("sold, it is told of %v, with a map: %v", r.ToldHideout(), r.HasMap())
	}
	r.openHideout()
	if r.ToldHideout() != nil {
		t.Fatal("the room found is still told of")
	}

	r = withHideout(t, 1, 2, SignCrack, contents{chests: true})
	r.Level.Hideout = nil
	r.secrets = map[Secret]bool{SecretLand: true, SecretFoes: true, SecretChests: true}
	if r.HoldsBack() {
		t.Fatal("the party has doubts with no secret room there")
	}
}

func TestSecretsCostMoreDeeperDown(t *testing.T) {
	for depth, want := range map[int][2]int{1: {20, 50}, 7: {80, 200}, 10: {110, 275}} {
		r := &Run{Level: &Level{Depth: depth}}
		if got := [2]int{r.SecretPrice(SecretFoes), r.SecretPrice(SecretHideout)}; got != want {
			t.Errorf("on level %d secrets cost %v, want %v", depth, got, want)
		}
	}
}
