package crawler

import (
	"testing"

	"github.com/goplease-game/game-server/ability"
)

const (
	heal    = SkillID(ability.AdventureHeal)
	cleanse = SkillID(ability.AdventurePurify)
)

func ignore(SkillID, int, bool) {}

// The user's example: with 10, 10, 5, 10, 4 and 1 known, the last going to 2
// takes a level from the one not used for the longest.
func TestLevelIsTakenFromTheSkillLeastUsed(t *testing.T) {
	b := skillBook{
		{ID: heal, Level: 4}, {ID: SkillStab, Level: 10}, {ID: SkillCleave, Level: 10},
		{ID: SkillBoltShot, Level: 5}, {ID: SkillMagicBolt, Level: 10}, {ID: cleanse, Level: 1},
	}
	var changes []SkillChange
	b.use(cleanse, 0, func(id SkillID, level int, up bool) {
		changes = append(changes, SkillChange{Skill: id, Level: level, Up: up})
	})
	if b.total() != SkillLevels || b.level(cleanse) != 2 || b.level(heal) != 3 {
		t.Fatalf("the skills are %+v", b)
	}
	if len(changes) != 2 || !changes[0].Up || changes[1] != (SkillChange{Skill: heal, Level: 3}) {
		t.Fatalf("the changes are %+v", changes)
	}

	// Used again, heal is not the next to lose a level: the stab is.
	b.use(heal, 0, ignore)
	for b.level(cleanse) == 2 {
		b.use(cleanse, 0, ignore)
	}
	if b.level(heal) != 3 || b.level(SkillStab) != 9 {
		t.Fatalf("the skills are %+v", b)
	}
}

func TestSkillGrowsToTheTopAndIsForgottenLast(t *testing.T) {
	var b skillBook
	uses := 0
	for b.level(SkillStab) < MaxSkillLevel {
		b.use(SkillStab, 0, ignore)
		uses++
	}
	if uses != 180 {
		t.Errorf("a weapon's skill takes %d uses to the top", uses)
	}
	b.use(SkillStab, 0, ignore)
	if b.level(SkillStab) != MaxSkillLevel {
		t.Fatal("past the top")
	}

	// A new skill past the limit pushes out one at the first level.
	b = skillBook{{ID: heal, Level: 1}, {ID: SkillStab, Level: 10}, {ID: SkillCleave, Level: 10},
		{ID: SkillBoltShot, Level: 10}, {ID: SkillMagicBolt, Level: 9}}
	b.use(cleanse, 0, ignore)
	if len(b) != 5 || b.total() > SkillLevels || b.level(heal) != 1 {
		t.Fatalf("the skills are %+v", b)
	}
}

// However long a battle is, it teaches so much, and it takes many to get to the top.
func TestBattleTeachesSoMuch(t *testing.T) {
	const vial = SkillID(ability.AdventureBottomlessVial)
	for id, want := range map[SkillID]int{
		heal: 45, SkillStab: 90, SkillID(ability.AdventureFortify): 63, SkillID(ability.AdventureBattleCry): 63, vial: 90,
	} {
		var book skillBook
		battles := 0
		for ; book.level(id) < MaxSkillLevel && battles < 200; battles++ {
			p := &Practice{worn: []SkillID{id}, book: book}
			for range 30 {
				p.Use(SkillByID(id).Ability)
			}
			book = p.book
		}
		if battles != want {
			t.Errorf("%s is at the top after %d battles, want %d", id, battles, want)
		}
	}
}

