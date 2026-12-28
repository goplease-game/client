package crawler

import (
	"math/rand/v2"
	"slices"
)

// baseStakes are how many coins the gambler plays for on the first level.
var baseStakes = [...]int{10, 50, 100}

// Stakes returns how many coins the gambler on this level plays for: as many times more
// as it is deep, for the party gets richer on the way down.
func (r *Run) Stakes() []int {
	stakes := make([]int, 0, len(baseStakes))
	for _, s := range baseStakes {
		stakes = append(stakes, s*r.Level.Depth)
	}

	return stakes
}

// maxGames is how many games the gambler plays with the party on a level.
const maxGames = 3

// GamesLeft returns how many more games the gambler on this level plays.
func (r *Run) GamesLeft() int { return maxGames - r.games }

// Winnings returns how many coins the party has won from the gambler on this
// level; below zero, how many it has lost.
func (r *Run) Winnings() int { return r.winnings }

// Hurt reports whether any hero is wounded.
func (r *Run) Hurt() bool {
	for i := range r.stats {
		if r.stats[i].HP < r.maxHP(i) {
			return true
		}
	}

	return false
}

// Heal has the healer make every hero whole for HealPrice coins. It reports false, and changes nothing, if nobody is hurt or the party
// has too few coins.
func (r *Run) Heal() bool {
	defer r.act(DoHeal)()
	if !r.Hurt() || r.coins < HealPrice {
		return false
	}
	r.pay(HealPrice)
	for i := range r.stats {
		r.hidden[i] = 0
		r.stats[i].HP = r.maxHP(i)
	}
	r.look()

	return true
}

// SwearOffDice has the gambler leave for good: he is gone from this level, and
// is in no vault of the adventure any more.
func (r *Run) SwearOffDice() {
	defer r.act(DoSwearOffDice)()
	r.noGambler = true
	r.replaceGambler()
}

// Throw is a game of dice: two dice of the party's against two of the
// gambler's. The higher sum wins.
type Throw struct {
	Ours, Theirs [2]int
}

// Won reports whether the party has won the game.
func (t Throw) Won() bool { return t.Ours[0]+t.Ours[1] > t.Theirs[0]+t.Theirs[1] }

// Gamble plays a game of dice with the gambler for stake coins, one of
// Stakes: the party gets as many more, or loses them. Equal sums are thrown
// again, so either wins as often. ok is false, and there is no game, if the
// party has too few coins or the gambler has played enough.
func (r *Run) Gamble(stake int) (t Throw, ok bool) {
	defer r.act(DoGamble, stake)()
	if !slices.Contains(r.Stakes(), stake) || r.coins < stake || r.GamesLeft() <= 0 {
		return Throw{}, false
	}
	r.games++
	r.tally.Games++
	rng := rand.New(rand.NewPCG(uint64(r.Seed)+uint64(r.games), r.Level.stream(diceStream))) //nolint:gosec // a game of dice for coins of a game
	die := func() int { return 1 + rng.IntN(diceSides) }
	for t.Ours[0]+t.Ours[1] == t.Theirs[0]+t.Theirs[1] {
		t = Throw{Ours: [2]int{die(), die()}, Theirs: [2]int{die(), die()}}
	}
	if t.Won() {
		r.coins += stake
		r.winnings += stake
		r.tally.Winnings += stake
	} else {
		r.coins -= stake
		r.winnings -= stake
		r.tally.Winnings -= stake
	}

	return t, true
}

// replaceGambler puts one of the keepers not on this level in the gambler's
// place, once the party has sworn off dice, in the vaults still locked.
func (r *Run) replaceGambler() {
	if !r.noGambler {
		return
	}
	var others []Keeper
	for k := range Keeper(keeperCount) {
		if !slices.ContainsFunc(r.Level.Vaults, func(v Vault) bool { return v.Keeper == k }) {
			others = append(others, k)
		}
	}
	rng := rand.New(rand.NewPCG(uint64(r.Seed), uint64(r.Level.Depth)<<32|diceStream)) //nolint:gosec // not a secret
	for i := range r.Level.Vaults {
		if v := &r.Level.Vaults[i]; v.Keeper == KeeperGambler && !v.Open {
			v.Keeper = others[rng.IntN(len(others))]
		}
	}
}
