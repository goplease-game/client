package crawler

import "github.com/goplease-game/game-server/ability"

// Better reports whether hero i would be better off with thing id than with
// what they wear: it is put on as WearAny does it, and all it takes off counts
// against it. A weapon that strikes in another way than the hero's is never
// better: that is the player's to choose.
func (r *Run) Better(i int, id ItemID) bool {
	was := r.gear[i]
	with := was
	if _, ok := with.Equip(id); !ok {
		return false
	}
	if old := was.attack(); old != "" && old != with.attack() {
		return false
	}

	return r.worth(i, &with) > r.worth(i, &was)
}

// WornFor returns what of the hero's things to compare thing id with: those they
// would take off to put it on, and if there is a free hand for a weapon, the one in the
// other. There is nothing if the slot is empty.
func (r *Run) WornFor(i int, id ItemID) []ItemID {
	with := r.gear[i]
	off, ok := with.Equip(id)
	if !ok || len(off) > 0 {
		return off
	}
	if in := r.gear[i].In(ItemByID(id).slots()[0]); in != "" {
		return []ItemID{in}
	}

	return nil
}

// BetterForAny reports whether thing id is Better for any of the heroes.
func (r *Run) BetterForAny(id ItemID) bool {
	for i := range r.gear {
		if r.Better(i, id) {
			return true
		}
	}

	return false
}

// attack returns the basic attack e gives, "" if none.
func (e *Equipment) attack() ability.ID {
	for _, id := range e.Skills() {
		if ab := ability.ByID(SkillByID(id).Ability); ab.IsBasicAttack() {
			return ab.ID
		}
	}

	return ""
}

// worth returns what it is worth to hero i to wear e: its HP, its ATK and its
// skills, as good as the hero is at them, but for those another hero has. HP, ATK and skills count as in the merchant's prices,
// and each level of a skill as one HP more.
func (r *Run) worth(i int, e *Equipment) int {
	sum := e.HP()*hpWorth + e.ATK()*atkWorth
	if it := ItemByID(e.In(SlotConsumable)); it != nil {
		sum += potionWorth
	}
	basic := false
	for _, id := range e.Skills() {
		level := r.SkillLevel(i, id)
		ab := ability.ByID(ability.AtLevel(SkillByID(id).Ability, level))
		switch {
		case !ab.IsBasicAttack():
			if len(r.Rivals(i, id)) > 0 {
				continue
			}
			sum += skillWorth + level*hpWorth
		case !basic: // only the first is the hero's
			basic = true
			sum += ab.Effect.BonusDamage * atkWorth
		}
	}

	return sum
}
