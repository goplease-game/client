package crawler

import (
	"testing"

	"github.com/goplease-game/game-server/ability"
)

// thingOf returns the n-th thing of kind that gives skill id.
func thingOf(t *testing.T, kind Kind, id SkillID, n int) ItemID {
	t.Helper()
	for seed := range uint32(5000) {
		it := ItemByID(loot{kind: kind, level: 3, seed: seed}.id())
		if len(it.Skills) == 1 && it.Skills[0] == id {
			if n--; n < 0 {
				return it.ID
			}
		}
	}
	t.Fatalf("no %s", id)

	return ""
}

func TestEgoClash(t *testing.T) {
	heal := SkillID(ability.AdventureHeal)
	r := NewRun(1, 3)
	for i := range r.gear {
		r.SetPersonality(i, Personalities[0])
		r.gear[i].Equip(ItemGladius)
	}
	r.gear[0].Equip(thingOf(t, KindGloves, heal, 0))
	uses := func() int { // it takes to learn it
		var book skillBook
		for n := 1; n <= 20; n++ {
			p := r.Practice(0) // a battle for each
			p.book = book
			if len(p.Use(ability.AdventureHeal)) > 0 {
				return n
			}
			book = p.book
		}

		return 0
	}
	need := uses()

	for _, c := range []struct{ others, uses int }{{0, need}, {1, 2 * need}, {2, 0}} {
		if c.others > 0 {
			r.gear[c.others].Equip(thingOf(t, KindGloves, heal, c.others))
		}
		if got := r.ExtraCooldown(0); got[ability.AdventureHeal] != c.others || len(got) != min(c.others, 1) {
			t.Errorf("%d others have it: longer by %v", c.others, got)
		}
		if got := uses(); got != c.uses {
			t.Errorf("%d others have it: learnt in %d uses, want %d", c.others, got, c.uses)
		}
	}

	r.stats[2].HP = 0
	if got := r.Rivals(0, heal); len(got) != 1 || got[0] != 1 {
		t.Errorf("with one fallen, %v have it", got)
	}
}

// What a party has the skill of already is found less often, but found.
func TestSkillsThePartyHasAreRarer(t *testing.T) {
	heal := SkillID(ability.AdventureHeal)
	found := func(r *Run) int {
		n := 0
		for seed := range uint32(4000) {
			id := r.fresh(loot{kind: KindGloves, level: 3, seed: seed}.id())
			it := ItemByID(id)
			if it.Kind != KindGloves || it.Level != 3 || id != r.fresh(loot{kind: KindGloves, level: 3, seed: seed}.id()) {
				t.Fatalf("made anew it is %+v", it)
			}
			if len(it.Skills) > 0 && it.Skills[0] == heal {
				n++
			}
		}

		return n
	}
	r := NewRun(1, 2)
	none := found(r)
	r.bag = append(r.bag, thingOf(t, KindGloves, heal, 0)) // in the bag counts, too
	one := found(r)
	r.gear[0].Equip(thingOf(t, KindGloves, heal, 1))
	two := found(r)
	if one*3 > none || two*2 > one || two == 0 {
		t.Errorf("found %d times with none, %d with one, %d with two", none, one, two)
	}
}

func TestImprovedThingStaysImproved(t *testing.T) {
	heal := SkillID(ability.AdventureHeal)
	r := NewRun(1, 1)
	r.gear[0].Equip(thingOf(t, KindGloves, heal, 0))
	id, _ := betterOf(thingOf(t, KindGloves, heal, 1))
	if it := ItemByID(r.fresh(id)); it.Improved != 1 {
		t.Errorf("made anew it is %+v", it)
	}
}

// Nobody puts on by themselves what another has the skill of.
func TestFoundThingOfAnothersSkillGoesToTheBag(t *testing.T) {
	heal := SkillID(ability.AdventureHeal)
	r := NewRun(1, 2)
	first, second := thingOf(t, KindGloves, heal, 0), thingOf(t, KindGloves, heal, 1)
	r.find(first, second)
	if r.gear[0].In(SlotHands) != first || r.gear[1].In(SlotHands) != "" || len(r.bag) != 1 {
		t.Errorf("they wear %q and %q", r.gear[0].In(SlotHands), r.gear[1].In(SlotHands))
	}
	if r.Better(1, second) != (ItemByID(second).HP+ItemByID(second).ATK > 0) {
		t.Error("its skill counts for the better")
	}
}
