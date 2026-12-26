package crawler

import (
	"slices"

	"github.com/goplease-game/game-server/ability"
)

// Personalities are the skills that work by themselves. A hero has one from the
// start, for good: it is a part of who they are, and no thing gives another.
var Personalities = []SkillID{
	SkillID(ability.AdventureUndyingWill),
	SkillID(ability.AdventureFrenzy),
	SkillID(ability.AdventureCoverFire),
	SkillID(ability.AdventureOpportunity),
	SkillID(ability.AdventureFocusField),
	SkillID(ability.AdventureBottomlessVial),
	SkillID(ability.AdventureExecutioner),
	SkillID(ability.AdventureBodyguard),
	SkillID(ability.AdventureSteadyAim),
}

// PersonalityOf returns the personality made after passive, a passive ability of
// the arena; "" if there is none.
func PersonalityOf(passive ability.ID) SkillID {
	i := slices.IndexFunc(Personalities, func(id SkillID) bool { return ability.ID(id).Is(passive) })
	if i < 0 {
		return ""
	}

	return Personalities[i]
}

// SetPersonality makes id, one of Personalities, the personality of hero i.
func (r *Run) SetPersonality(i int, id SkillID) {
	r.skills[i] = slices.DeleteFunc(r.skills[i], func(k KnownSkill) bool { return k.innate })
	if slices.Contains(Personalities, id) {
		r.skills[i] = append(r.skills[i], KnownSkill{ID: id, Level: 1, innate: true})
	}
}

// Personality returns the personality of hero i; "" if they have none.
func (r *Run) Personality(i int) SkillID {
	for _, k := range r.skills[i] {
		if k.innate {
			return k.ID
		}
	}

	return ""
}

// skillsOf returns the skills hero i can use: those of what they wear, and last
// their personality.
func (r *Run) skillsOf(i int) []SkillID {
	skills := r.gear[i].Skills()
	if id := r.Personality(i); id != "" {
		skills = append(skills, id)
	}

	return skills
}
