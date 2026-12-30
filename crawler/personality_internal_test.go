package crawler

import (
	"slices"
	"testing"

	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

func TestPersonalitiesAreAllThePassives(t *testing.T) {
	for _, sk := range allSkills {
		passive := ability.ByID(sk.Ability).IsPassive
		if passive != slices.Contains(Personalities, sk.ID) {
			t.Errorf("%s is passive: %v, and is not listed so", sk.ID, passive)
		}
		if passive && len(sk.Items) > 0 {
			t.Errorf("%s comes with things", sk.ID)
		}
	}
	for _, id := range Personalities {
		if SkillByID(id) == nil {
			t.Errorf("no such skill as %s", id)
		}
	}
}

func TestArenaHeroesHaveTheirPersonalities(t *testing.T) {
	seen := map[SkillID]bool{}
	for _, u := range party.Default().Units {
		id := PersonalityOf(u.Abilities[party.Passive])
		if id == "" || seen[id] {
			t.Errorf("%s has personality %q", u.Name, id)
		}
		seen[id] = true
	}
	if PersonalityOf(ability.Heal) != "" || PersonalityOf("") != "" {
		t.Error("what is no passive makes a personality")
	}
}

func TestPersonalityGoesToBattleAndGrows(t *testing.T) {
	const frenzy = SkillID(ability.AdventureFrenzy)
	r := NewRun(1, 1)
	r.SetPersonality(0, SkillID(ability.AdventureHeal))
	if r.Personality(0) != "" {
		t.Fatal("healing is a personality")
	}
	r.SetPersonality(0, SkillID(ability.AdventureBodyguard))
	r.SetPersonality(0, frenzy)
	r.Give(0, ItemGladius)
	if at := r.Abilities(0); len(at) != 2 || at[1] != ability.AtLevel(ability.AdventureFrenzy, 1) {
		t.Fatalf("the hero can %v", at)
	}

	p := r.Practice(0)
	got := make([]SkillChange, 0, 1)
	for range practices[frenzy][0] {
		got = append(got, p.Use(ability.AdventureFrenzy)...)
	}
	if len(got) != 1 || got[0].Ability != ability.AtLevel(ability.AdventureFrenzy, 2) {
		t.Fatalf("the changes are %+v", got)
	}
	r.skills[0] = p.book
	if r.Personality(0) != frenzy || r.SkillLevel(0, frenzy) != 2 {
		t.Fatalf("the hero is %+v", r.skills[0])
	}
}

// Other skills are forgotten for new ones, but nobody forgets who they are; nor
// does it take levels from the others.
func TestPersonalityIsNeverForgotten(t *testing.T) {
	const will = SkillID(ability.AdventureUndyingWill)
	b := skillBook{
		{ID: will, Level: 5, innate: true},
		{ID: heal, Level: 1}, {ID: SkillStab, Level: 10}, {ID: SkillCleave, Level: 10},
		{ID: SkillBoltShot, Level: 10}, {ID: SkillMagicBolt, Level: 9},
	}
	if b.total() != SkillLevels {
		t.Fatalf("%d levels in all", b.total())
	}
	b.use(cleanse, 0, ignore)
	if b.level(will) != 5 || slices.ContainsFunc(b, func(k KnownSkill) bool { return k.ID == heal }) {
		t.Fatalf("the skills are %+v", b)
	}
}

// Who stays behind and comes back is who they were.
func TestPersonalityStaysWithTheHero(t *testing.T) {
	r := NewRun(1, 2)
	r.SetPersonality(0, SkillID(ability.AdventureFrenzy))
	r.SetPersonality(1, SkillID(ability.AdventureBodyguard))
	r.Strangers, r.hasStranger = 1, true
	left, ok := r.Swap(1, func() (int, bool) { return r.Join(ItemGladius, Stats{HP: 5, MaxHP: 5, ATK: 1, MP: 3}) })
	if !ok || r.Personality(0) != SkillID(ability.AdventureFrenzy) || r.Personality(1) != "" {
		t.Fatalf("the heroes are %q and %q", r.Personality(0), r.Personality(1))
	}
	if i, ok := r.Rejoin(left); !ok || r.Personality(i) != SkillID(ability.AdventureBodyguard) {
		t.Fatal("the hero comes back as someone else")
	}
}
