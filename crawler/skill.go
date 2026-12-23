package crawler

import (
	"slices"

	"github.com/goplease-game/game-server/ability"
)

// SkillID names a skill.
type SkillID string

// The weapons' skills. The others are named as the adventure's abilities
// they are: SkillID(ability.AdventureHeal).
const (
	SkillSwordStrike SkillID = "sword-strike"
	SkillStab        SkillID = "stab"
	SkillCleave      SkillID = "cleave"
	SkillArrowShot   SkillID = "arrow-shot"
	SkillBoltShot    SkillID = "bolt-shot"
	SkillMagicBolt   SkillID = "magic-bolt"
)

// Skill is something a hero can do in a fight, given by what they wear.
type Skill struct {
	ID          SkillID
	Name        string
	Description string
	// Icon is the skill's picture, a path under the game's data.
	Icon string
	// Ability is what the skill is in a fight: an ability of the
	// adventure's own list, or, for a weapon, a basic attack.
	Ability ability.ID
	// Items are the kinds of items that may come with the skill, see
	// skillsFor.
	Items []Kind
	// NeedsAllies marks a skill that does nothing for a hero alone: it is
	// not found by one.
	NeedsAllies bool
}

// The base weapons' skills are their plain attacks; their pictures are the
// arena's basic attacks for now.
const (
	meleeIcon = "abilities/basic_melee_attack.png"
	rangeIcon = "abilities/basic_range_attack.png"
	magicIcon = "abilities/basic_magic_attack.png"
)

// allSkills lists every skill. Which items a skill is found on, its Items
// say: to put a skill on another kind of item, add the kind there.
var allSkills = []*Skill{
	{ID: SkillSwordStrike, Name: "Sword Strike", Icon: meleeIcon, Ability: ability.BasicMeleeAttack,
		Description: "Strikes an adjacent enemy with the blade."},
	{ID: SkillStab, Name: "Stab", Icon: meleeIcon, Ability: ability.BasicMeleeAttack,
		Description: "A quick thrust at an adjacent enemy."},
	{ID: SkillCleave, Name: "Cleave", Icon: meleeIcon, Ability: ability.BasicMeleeAttack,
		Description: "A heavy swing at an adjacent enemy."},
	{ID: SkillArrowShot, Name: "Arrow Shot", Icon: rangeIcon, Ability: ability.BasicRangeAttack,
		Description: "Shoots an arrow at an enemy in sight."},
	{ID: SkillBoltShot, Name: "Bolt Shot", Icon: rangeIcon, Ability: ability.BasicRangeAttack,
		Description: "Shoots a crossbow bolt at an enemy in sight."},
	{ID: SkillMagicBolt, Name: "Magic Bolt", Icon: magicIcon, Ability: ability.BasicMagicAttack,
		Description: "Hurls a bolt of magic at an enemy in sight."},

	abilitySkill(ability.AdventureProvoke, KindHelmet),
	abilitySkill(ability.AdventureBattleCry, KindHelmet),
	abilitySkill(ability.AdventureFortify, KindShield),
	abilitySkill(ability.AdventurePowerPush, KindShield),
	abilitySkill(ability.AdventureShieldBash, KindShield),
	abilitySkill(ability.AdventureVenomBlade, KindPoison),
	abilitySkill(ability.AdventurePurify, KindArmor),
	abilitySkill(ability.AdventurePurge, KindArmor),
	abilitySkill(ability.AdventureDisrupt, KindArmor),
	abilitySkill(ability.AdventureHeal, KindGloves),
	abilitySkill(ability.AdventureHuntersMark, KindGloves),
	abilitySkill(ability.AdventureHaste, KindBoots),
	abilitySkill(ability.AdventureShadowStep, KindBoots),

	abilitySkill(ability.AdventureUndyingWill, KindNecklace),
	abilitySkill(ability.AdventureFrenzy, KindNecklace),
	abilitySkill(ability.AdventureExecutioner, KindNecklace),
	abilitySkill(ability.AdventureSteadyAim, KindNecklace),
	forAllies(abilitySkill(ability.AdventureCoverFire, KindNecklace)),
	forAllies(abilitySkill(ability.AdventureOpportunity, KindNecklace)),
	forAllies(abilitySkill(ability.AdventureFocusField, KindNecklace)),
	forAllies(abilitySkill(ability.AdventureBottomlessVial, KindNecklace)),
	forAllies(abilitySkill(ability.AdventureBodyguard, KindNecklace)),
}

// abilitySkill is ability id of the adventure as a skill found on items.
func abilitySkill(id ability.ID, items ...Kind) *Skill {
	ab := ability.ByID(id)

	return &Skill{
		ID: SkillID(id), Name: ab.Name, Description: ab.Description,
		Icon: "abilities/" + string(ab.Picture()) + ".png", Ability: id, Items: items,
	}
}

// forAllies marks sk as one that needs allies.
func forAllies(sk *Skill) *Skill {
	sk.NeedsAllies = true
	return sk
}

// SkillByID returns the skill id names; nil if there is none.
func SkillByID(id SkillID) *Skill {
	i := slices.IndexFunc(allSkills, func(sk *Skill) bool { return sk.ID == id })
	if i < 0 {
		return nil
	}

	return allSkills[i]
}

// skillsFor returns the skills an item of kind k may come with; for a hero
// alone, only those that do them some good.
func skillsFor(k Kind, alone bool) []*Skill {
	var out []*Skill
	for _, sk := range allSkills {
		if slices.Contains(sk.Items, k) && (!alone || !sk.NeedsAllies) {
			out = append(out, sk)
		}
	}

	return out
}
