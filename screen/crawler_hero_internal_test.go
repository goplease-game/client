package screen

import (
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
)

func TestPresetHeroesSetOut(t *testing.T) {
	for _, u := range adventurePresets() {
		if pp := heroProblems(&u); len(pp) > 0 {
			t.Errorf("%s cannot set out: %v", u.Name, pp)
		}
		if len(u.Abilities) > 0 {
			t.Errorf("%s sets out with abilities", u.Name)
		}
	}
}

func TestOwnHeroProblems(t *testing.T) {
	own := party.Unit{
		Portrait: "bas", AttackType: party.Melee, AttackStyle: party.Physical,
		HP: party.BaseHP, ATK: party.BaseATK, MP: party.BaseMP,
	}
	if len(heroProblems(&own)) == 0 {
		t.Error("a hero with no name sets out")
	}

	own.Name = "Rook"
	if pp := heroProblems(&own); len(pp) > 0 {
		t.Errorf("a balanced hero cannot set out: %v", pp)
	}

	own.ATK++
	if len(heroProblems(&own)) == 0 {
		t.Error("a hero over budget sets out")
	}
}

func TestPresetWeaponsSuitHowTheyFight(t *testing.T) {
	// The arena's heroes say how each fights; their weapon should agree.
	for _, u := range party.Default().Units {
		it := dungeon.ItemByID(presetWeapon(&u))
		if it == nil || it.Kind != dungeon.KindWeapon {
			t.Fatalf("%s sets out with no weapon", u.Name)
		}
		if it.Ranged != (u.AttackType == party.Ranged) || it.Magic != (u.AttackStyle == party.Magic) {
			t.Errorf("%s fights %s %s but holds a %s", u.Name, u.AttackType, u.AttackStyle, it.Name)
		}
	}
}

func TestPresetsShareOneBudget(t *testing.T) {
	for _, u := range adventurePresets() {
		if w := u.Weight(); w != 0 {
			t.Errorf("%s is %d point(s) off the budget", u.Name, w)
		}
		if u.AttackType != party.Melee {
			t.Errorf("%s keeps the arena's ranged cost", u.Name)
		}
	}
}

func TestOwnWeaponCostsNoStats(t *testing.T) {
	s := &HeroPickScreen{own: party.Unit{
		Name: "Rook", Portrait: "bas", AttackType: party.Melee, AttackStyle: party.Physical,
		HP: party.BaseHP, ATK: party.BaseATK, MP: party.BaseMP,
	}}
	s.weapon = column(0)
	for _, id := range dungeon.BaseWeapons {
		s.setWeapon(id)
		if pp := heroProblems(&s.own); len(pp) > 0 {
			t.Errorf("with a %s the hero cannot set out: %v", id, pp)
		}
	}
}

func TestOwnFormPortraitFitsInputs(t *testing.T) {
	s := &HeroPickScreen{ownWeapon: dungeon.ItemGladius, own: party.Unit{
		Portrait: "bas", AttackType: party.Melee, AttackStyle: party.Physical,
		HP: party.BaseHP, ATK: party.BaseATK, MP: party.BaseMP,
	}}
	form := s.ownForm()
	form.PreferredSize()
	if s.portraitSize <= 0 || s.portraitSize >= heroPickPortraitL {
		t.Errorf("own's portrait is %d pixels, not a little smaller than a preset's", s.portraitSize)
	}
}

func TestOwnFormAsWideAsPresets(t *testing.T) {
	s := &HeroPickScreen{ownWeapon: dungeon.ItemGladius, own: party.Unit{
		Portrait: "bas", AttackType: party.Melee, AttackStyle: party.Physical,
		HP: party.BaseHP, ATK: party.BaseATK, MP: party.BaseMP,
	}}
	ow, _ := s.ownForm().PreferredSize()
	for _, u := range adventurePresets() {
		if pw, _ := presetDetails(&u, presetWeapon(&u)).PreferredSize(); pw != ow {
			t.Errorf("%s's details are %d pixels wide, own's form %d: the panel jumps", u.Name, pw, ow)
		}
	}
	for _, c := range []*widget.Container{s.stats, s.weapon} {
		if w, _ := c.PreferredSize(); w > heroPickDetailsW {
			t.Errorf("a part of own's form is %d pixels wide, over its column's %d", w, heroPickDetailsW)
		}
	}
}