// A skill outlives the thing that gives it, and is as good as it was with
// another that does.
func TestSkillIsRememberedWithoutTheThing(t *testing.T) {
	r := NewRun(1, 1)
	r.Give(0, ItemGladius)
	r.skills[0] = skillBook{{ID: SkillSwordStrike, Level: 1, uses: 2}}
	p := r.Practice(0)
	strike := ability.BasicMeleeAttack
	uses := []ability.ID{ability.AtLevel(strike, 1), strike, ability.AdventureHeal, strike, strike}
	got := make([]SkillChange, 0, len(uses))
	for _, used := range uses {
		got = append(got, p.Use(used)...) // it has no heal
	}
	if len(got) != 1 || got[0].Ability != ability.AtLevel(strike, 2) || !got[0].Up {
		t.Fatalf("the changes are %+v", got)
	}
	if r.SkillLevel(0, SkillSwordStrike) != 1 {
		t.Fatal("the battle is not won yet")
	}
	r.skills[0] = p.book
	if at := r.Abilities(0); len(at) != 1 || at[0] != ability.AtLevel(ability.BasicMeleeAttack, 2) {
		t.Fatalf("the hero can %v", at)
	}

	r.Give(0, ItemStiletto)
	r.gear[0].Unequip(SlotOffHand)
	r.gear[0].Unequip(SlotMainHand)
	if at := r.Abilities(0); at[0] != ability.BasicMeleeAttack {
		t.Fatalf("fists are %v", at)
	}
	if r.SkillLevel(0, SkillSwordStrike) != 2 || r.skills[0].total() != 2 {
		t.Fatalf("the hero remembers %+v", r.skills[0])
	}
	r.Give(0, ItemGladius)
	if at := r.Abilities(0); at[0] != ability.AtLevel(strike, 2) {
		t.Fatal("the sword is forgotten")
	}
}

func TestEverySkillHasItsAbilityAtEachLevel(t *testing.T) {
	for _, sk := range allSkills {
		for n := 1; n <= MaxSkillLevel; n++ {
			if ab := ability.ByID(ability.AtLevel(sk.Ability, n)); ab.Level != n || ab.Name == "" {
				t.Errorf("%s has no level %d", sk.ID, n)
			}
		}
	}
	for id := range practices {
		if SkillByID(id) == nil {
			t.Errorf("no such skill as %s", id)
		}
	}
}

// A skill that loses a level is lost in the battle too, if the hero wears it.
func TestChangesSayWhatTheHeroCanDoNow(t *testing.T) {
	p := &Practice{worn: []SkillID{SkillSwordStrike, heal}, book: skillBook{
		{ID: heal, Level: 4}, {ID: cleanse, Level: 6}, {ID: SkillStab, Level: 10}, {ID: SkillCleave, Level: 10},
		{ID: SkillSwordStrike, Level: 10},
	}}
	p.book[4].Level, p.book[4].uses = 9, practices[SkillSwordStrike][8]-1
	p.book[1].Level = 7
	got := p.Use(ability.BasicMeleeAttack)
	if len(got) != 2 || got[0].Level != 10 || got[1].Ability != ability.AtLevel(ability.AdventureHeal, 3) ||
		got[1].Up {
		t.Fatalf("the changes are %+v", got)
	}

	p.book[0] = KnownSkill{ID: cleanse, Level: 1}
	p.book = append(p.book[:1:1], KnownSkill{ID: SkillStab, Level: 10}, KnownSkill{ID: SkillCleave, Level: 10},
		KnownSkill{ID: SkillBoltShot, Level: 10}, KnownSkill{ID: SkillSwordStrike, Level: 9})
	got = p.Use(ability.AdventureHeal)
	if len(got) != 1 || got[0].Ability != ability.Unknown || got[0].Up || got[0].Level != 0 {
		t.Fatalf("the changes are %+v", got)
	}
}

// Each ability but a hero's fists and personality is by a thing they wear.
func TestAbilitiesAreGivenByThings(t *testing.T) {
	r := NewRun(1, 1)
	r.gear[0] = Equipment{}
	fists := r.Abilities(0)[0]
	if it, _ := r.GivenBy(0, fists); it != nil {
		t.Errorf("%s gives the fists", it.Name)
	}
	r.gear[0].Equip(ItemGladius)
	if it, in := r.GivenBy(0, r.Abilities(0)[0]); it == nil || it.ID != ItemGladius || in != SlotMainHand {
		t.Errorf("the strike is given by %v in %v", it, in)
	}
	if it, _ := r.GivenBy(0, ability.AtLevel(ability.AdventureHeal, 2)); it != nil {
		t.Errorf("%s gives what the hero cannot do", it.Name)
	}
}
