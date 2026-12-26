package crawler

import (
	"slices"
	"testing"
)

// found returns a thing of kind for level depth that ok takes.
func found(t *testing.T, kind Kind, depth int, ok func(it *Item) bool) *Item {
	t.Helper()
	for seed := range uint32(3000) {
		if it := ItemByID(loot{kind: kind, level: depth, seed: seed}.id()); ok(it) {
			return it
		}
	}
	t.Fatalf("no such thing of kind %d", kind)

	return nil
}

func TestBetter(t *testing.T) {
	plain := func(it *Item) bool { return len(it.Skills) == 0 }
	skilled := func(it *Item) bool { return len(it.Skills) > 0 }
	whatever := func(*Item) bool { return true }
	weak, strong := found(t, KindBoots, 1, plain).ID, found(t, KindBoots, 20, plain).ID
	weakSkilled := found(t, KindBoots, 1, skilled).ID
	shield := found(t, KindShield, 1, whatever).ID
	sword := func(atk int) ItemID {
		return found(t, KindWeapon, 20, func(it *Item) bool { return it.Skills[0] == SkillSwordStrike && it.ATK >= atk }).ID
	}(8)
	axe := found(t, KindWeapon, 20, func(it *Item) bool { return it.TwoHanded && !it.Ranged }).ID

	for name, c := range map[string]struct {
		worn []ItemID
		id   ItemID
		want bool
	}{
		"a thing for an empty slot":        {nil, weak, true},
		"more HP":                          {[]ItemID{weak}, strong, true},
		"less HP":                          {[]ItemID{strong}, weak, false},
		"the same":                         {[]ItemID{weak}, weak, false},
		"improved":                         {[]ItemID{weak}, weak + "+1", true},
		"a skill besides":                  {[]ItemID{weak}, weakSkilled, true},
		"without the skill":                {[]ItemID{weakSkilled}, weak, false},
		"a stronger sword":                 {[]ItemID{ItemGladius, shield}, sword, true},
		"an axe for a sword":               {[]ItemID{ItemGladius}, axe, true},
		"a strong axe for a bow":           {[]ItemID{ItemLongbow}, axe, false},
		"a shield for a strong axe":        {[]ItemID{axe}, shield, false},
		"a plain axe for sword and shield": {[]ItemID{ItemGladius, shield}, ItemBattleAxe, false},
		"a potion for none":                {nil, ItemHealingPotion, true},
		"another potion":                   {[]ItemID{ItemHealingPotion}, ItemHealingPotion, false},
		"a key":                            {nil, ItemKey, false},
	} {
		r := NewRun(1, 1)
		r.gear[0] = Equipment{}
		for _, id := range c.worn {
			r.gear[0].Equip(id)
		}
		was := r.gear[0]
		if got := r.Better(0, c.id); got != c.want {
			t.Errorf("%s: better is %v", name, got)
		}
		if r.gear[0] != was {
			t.Errorf("%s: put on", name)
		}
	}
}

func TestBetterForAny(t *testing.T) {
	r := NewRun(1, 2)
	boots := found(t, KindBoots, 1, func(*Item) bool { return true }).ID
	r.gear[0], r.gear[1] = Equipment{}, Equipment{}
	r.gear[0].Equip(boots)
	if !r.BetterForAny(boots) {
		t.Error("the second hero has no boots, and these are not for them")
	}
	r.gear[1].Equip(boots)
	if r.BetterForAny(boots) {
		t.Error("the same boots are better than those they all wear")
	}
}

func TestWornFor(t *testing.T) {
	r := NewRun(1, 1)
	shield := found(t, KindShield, 1, func(*Item) bool { return true }).ID
	for _, c := range []struct {
		worn []ItemID
		id   ItemID
		want []ItemID
	}{
		{nil, ItemStiletto, nil},
		{[]ItemID{ItemGladius}, ItemStiletto, []ItemID{ItemGladius}}, // for the free hand
		{[]ItemID{ItemGladius, shield}, ItemStiletto, []ItemID{ItemGladius}},
		{[]ItemID{ItemGladius, shield}, ItemBattleAxe, []ItemID{ItemGladius, shield}},
		{[]ItemID{ItemBattleAxe}, shield, []ItemID{ItemBattleAxe}},
		{[]ItemID{ItemGladius}, ItemKey, nil},
	} {
		r.gear[0] = Equipment{}
		for _, id := range c.worn {
			r.gear[0].Equip(id)
		}
		if got := r.WornFor(0, c.id); !slices.Equal(got, c.want) {
			t.Errorf("%s with %v on is compared with %v, want %v", c.id, c.worn, got, c.want)
		}
	}
}
