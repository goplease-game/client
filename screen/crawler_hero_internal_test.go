package screen

import (
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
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
	for c, most := range map[*widget.Container]int{s.stats: heroPickBesideW, s.weapon: heroPickHowW} {
		if w, _ := c.PreferredSize(); w > most {
			t.Errorf("a part of own's form is %d pixels wide, over the %d it has", w, most)
		}
	}
}

// The story is kept when the player looks at another hero and comes back, and the
// field takes the typing in turn with the name.
func TestOwnStory(t *testing.T) {
	s := NewHeroPickScreen(nil, &MainScreen{})
	s.own.Description = "One line.\nAnd another."
	s.choose(0)
	s.choose(len(s.presets))
	form, _ := s.details.Children()[0].(*widget.Container)
	story, ok := form.Children()[2].(*ui.FocusTextBox)
	if !ok || story.Text() != s.own.Description {
		t.Fatal("the story is not in the form")
	}
	if story.IsFocused() {
		t.Error("the story takes the typing from the start")
	}
	if w, _ := story.PreferredSize(); w != heroPickDetailsW {
		t.Errorf("the story is %d pixels wide", w)
	}
}

func TestRandomPortraitIsNobodyElses(t *testing.T) {
	presets := adventurePresets()
	taken := map[string]bool{}
	for _, u := range presets {
		taken[u.Portrait] = true
	}
	for _, f := range dungeon.Foes {
		taken[f.Portrait] = true
	}
	met := map[string]bool{}
	for range 200 {
		key := randomPortrait(presets)
		if key == "" || taken[key] {
			t.Fatalf("own's portrait is %q", key)
		}
		met[key] = true
	}
	if len(met) < 5 {
		t.Errorf("only %d portraits in 200 picks", len(met))
	}
}
func TestHeroesSetOutWithTheirPersonality(t *testing.T) {
	s := NewHeroPickScreen(nil, &MainScreen{})
	seen := map[dungeon.SkillID]bool{}
	for i := range s.presets {
		s.choose(i)
		id := s.heroPersonality()
		if id == "" || seen[id] {
			t.Errorf("%s has personality %q", s.presets[i].Name, id)
		}
		seen[id] = true
	}
	for _, h := range s.otherHeroes() {
		if h.Personality == "" {
			t.Errorf("%s is met with no personality", h.Name)
		}
	}

	s.choose(len(s.presets))
	for _, id := range dungeon.Personalities {
		s.ownPersonality = id
		s.renderPersonality()
		if s.heroPersonality() != id {
			t.Errorf("own hero does not get %s", id)
		}
		if w, _ := s.trait.PreferredSize(); w > heroPickDetailsW {
			t.Errorf("%s makes the choice %d pixels wide", id, w)
		}
		if _, h := s.details.Children()[0].PreferredSize(); h > s.details.GetWidget().MinHeight {
			t.Errorf("%s makes the panel jump", id)
		}
	}
}
