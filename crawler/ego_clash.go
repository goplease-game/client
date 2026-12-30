package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/game-server/ability"
)

// Heroes with the same skill get in each other's way: it is an Ego Clash. Each of them
// waits for the skill a turn longer for every other hero who has it, and learns it at half
// the pace; when there are three of them, nobody learns it at all. A thing with a skill the
// party has already is found less often, too.

const (
	// rivalsLearnNothing is how many others with the same skill keep a hero from
	// getting better at it.
	rivalsLearnNothing = 2
	// maxRerolls is how many times a thing whose skill the party has is made anew.
	maxRerolls = 2
	// freshStream picks the random numbers of the things made anew.
	freshStream = 0xF4E5
)

// shared reports whether skill id is one heroes get in each other's way with: any but the
// plain attacks and the personalities.
func shared(id SkillID) bool {
	sk := SkillByID(id) // nil for the ability of a plain attack, that many skills are
	return sk != nil && !ability.ByID(sk.Ability).IsBasicAttack() && !slices.Contains(Personalities, id)
}

// Rivals returns the other heroes standing who have skill id, which is an Ego Clash for
// hero i if they have it, too.
func (r *Run) Rivals(i int, id SkillID) []int {
	if !shared(id) {
		return nil
	}
	var others []int
	for j := range r.gear {
		if j != i && r.stats[j].HP > 0 && slices.Contains(r.gear[j].Skills(), id) {
			others = append(others, j)
		}
	}

	return others
}

// LearnsWith reports whether a hero gets better at a skill that so many others have.
func LearnsWith(others int) bool { return others < rivalsLearnNothing }

// rivals returns how many others have each of the skills of hero i, but for those nobody
// else has.
func (r *Run) rivals(i int) map[SkillID]int {
	rivals := make(map[SkillID]int)
	for _, id := range r.gear[i].Skills() {
		if n := len(r.Rivals(i, id)); n > 0 {
			rivals[id] = n
		}
	}

	return rivals
}

// ExtraCooldown returns how many turns longer hero i waits for their abilities because of
// the others who have them, by the ability without its level.
func (r *Run) ExtraCooldown(i int) map[ability.ID]int {
	extra := make(map[ability.ID]int)
	for id, n := range r.rivals(i) {
		extra[SkillByID(id).Ability] = n
	}

	return extra
}

// having returns how many of the party's things, worn or in the bag, give a skill that
// thing id does, too.
func (r *Run) having(id ItemID) int {
	things := slices.Clone(r.bag)
	for i := range r.gear {
		things = append(things, r.gear[i].slots[:]...)
	}
	most := 0
	for _, sk := range ItemByID(id).Skills {
		if !shared(sk) {
			continue
		}
		n := 0
		for _, t := range things {
			if it := ItemByID(t); it != nil && slices.Contains(it.Skills, sk) {
				n++
			}
		}
		most = max(most, n)
	}

	return most
}

// fresh returns thing id, or another of its kind if the party has the skill it gives:
// made anew once if they have it once, twice if more. The new one may give it, too. A
// kind with the one skill gives way to any other.
func (r *Run) fresh(id ItemID) ItemID {
	base, improved := splitImproved(id)
	it := ItemByID(base)
	if it == nil || it.Level == 0 {
		return id // not one of those made up
	}
	var rng *rand.Rand
	for n := range maxRerolls {
		if r.having(base) <= n {
			break
		}
		if rng == nil {
			rng = rand.New(rand.NewPCG(seedOf(base), freshStream)) //nolint:gosec // a game's loot, not a secret
		}
		if it.Kind == KindPoison {
			base = rollLoot(rng, it.Level)
		} else {
			base = loot{kind: it.Kind, level: it.Level, seed: rng.Uint32()}.id()
		}
	}
	for range improved {
		better, ok := betterOf(base)
		if !ok {
			return id // it cannot be as good
		}
		base = better
	}

	return base
}

// sharesSkill reports whether thing id would give hero i a skill another hero has.
func (r *Run) sharesSkill(i int, id ItemID) bool {
	return slices.ContainsFunc(ItemByID(id).Skills, func(sk SkillID) bool { return len(r.Rivals(i, sk)) > 0 })
}
