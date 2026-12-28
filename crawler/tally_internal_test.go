package crawler

import "testing"

// The levels are counted as the party leaves them, and the one it is on as it is.
func TestTallyCountsLevels(t *testing.T) {
	r := NewRun(1, 1)
	if a := r.Tally(); a.Visited != 1 || a.Passed != 0 || a.Foes == 0 || a.Chests == 0 || a.Hideouts > 1 {
		t.Fatalf("at the start: %+v", a)
	}
	first := r.Tally()
	r.Level.Vaults[0].Open = true
	r.enter(2)
	a := r.Tally()
	if a.Visited != 2 || a.Passed != 1 || a.Foes != first.Foes+r.foes || a.DoorsOpened != 1 {
		t.Fatalf("on the second level: %+v", a)
	}
	if b := r.Tally(); b.Visited != a.Visited || b.Foes != a.Foes {
		t.Fatal("asked again, the tally is another")
	}

	r.enter(3)
	r.Level.Exit = r.Hero(0)
	r.descend()
	if a := r.Tally(); !r.Level.Rest || a.Visited != 3 || a.Passed != 3 {
		t.Fatalf("a place to rest is counted: %+v", a)
	}
	r.descend()
	if a := r.Tally(); r.Depth() != 4 || a.Visited != 4 || a.Passed != 3 {
		t.Fatalf("on the fourth level: %+v", a)
	}
	r.won = true
	if a := r.Tally(); a.Passed != 4 {
		t.Fatalf("%d levels passed by the way out", a.Passed)
	}
}

func TestTallyCountsSecretRooms(t *testing.T) {
	r := withHideout(t, 1, 2, SignCrack, contents{chests: true})
	a := r.Tally()
	r.openHideout()
	b := r.Tally()
	if a.Hideouts != b.Hideouts || b.Hideouts == 0 || b.HideoutsFound != a.HideoutsFound+1 || a.Chests != b.Chests {
		t.Fatalf("before it is found: %+v, after: %+v", a, b)
	}
}

// All the coins are accounted for: those got are those paid and those left.
func TestTallyAccountsForTheCoins(t *testing.T) {
	r := NewRun(1, 2)
	for i := range uint64(20) {
		r.treasure(i)
	}
	r.stats[0].HP = 1
	r.Stash(ItemGladius)
	r.goods = []Ware{{ID: ItemLongbow, Price: 30}}
	sold, secret := SellPrice(ItemGladius), r.SecretPrice(SecretLand)
	if !r.SellThing(len(r.bag)-1) || !r.BuyWare(0) || !r.Heal() || !r.Buy(SecretLand) {
		t.Fatal("no deal")
	}
	_, played := r.Gamble(r.Stakes()[0])
	a := r.Tally()
	if !played || a.Games != 1 || a.Winnings != r.Winnings() || a.CoinsEarned != sold {
		t.Fatalf("%+v", a)
	}
	if a.CoinsSpent != 30+HealPrice+secret || a.CoinsFound+a.CoinsEarned+a.Winnings != a.CoinsSpent+a.Coins {
		t.Fatalf("the coins do not add up: %+v", a)
	}
}

func TestTallyCountsBattles(t *testing.T) {
	fight := func() *Run {
		r := NewRun(1, 2)
		r.packs = []Pack{
			{Enemies: []Enemy{{Foe: FoeRat}, {Foe: FoeBully}}},
			{Enemies: []Enemy{{Foe: FoeRat}}},
			{Enemies: []Enemy{{Foe: FoeWerewolf}}},
		}
		r.facing, r.fighting = 0, true
		r.JoinBattle(1)

		return r
	}
	heroes := func(r *Run) []HeroOutcome {
		return []HeroOutcome{
			{HP: 5, Cell: r.Hero(0), Refills: 2, UsedItem: true, Practice: &Practice{ups: 3}},
			{HP: 0, Cell: r.Hero(1), Practice: &Practice{ups: 1}},
		}
	}

	r := fight()
	r.EndBattle(true, heroes(r))
	r.CountFight(Fight{Dealt: 7, Taken: 4})
	r.CountFight(Fight{Dealt: 1, Blocked: 2, Healed: 3})
	a := r.Tally()
	if a.Battles != 1 || a.Escapes != 0 || a.Slain[FoeRat] != 2 || a.Slain[FoeBully] != 1 || a.SlainAll() != 3 {
		t.Errorf("won: %+v", a)
	}
	if a.Potions != 3 || a.Lessons != 4 || a.Dealt != 8 || a.Taken != 4 || a.Blocked != 2 || a.Healed != 3 {
		t.Errorf("won: %+v", a)
	}

	// The rat of the first pack got off, all the others in the battle fell.
	foes := func(r *Run) [][]FoeOutcome {
		return [][]FoeOutcome{{{HP: 2, Cell: r.Level.Start}, {}}, {{}}, {{HP: 9}}}
	}
	r = fight()
	r.Escape(heroes(r), foes(r))
	if a := r.Tally(); a.Battles != 1 || a.Escapes != 1 || a.Slain[FoeRat] != 1 || a.Slain[FoeBully] != 1 || a.SlainAll() != 2 {
		t.Errorf("got away: %+v", a)
	}

	r = fight()
	r.Lose(heroes(r), foes(r))
	r.Lose(heroes(r), foes(r))
	if a := r.Tally(); !r.Lost() || a.Battles != 1 || a.SlainAll() != 2 || a.Potions != 3 || a.Passed != 0 {
		t.Errorf("lost: %+v", a)
	}
}
