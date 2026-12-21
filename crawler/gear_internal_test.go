package crawler

import (
	"slices"
	"testing"

	"github.com/goplease-game/game-server/party"
)

func TestEveryItemHasItsPicturesAndSkills(t *testing.T) {
	for _, id := range BaseWeapons {
		it := ItemByID(id)
		if it == nil || it.Icon == "" || it.Name == "" || len(it.slots()) == 0 {
			t.Fatalf("%s is not a whole item", id)
		}
		for _, sk := range it.Skills {
			if SkillByID(sk) == nil {
				t.Fatalf("%s gives %s, which is no skill", id, sk)
			}
		}
	}
}

func TestOneHandedWeaponsFillBothHands(t *testing.T) {
	var e Equipment
	e.Equip(ItemGladius)
	off, _ := e.Equip(ItemStiletto)
	if e.In(SlotMainHand) != ItemGladius || e.In(SlotOffHand) != ItemStiletto || len(off) != 0 {
		t.Fatalf("hands hold %q and %q", e.In(SlotMainHand), e.In(SlotOffHand))
	}

	// With both hands full, a third weapon takes the main hand's place.
	off, _ = e.Equip(ItemCrystalWand)
	if e.In(SlotMainHand) != ItemCrystalWand || !slices.Equal(off, []ItemID{ItemGladius}) {
		t.Fatalf("main hand holds %q, took off %v", e.In(SlotMainHand), off)
	}
}

func TestTwoHandedWeaponTakesBothHands(t *testing.T) {
	var e Equipment
	e.Equip(ItemGladius)
	e.Equip(ItemStiletto)
	off, _ := e.Equip(ItemBattleAxe)
	if e.In(SlotMainHand) != ItemBattleAxe || e.In(SlotOffHand) != "" || len(off) != 2 {
		t.Fatalf("the axe left %q in the off hand, took off %v", e.In(SlotOffHand), off)
	}
	if e.HeldBy(SlotOffHand) != ItemBattleAxe {
		t.Fatal("the off hand is not held by the axe")
	}

	// Something put in the off hand takes the two-handed weapon off.
	off, ok := e.EquipIn(ItemStiletto, SlotOffHand)
	if !ok || e.In(SlotMainHand) != "" || e.In(SlotOffHand) != ItemStiletto || !slices.Equal(off, []ItemID{ItemBattleAxe}) {
		t.Fatalf("main %q, off %q, took off %v", e.In(SlotMainHand), e.In(SlotOffHand), off)
	}

	if _, ok := e.EquipIn(ItemLongbow, SlotOffHand); ok {
		t.Fatal("a two-handed bow went in the off hand")
	}
}

func TestSkillsComeFromGear(t *testing.T) {
	var e Equipment
	if len(e.Skills()) != 0 {
		t.Fatal("a hero with nothing on has skills")
	}
	e.Equip(ItemGladius)
	e.Equip(ItemGladius)
	if !slices.Equal(e.Skills(), []SkillID{SkillSwordStrike}) {
		t.Fatalf("two swords give %v", e.Skills())
	}
	e.Unequip(SlotOffHand)
	e.Equip(ItemCrystalWand)
	if !slices.Equal(e.Skills(), []SkillID{SkillSwordStrike, SkillMagicBolt}) {
		t.Fatalf("a sword and a wand give %v", e.Skills())
	}
}

func TestBagAndGear(t *testing.T) {
	r := NewRun(1, 1)
	r.Give(0, ItemGladius)
	r.Stash(ItemBattleAxe)
	r.Stash(ItemStiletto)

	// The axe takes the sword's place in the bag.
	if !r.WearAny(0, 0) {
		t.Fatal("cannot put the axe on")
	}
	if r.Gear(0).In(SlotMainHand) != ItemBattleAxe || !slices.Equal(r.Bag(), []ItemID{ItemGladius, ItemStiletto}) {
		t.Fatalf("wears %q, bag %v", r.Gear(0).In(SlotMainHand), r.Bag())
	}

	if !r.TakeOff(0, SlotMainHand) || r.TakeOff(0, SlotMainHand) {
		t.Fatal("taking off the axe twice")
	}
	if len(r.Bag()) != 3 || len(r.Gear(0).Skills()) != 0 {
		t.Fatalf("bag %v, skills %v", r.Bag(), r.Gear(0).Skills())
	}

	// Gear stays on down the stairs.
	r.Give(0, ItemCrossbow)
	walkToExit(t, r)
	if r.Gear(0).In(SlotMainHand) != ItemCrossbow || len(r.Bag()) != 3 {
		t.Fatal("the party lost its things on the stairs")
	}
}

func TestGearMakesTheArenaAttack(t *testing.T) {
	for _, tc := range []struct {
		item  ItemID
		at    party.AttackType
		style party.AttackStyle
	}{
		{"", party.Melee, party.Physical},
		{ItemGladius, party.Melee, party.Physical},
		{ItemCrossbow, party.Ranged, party.Physical},
		{ItemCrystalWand, party.Ranged, party.Magic},
	} {
		var e Equipment
		if tc.item != "" {
			e.Equip(tc.item)
		}
		at, style, abilities := e.Fighting()
		if at != tc.at || style != tc.style || len(abilities) != 0 {
			t.Errorf("%q fights %s %s with %v, want %s %s", tc.item, at, style, abilities, tc.at, tc.style)
		}
	}
}

func TestWeaponsAddTheirATK(t *testing.T) {
	var e Equipment
	if e.ATK() != 0 {
		t.Fatal("bare hands add ATK")
	}
	e.Equip(ItemBattleAxe)
	if e.ATK() != 2 { //nolint:mnd
		t.Fatalf("a battle axe, held in both hands, adds %d ATK, want 2", e.ATK())
	}
	e.Equip(ItemLongbow)
	if e.ATK() != 1 {
		t.Fatalf("a longbow adds %d ATK, want 1", e.ATK())
	}
}
