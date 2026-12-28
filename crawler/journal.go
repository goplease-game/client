package crawler

import "maps"

// Leg is a part of the adventure: one level the party has been on, or one place to
// rest, and what it did there.
type Leg struct {
	Depth int
	Rest  bool // a place to rest, the one after level Depth
	Name  string
	// Tally is what was done there alone. Coins are how much the party's coins
	// grew, below 0 if they shrank.
	Tally Tally
}

// HasRest reports whether there is a place to rest after level depth of a dungeon of
// that many levels.
func HasRest(depth, levels int) bool { return depth%restEvery == 0 && depth < levels }

// Legs returns the adventure so far part by part, the one the party is on last. A
// level it went past by a shortcut is not there.
func (r *Run) Legs() []Leg {
	legs := make([]Leg, 0, len(r.legs)+1)
	legs = append(legs, r.legs...)

	return append(legs, r.leg(r.Tally()))
}

// leg is the part of the adventure the party is on, now being what the adventure
// has come to with it.
func (r *Run) leg(now Tally) Leg {
	return Leg{Depth: r.Level.Depth, Rest: r.Level.Rest, Name: r.Level.Name(), Tally: now.since(r.before)}
}

// closeLeg ends the part of the adventure the party is leaving, the tally counted.
func (r *Run) closeLeg() {
	now := r.tally
	now.Slain = maps.Clone(now.Slain)
	now.Coins = r.coins
	r.legs = append(r.legs, r.leg(now))
	r.before = now
}

// since returns what was done after the adventure had come to b.
func (t *Tally) since(b Tally) Tally {
	d := *t
	d.Visited -= b.Visited
	d.Passed -= b.Passed
	d.Cleared -= b.Cleared
	d.Hideouts -= b.Hideouts
	d.HideoutsFound -= b.HideoutsFound
	d.Chests -= b.Chests
	d.ChestsOpened -= b.ChestsOpened
	d.DoorsOpened -= b.DoorsOpened
	d.Foes -= b.Foes
	d.Slain = make(map[FoeID]int)
	for id, n := range t.Slain {
		if n -= b.Slain[id]; n > 0 {
			d.Slain[id] = n
		}
	}
	d.Battles -= b.Battles
	d.Escapes -= b.Escapes
	d.Dealt -= b.Dealt
	d.Taken -= b.Taken
	d.Blocked -= b.Blocked
	d.Healed -= b.Healed
	d.Time -= b.Time
	d.Exploring -= b.Exploring
	d.CoinsFound -= b.CoinsFound
	d.CoinsEarned -= b.CoinsEarned
	d.CoinsSpent -= b.CoinsSpent
	d.Winnings -= b.Winnings
	d.Games -= b.Games
	d.Coins -= b.Coins
	d.Things -= b.Things
	d.Potions -= b.Potions
	d.Lessons -= b.Lessons

	return d
}
