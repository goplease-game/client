package crawler

import (
	"slices"

	"github.com/goplease-game/game-server/ability"
)

// Companion is a hero who has been in the party and stayed behind: they keep
// what they wear, what they have learnt and their wounds.
type Companion struct {
	gear   Equipment
	stats  Stats
	skills skillBook
	hidden int
	order  []ability.ID // see Run.order
	depth  int          // the level they stayed on
}

// Rejoin has the stranger on this level, who has been in the party before,
// come back as they were, rested if it is on another level. It returns which
// hero they are now.
func (r *Run) Rejoin(c *Companion) (hero int, ok bool) {
	defer r.act(DoJoin)()
	hero, ok = r.enlist(c.stats)
	if !ok {
		return 0, false
	}
	r.gear[hero], r.skills[hero], r.hidden[hero] = c.gear, c.skills, c.hidden
	r.order[hero] = c.order
	if c.depth != r.Level.Depth {
		r.hidden[hero] = 0
		r.stats[hero].HP = r.maxHP(hero)
	}
	r.look()

	return hero, true
}

// Swap has hero i stay behind and the stranger on this level take their place
// in the party, last of the heroes: join, Join or Rejoin, is who they are. The
// one who stays stands where the stranger stood, and may be talked to there. ok
// is false, and nothing changes, if there is nobody to take or to leave.
func (r *Run) Swap(i int, join func() (hero int, ok bool)) (left *Companion, ok bool) {
	defer r.act(DoSwap, i)()
	if !r.hasStranger || r.fighting || i < 0 || i >= len(r.heroes) || len(r.heroes) < 2 {
		return nil, false
	}
	left = &Companion{
		gear: r.gear[i], stats: r.stats[i], skills: r.skills[i], hidden: r.hidden[i], order: r.order[i], depth: r.Level.Depth,
	}
	cell, at := r.heroes[i].cell, r.stranger
	r.drop(i)
	hero, ok := join()
	if !ok {
		return nil, false
	}
	r.heroes[hero] = walker{cell: cell}
	r.stranger, r.hasStranger = at, true
	r.Strangers++
	r.look()

	return left, true
}

// drop takes hero i out of the party.
func (r *Run) drop(i int) {
	r.heroes = slices.Delete(r.heroes, i, i+1)
	r.gear = slices.Delete(r.gear, i, i+1)
	r.stats = slices.Delete(r.stats, i, i+1)
	r.skills = slices.Delete(r.skills, i, i+1)
	r.hidden = slices.Delete(r.hidden, i, i+1)
	r.order = slices.Delete(r.order, i, i+1)
	r.size--
}
