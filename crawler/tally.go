package crawler

import (
	"maps"
	"time"
)

// Tally is what an adventure came to, from its start.
type Tally struct {
	Fight

	// Visited are the levels the party has been on, Passed those it left by the
	// stairs, and Cleared those with nothing left to do, see Run.Cleared.
	Visited, Passed, Cleared int
	// Survivors are the heroes who made it to the way out of the dungeon, whether they took it
	// or went on below.
	Survivors int
	// Hideouts are the secret rooms on the levels visited, and HideoutsFound those
	// found.
	Hideouts, HideoutsFound int
	// Chests are the chests on the levels visited, but for those behind locked
	// doors, and ChestsOpened those opened; DoorsOpened are the locked doors.
	Chests, ChestsOpened, DoorsOpened int

	// Foes are the foes there were on the levels visited; Slain, those beaten, by
	// kind.
	Foes  int
	Slain map[FoeID]int
	// Battles are the battles fought, and Escapes those the party got away from.
	Battles, Escapes int
	// Exploring is the time out of battle; Fight.Time has it, too.
	Exploring time.Duration

	// CoinsFound are the coins of the chests and the foes, CoinsEarned those got
	// for things sold, CoinsSpent those paid, and Winnings those won at dice, less
	// those lost, over Games games. Coins are what the party has now.
	CoinsFound, CoinsEarned, CoinsSpent, Winnings, Games, Coins int

	Things  int // things found to wear
	Potions int // potions drunk
	Lessons int // how many times a hero got better at a skill
}

// Fight is what the party did and took in its battles.
type Fight struct {
	Dealt   int // damage dealt to the foes
	Taken   int // damage taken past the shields
	Blocked int // damage the shields took
	Healed  int // HP restored
	Time    time.Duration
}

// SlainAll returns how many foes were beaten, of all kinds.
func (t *Tally) SlainAll() int {
	n := 0
	for _, k := range t.Slain {
		n += k
	}

	return n
}

// Income returns the coins got: found, for things sold, and won at dice.
func (t *Tally) Income() int { return t.CoinsFound + t.CoinsEarned + max(0, t.Winnings) }

// Tally returns what the adventure has come to so far, the level the party is
// on counted.
func (r *Run) Tally() Tally {
	t := r.tally
	t.Slain = maps.Clone(t.Slain)
	t.Coins = r.coins
	r.countLevel(&t)
	if r.won {
		t.Passed++
		t.Survivors = r.size
	}

	return t
}

// countLevel adds the level the party is on, as it is now, to t. A place to rest
// is no level, but what is found there counts.
func (r *Run) countLevel(t *Tally) {
	if !r.Level.Rest {
		t.Visited++
		if r.Cleared() {
			t.Cleared++
		}
	}
	if h := r.Level.Hideout; h != nil {
		t.Hideouts++
		if h.Open {
			t.HideoutsFound++
		}
	}
	left, all := r.ChestsLeft()
	t.Chests += all
	t.ChestsOpened += all - left
	for _, v := range r.Level.Vaults {
		if v.Open {
			t.DoorsOpened++
		}
	}
	t.Foes += r.foes
}

// CountFight adds what the party did and took in a battle to the tally.
func (r *Run) CountFight(f Fight) {
	t := &r.tally.Fight
	t.Dealt += f.Dealt
	t.Taken += f.Taken
	t.Blocked += f.Blocked
	t.Healed += f.Healed
	t.Time += f.Time
}

// countBattle adds a battle over to the tally: what the heroes used up and learnt
// in it, those who fell too.
func (r *Run) countBattle(heroes []HeroOutcome) {
	r.tally.Battles++
	for _, h := range heroes {
		r.tally.Potions += h.Refills
		if h.UsedItem {
			r.tally.Potions++
		}
		if h.Practice != nil {
			r.tally.Lessons += h.Practice.ups
		}
	}
}

// countSlain adds the foes of p who fell in a battle to the tally. out is as
// survivors takes it.
func (r *Run) countSlain(p Pack, out []FoeOutcome) {
	if r.tally.Slain == nil {
		r.tally.Slain = make(map[FoeID]int)
	}
	for i, e := range p.Enemies {
		if i >= len(out) || out[i].HP <= 0 {
			r.tally.Slain[e.Foe]++
		}
	}
}

// Lose ends the adventure with the battle the party has lost. heroes and foes are
// as Escape takes them. The battle stays on, to be looked at. It does nothing out
// of battle.
func (r *Run) Lose(heroes []HeroOutcome, foes [][]FoeOutcome) {
	if !r.fighting || r.lost {
		return
	}
	r.countBattle(heroes)
	for i, p := range r.packs {
		if r.InBattle(i) && i < len(foes) {
			r.countSlain(p, foes[i])
		}
	}
	r.lost = true
}

// pay takes n coins for something bought.
func (r *Run) pay(n int) {
	r.coins -= n
	r.tally.CoinsSpent += n
}
