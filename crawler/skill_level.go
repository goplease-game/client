package crawler

import (
	"slices"

	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

const (
	// MaxSkillLevel is the highest level of a skill.
	MaxSkillLevel = ability.MaxLevel
	// SkillLevels is how many levels a hero can have in all their skills
	// together. The player is not told of it.
	SkillLevels = 40
)

// practice is how many uses of a skill at a level take it to the next: the
// first number is the way from level 1 to 2, the last from 9 to 10. A skill
// used often takes more of them.
type practice [MaxSkillLevel - 1]int

var (
	// often is for the weapons' attacks: several times a battle.
	often = practice{4, 8, 12, 16, 20, 24, 28, 32, 36}
	// sometimes is for what is used once or twice a battle, and for the passives
	// that work by themselves.
	sometimes = practice{2, 4, 6, 8, 10, 12, 14, 16, 18}
	// seldom is for what waits long for its turn, or for its moment.
	seldom = practice{1, 2, 3, 4, 5, 6, 7, 8, 9}
	// hardlyEver is for what works once in many battles.
	hardlyEver = practice{1, 1, 1, 1, 2, 2, 2, 3, 3}
)

// practices are the uses each skill takes; for one not here, sometimes.
var practices = map[SkillID]*practice{
	SkillSwordStrike: &often,
	SkillStab:        &often,
	SkillCleave:      &often,
	SkillArrowShot:   &often,
	SkillBoltShot:    &often,
	SkillMagicBolt:   &often,

	SkillID(ability.AdventureFortify):     &seldom,
	SkillID(ability.AdventureBattleCry):   &seldom,
	SkillID(ability.AdventureDisrupt):     &seldom,
	SkillID(ability.AdventureHuntersMark): &seldom,
	SkillID(ability.AdventureShadowStep):  &seldom,
	SkillID(ability.AdventurePurge):       &seldom,
	SkillID(ability.AdventurePurify):      &seldom,
	SkillID(ability.AdventureHaste):       &seldom,
	SkillID(ability.AdventureFrenzy):      &seldom,

	SkillID(ability.AdventureUndyingWill): &hardlyEver,
}

// KnownSkill is a skill a hero has used, and how good they are at it.
type KnownSkill struct {
	ID    SkillID
	Level int
	// uses is how many times they have used it at this level.
	uses int
}

// SkillChange is a skill of a hero gone up or down to Level; 0 is for one
// forgotten.
type SkillChange struct {
	Skill SkillID
	Level int
	Up    bool
	// Ability is what the hero can do by the skill now, at its new level; "" if
	// nothing they wear lets them.
	Ability ability.ID
}

// skillBook holds the skills a hero has used, worn or not, the one used last
// at the end. All their levels together are SkillLevels at most.
type skillBook []KnownSkill

// level returns the level of skill id: the first for one never used.
func (b *skillBook) level(id SkillID) int {
	for _, k := range *b {
		if k.ID == id {
			return k.Level
		}
	}

	return 1
}

// total returns the levels of all the skills together.
func (b *skillBook) total() int {
	sum := 0
	for _, k := range *b {
		sum += k.Level
	}

	return sum
}

// use has the hero use skill id once, which may take it to the next level.
// Past SkillLevels, the skill not used for the longest loses one for it. It
// calls changed for each skill whose level changes.
func (b *skillBook) use(id SkillID, changed func(id SkillID, level int, up bool)) {
	k := KnownSkill{ID: id, Level: 1}
	if i := slices.IndexFunc(*b, func(k KnownSkill) bool { return k.ID == id }); i >= 0 {
		k = (*b)[i]
		*b = slices.Delete(*b, i, i+1)
	}
	if k.Level < MaxSkillLevel {
		need := practices[id]
		if need == nil {
			need = &sometimes
		}
		if k.uses++; k.uses >= need[k.Level-1] {
			k.Level, k.uses = k.Level+1, 0
			changed(id, k.Level, true)
		}
	}
	*b = append(*b, k)

	for b.total() > SkillLevels {
		// The first is never the one just used: that alone is not past the limit.
		old := &(*b)[0]
		old.Level, old.uses = old.Level-1, 0
		changed(old.ID, old.Level, false)
		if old.Level == 0 {
			*b = slices.Delete(*b, 0, 1)
		}
	}
}

// SkillLevel returns how good hero i is at skill id, whether what they wear
// gives it now or not.
func (r *Run) SkillLevel(i int, id SkillID) int { return r.skills[i].level(id) }

// Abilities returns what hero i can do in a battle by what they wear, each
// ability at the level of its skill, their basic attack first. Bare fists are
// no skill, and have no level.
func (r *Run) Abilities(i int) []ability.ID {
	abilities := []ability.ID{(&party.Unit{AttackType: party.Melee, AttackStyle: party.Physical}).BasicAttack()}
	basic := false
	for _, id := range r.gear[i].Skills() {
		ab := SkillByID(id).Ability
		at := ability.AtLevel(ab, r.SkillLevel(i, id))
		plain := ability.ByID(ab)
		switch {
		case !plain.IsBasicAttack():
			abilities = append(abilities, at)
		case !basic:
			basic = true
			abilities[0] = at
		}
	}

	return abilities
}

// Practice is what a hero learns in one battle, by the things they went into it
// with. The run knows of it once the battle is won, see HeroOutcome.
type Practice struct {
	worn []SkillID
	book skillBook
	ups  int // how many times they have got better at a skill
}

// Practice returns the practice hero i begins a battle with.
func (r *Run) Practice(i int) *Practice {
	return &Practice{worn: r.gear[i].Skills(), book: slices.Clone(r.skills[i])}
}

// Use has the hero learn from the use of ability used, at any level, and
// returns how their skills have changed.
func (p *Practice) Use(used ability.ID) []SkillChange {
	n := p.wornFor(used)
	if n < 0 {
		return nil // fists
	}
	var changes []SkillChange
	p.book.use(p.worn[n], func(id SkillID, level int, up bool) {
		c := SkillChange{Skill: id, Level: level, Up: up}
		if up {
			p.ups++
		}
		// Of two weapons only the first is fought with.
		ab := SkillByID(id).Ability
		if n := p.wornFor(ab); n >= 0 && p.worn[n] == id {
			c.Ability = ability.AtLevel(ab, level)
		}
		changes = append(changes, c)
	})

	return changes
}

// wornFor returns which of the skills worn gives ability ab; -1 if none does.
func (p *Practice) wornFor(ab ability.ID) int {
	return slices.IndexFunc(p.worn, func(id SkillID) bool { return SkillByID(id).Ability == ab.Plain() })
}
