package crawler

import (
	"slices"
	"testing"

	"github.com/goplease-game/game-server/ability"
)

// dressed returns a run of one hero with a sword and three things with a skill each, and
// the personality, and how their abilities go.
func dressed(t *testing.T) (r *Run, names func() []ability.ID) {
	t.Helper()
	r = NewRun(1, 1)
	r.Give(0, ItemGladius)
	r.SetPersonality(0, Personalities[0])
	n := 0
	for _, kind := range []Kind{KindHelmet, KindArmor, KindPants, KindGloves, KindBoots} {
		if n == 3 {
			break
		}
		for seed := range uint32(3000) {
			it := ItemByID(loot{kind: kind, level: 5, seed: seed}.id())
			if len(it.Skills) != 1 {
				continue
			}
			ab := SkillByID(it.Skills[0]).Ability
			if ability.ByID(ab).IsPassive || slices.ContainsFunc(r.Abilities(0), func(id ability.ID) bool { return id.Plain() == ab }) {
				continue
			}
			r.gear[0].Equip(it.ID)
			n++
			break
		}
	}
	names = func() (ids []ability.ID) {
		for _, id := range r.Abilities(0) {
			ids = append(ids, id.Plain())
		}

		return ids
	}
	if len(names()) != 5 {
		t.Fatalf("the hero can do %v", names())
	}

	return r, names
}

func TestAbilitiesStandAsThePlayerPutThem(t *testing.T) {
	r, names := dressed(t)
	was := names()
	if !ability.ByID(was[0]).IsBasicAttack() || !ability.ByID(was[4]).IsPassive {
		t.Fatalf("at first they are %v", was)
	}
	for _, m := range [][3]int{{1, 0, 1}, {0, 0, 0}, {0, -1, 0}, {0, 0, 5}, {0, 3, 4}, {0, 4, 3}} {
		if r.MoveAbility(m[0], m[1], m[2]) {
			t.Errorf("ability %d of hero %d moves to %d", m[1], m[0], m[2])
		}
	}
	r.MoveAbility(0, 3, 0)
	r.MoveAbility(0, 1, 2)
	want := []ability.ID{was[3], was[1], was[0], was[2], was[4]}
	if got := names(); !slices.Equal(got, want) {
		t.Fatalf("they are %v, want %v", got, want)
	}

	// It is so after a save, and at another level of a skill.
	for i := range r.skills[0] {
		r.skills[0][i].Level = 3
	}
	if got := reload(t, r).Abilities(0); got[0].Plain() != want[0] || got[2].Plain() != want[2] {
		t.Errorf("read from a save they are %v, want %v", got, want)
	}

	// What is taken off comes back to its place, though the rest have moved meanwhile, and so
	// does the attack, be it with another weapon.
	it, in := r.GivenBy(0, want[1])
	r.gear[0].Unequip(in)
	if got := names(); !slices.Equal(got, []ability.ID{was[3], was[0], was[2], was[4]}) {
		t.Fatalf("without %s they are %v", it.Name, got)
	}
	r.MoveAbility(0, 0, 2)
	r.gear[0].Equip(it.ID)
	r.gear[0].Unequip(SlotMainHand)
	r.gear[0].Equip(ItemStiletto)
	want = []ability.ID{was[0], was[1], was[2], was[3], was[4]}
	got := names()
	if !ability.ByID(got[0]).IsBasicAttack() || !slices.Equal(got[1:], want[1:]) {
		t.Errorf("dressed again they are %v, want %v", got, want)
	}

	r.fighting = true
	if r.MoveAbility(0, 0, 1) {
		t.Error("the order changes in a battle")
	}
}
