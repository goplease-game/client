package crawler

import (
	"slices"
	"testing"
)

func TestHealerHealsEveryone(t *testing.T) {
	r := NewRun(1, 3)
	r.AddCoins(2*HealPrice - 1)
	if r.Hurt() || r.Heal() || r.Coins() != 2*HealPrice-1 {
		t.Fatal("coins are taken for healing nobody")
	}
	r.stats[0].HP = 1
	r.stats[1].HP--
	if !r.Hurt() || !r.Heal() || r.Coins() != HealPrice-1 {
		t.Fatalf("not healed, %d coins left", r.Coins())
	}
	for i := range r.Heroes() {
		if st := r.Stats(i); st.HP != st.MaxHP {
			t.Errorf("hero %d has %d of %d HP", i, st.HP, st.MaxHP)
		}
	}
	r.stats[0].HP = 1
	if r.Heal() || r.stats[0].HP != 1 {
		t.Fatal("healed for too few coins")
	}
}

func TestDiceAreFair(t *testing.T) {
	const games, stake = 4000, 10
	r := NewRun(1, 1)
	if _, ok := r.Gamble(stake); ok {
		t.Fatal("played without coins")
	}
	r.AddCoins(games * stake)
	if _, ok := r.Gamble(stake + 1); ok {
		t.Fatal("played for a stake there is not")
	}
	won := 0
	for i := range games {
		r.Seed, r.games = int64(i), 0 // each as the first with another gambler
		was := r.Coins()
		th, ok := r.Gamble(stake)
		if !ok {
			t.Fatal("no game")
		}
		for _, d := range [4]int{th.Ours[0], th.Ours[1], th.Theirs[0], th.Theirs[1]} {
			if d < 1 || d > diceSides {
				t.Fatalf("a die shows %d", d)
			}
		}
		want := was - stake
		if th.Won() {
			won++
			want = was + stake
		}
		if r.Coins() != want {
			t.Fatalf("%+v: %d coins, had %d", th, r.Coins(), was)
		}
	}
	if share := float64(won) / games; share < 0.46 || share > 0.54 {
		t.Errorf("won %d of %d games", won, games)
	}
}

func TestGamblerPlaysThreeGamesOnALevel(t *testing.T) {
	r := NewRun(1, 1)
	r.AddCoins(1000)
	had := r.Coins()
	for left := 3; left > 0; left-- {
		if r.GamesLeft() != left {
			t.Fatalf("%d games left, want %d", r.GamesLeft(), left)
		}
		if _, ok := r.Gamble(10); !ok {
			t.Fatal("no game")
		}
	}
	was := r.Coins()
	if r.Winnings() != was-had || r.Winnings() == 0 {
		t.Fatalf("won %d, the coins say %d", r.Winnings(), was-had)
	}
	if _, ok := r.Gamble(10); ok || r.Coins() != was {
		t.Fatal("a fourth game is played")
	}
	r.enter(2)
	if r.GamesLeft() != 3 || r.Winnings() != 0 {
		t.Fatal("the next gambler does not play")
	}
}

func TestGamblerSentAwayNeverComesBack(t *testing.T) {
	was := 0
	for seed := int64(1); seed <= 10; seed++ {
		r := NewRun(seed, 1)
		r.SwearOffDice()
		for depth := 1; depth <= 4; depth++ {
			if depth > 1 {
				r.enter(depth)
			}
			for _, v := range Generate(r.Seed, depth).Vaults {
				if v.Keeper == KeeperGambler {
					was++
				}
			}
			kinds := map[Keeper]bool{}
			for _, v := range r.Level.Vaults {
				kinds[v.Keeper] = true
			}
			if kinds[KeeperGambler] || len(kinds) != len(r.Level.Vaults) {
				t.Errorf("seed %d, level %d: the vaults have %v", seed, depth, kinds)
			}
		}
	}
	if was == 0 {
		t.Fatal("the gambler was in no vault anyway: pick other seeds")
	}

	// The vault he leaves open stays, with nobody in it.
	r := NewRun(1, 1)
	r.Level.Vaults[0].Keeper, r.Level.Vaults[0].Open = KeeperGambler, true
	r.SwearOffDice()
	if len(r.Keepers()) != 0 || r.SomeoneAt(r.Level.Vaults[0].center) {
		t.Fatal("the gambler stays in his vault")
	}
}

// The gambler plays for more on each level down, and no longer for what he did above.
func TestStakesGrowWithTheLevel(t *testing.T) {
	r := NewRun(1, 1)
	r.AddCoins(10000)
	for depth, want := range map[int][]int{1: {10, 50, 100}, 4: {40, 200, 400}, 10: {100, 500, 1000}} {
		r.enter(depth)
		if got := r.Stakes(); !slices.Equal(got, want) {
			t.Errorf("on level %d the stakes are %v, want %v", depth, got, want)
		}
		was := r.Coins()
		if _, ok := r.Gamble(want[2]); !ok || r.Coins() != was+r.Winnings() || r.Winnings() == 0 {
			t.Errorf("on level %d he does not play for %d", depth, want[2])
		}
		if _, ok := r.Gamble(10); ok != (depth == 1) {
			t.Errorf("on level %d he plays for 10: %v", depth, ok)
		}
	}
}
