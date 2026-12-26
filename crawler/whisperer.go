package crawler

import (
	"math/rand/v2"

	"github.com/goplease-game/client/ds"
)

const (
	// The whisperer takes secretPrice coins for a secret, and hideoutPrice for
	// where the secret room is, and as much again for each level down, the first
	// included. Each secret bought makes the others on the level secretMarkup dearer.
	secretPrice  = 10
	hideoutPrice = 25
	secretMarkup = 10
	// whispererStream picks the random numbers the whisperer is placed with,
	// apart from the level's own.
	whispererStream = 0x3B1D
)

// Secret is a thing the whisperer knows of the level, and sells.
type Secret int

// The whisperer's secrets.
const (
	SecretLand   Secret = iota // how much of the level the party has seen
	SecretFoes                 // how many foes are left
	SecretChests               // how many chests are still closed
	// SecretHideout is where the secret room is. The whisperer does not offer it, see
	// HoldsBack.
	SecretHideout
)

// Whisperer returns where on this level the one who sells secrets stands;
// ok is false if they are not here.
func (r *Run) Whisperer() (c ds.HexCoord, ok bool) {
	return r.whisperer, r.hasWhisperer
}

// SecretPrice returns how many coins the whisperer on this level takes for
// secret s now.
func (r *Run) SecretPrice(s Secret) int {
	price := secretPrice
	if s == SecretHideout {
		price = hideoutPrice
	}

	return price*(1+r.Level.Depth) + secretMarkup*len(r.secrets)
}

// Buy buys secret s, which the party knows on this level from then on. It
// reports false, and changes nothing, if it knows it, has too few coins or
// cannot ask for it yet. With where the secret room is comes a map to see it on.
func (r *Run) Buy(s Secret) bool {
	defer r.act(DoBuySecret, int(s))()
	if r.secrets[s] || r.coins < r.SecretPrice(s) || s == SecretHideout && !r.HoldsBack() {
		return false
	}
	r.pay(r.SecretPrice(s))
	r.secrets[s] = true
	if s == SecretHideout {
		r.hasMap, r.oldMap = true, nil
	}

	return true
}

// HoldsBack reports whether the party has reason to think that the whisperer has
// not told all: the level is cleared and all the other secrets are bought, and
// yet there is a secret room not found.
func (r *Run) HoldsBack() bool {
	return r.unfound() != nil && !r.secrets[SecretHideout] && r.Cleared() &&
		r.secrets[SecretLand] && r.secrets[SecretFoes] && r.secrets[SecretChests]
}

// ToldHideout returns the cells of the secret room while the party knows where it
// is and has not found the way in; nil otherwise.
func (r *Run) ToldHideout() []ds.HexCoord {
	if h := r.unfound(); h != nil && r.secrets[SecretHideout] {
		return h.Cells
	}

	return nil
}

// Knows reports whether the party has bought secret s on this level.
func (r *Run) Knows(s Secret) bool { return r.secrets[s] }

// Explored returns how much of the level's floor the party has seen, in
// whole percent: 100 only when it has seen all of it. The vaults do not count,
// opened or not: there is a key to one of them at most. The
// secret room does, found or not: what is missing tells that there is one.
func (r *Run) Explored() int {
	all := r.floorToSee()
	if h := r.unfound(); h != nil {
		all += len(h.Cells) + len(h.Passage)
	}

	return 100 * r.seenFloor / all //nolint:mnd
}

// floorToSee returns how many cells of floor there are to see, but for those of
// the vaults and of a secret room not found.
func (r *Run) floorToSee() int {
	n := len(r.Level.Floor)
	for _, v := range r.Level.Vaults {
		if v.Open {
			n -= len(v.Cells) + 1 // and the door
		}
	}

	return n
}

// unfound returns the secret room of this level if the party has not found it;
// nil if it has, or there is none.
func (r *Run) unfound() *Hideout {
	if h := r.Level.Hideout; h != nil && !h.Open {
		return h
	}

	return nil
}

// FoesLeft returns how many of the foes on this level are not beaten yet,
// and how many there were, with those in the secret room, found or not.
func (r *Run) FoesLeft() (left, all int) {
	for _, p := range r.packs {
		left += len(p.Enemies)
	}
	if h := r.unfound(); h != nil {
		left += len(h.foes)
	}

	return left, r.foes
}

// ChestsLeft returns how many of the chests on this level are still closed,
// and how many there are, with those in the secret room, found or not, but for
// those in the vaults.
func (r *Run) ChestsLeft() (left, all int) {
	for _, c := range r.chests {
		if c.vault {
			continue
		}
		all++
		if !c.Open {
			left++
		}
	}
	if h := r.unfound(); h != nil {
		left += h.chests
		all += h.chests
	}

	return left, all
}

// Cleared reports whether nothing is left to do on this level: the party has
// seen all of it, beaten every foe and opened every chest. What the vaults
// hold is not needed for it, nor is a secret room until it is found: this is for
// everyone to see, and would give it away. The whisperer's secrets do count it.
// There is never anything to do in a place to rest.
func (r *Run) Cleared() bool {
	if r.Level.Rest {
		return true
	}
	foes, _ := r.FoesLeft()
	chests, _ := r.ChestsLeft()
	if h := r.unfound(); h != nil {
		foes -= len(h.foes)
		chests -= h.chests
	}

	return foes == 0 && chests == 0 && r.seenFloor == r.floorToSee()
}

// placeWhisperer puts the whisperer on the level, in a random place where
// they block no way. The stranger is placed before them.
func (r *Run) placeWhisperer() {
	l := r.Level
	rng := rand.New(rand.NewPCG(uint64(l.Seed), uint64(l.Depth)<<32|whispererStream)) //nolint:gosec // a place in a game, not a secret
	r.whisperer, r.hasWhisperer = r.freeSpot(rng)
}

// whispererAt reports whether the whisperer stands on c.
func (r *Run) whispererAt(c ds.HexCoord) bool { return r.hasWhisperer && r.whisperer == c }

// SomeoneAt reports whether someone to talk to stands on c: the stranger,
// the whisperer, the cat, one of the farm or the keeper of an open vault.
func (r *Run) SomeoneAt(c ds.HexCoord) bool {
	_, keeper := r.keeperAt(c)
	return keeper || r.strangerAt(c) || r.whispererAt(c) || r.catAt(c) || r.farmAt(c)
}
