package crawler

import (
	"fmt"
	"image"
	"slices"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestSkillsAreDraggedIntoOrder(t *testing.T) {
	s := NewScreen([]Hero{{
		Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius,
		Personality: dungeon.Personalities[0],
	}}, nil, func() int64 { return 3 })
	s.run.Gear(0).Unequip(dungeon.SlotConsumable) // tinted, which needs the game running
	s.Resize(1000, 750)
	s.openGear(0)
	g := s.gear
	canvas := ebiten.NewImage(1000, 750)
	s.menu.Draw(canvas)
	at := func(bar, n int) image.Point {
		r := g.bars[bar].cards.Children()[n].GetWidget().Rect
		return r.Min.Add(r.Size().Div(2))
	}

	// One card has nowhere to go.
	g.dragSkill(at(0, 0), true, true)
	g.dragSkill(at(0, 0).Add(image.Pt(80, 0)), false, true)
	if g.drag.held {
		t.Fatal("the only skill is dragged")
	}
	g.dragSkill(image.Point{}, false, false)

	giveSkills(t, s, 2)
	g.renderSkills()
	s.menu.Draw(canvas)
	was := s.run.Abilities(0)
	want := func(what string, order ...int) {
		t.Helper()
		ids := make([]ability.ID, 0, len(order))
		for _, n := range order {
			ids = append(ids, was[n])
		}
		if got := s.run.Abilities(0); !slices.Equal(got, ids) {
			t.Fatalf("%s the skills are %v, want %v", what, got, ids)
		}
	}
	first, last := at(0, 0), at(0, 2)
	g.dragSkill(first, true, true)
	g.dragSkill(first.Add(image.Pt(3, 0)), false, true)
	if g.drag.moved {
		t.Error("a click drags")
	}
	g.dragSkill(at(0, 1), false, true)
	want("one place on", 1, 0, 2, 3)
	s.menu.Draw(canvas)
	g.drawDrag(canvas)
	g.dragSkill(last.Add(image.Pt(500, -300)), false, true)
	want("past the end", 1, 2, 0, 3)
	s.menu.Draw(canvas)
	g.drawDrag(canvas)
	g.dragSkill(last, false, false)
	if g.drag.held || g.drag.moved {
		t.Error("the card is not let go of")
	}
	if at(0, 0) != first || at(0, 2) != last {
		t.Error("the cards are not where they were")
	}
	g.dragSkill(last, true, true)
	g.next()
	g.dragSkill(first, false, true)
	want("dragged into another hero's", 1, 2, 0, 3)
}

// giveSkills has the first hero wear n things that give a skill to use each.
func giveSkills(t *testing.T, s *Screen, n int) {
	t.Helper()
	for _, kind := range []dungeon.Kind{dungeon.KindHelmet, dungeon.KindArmor, dungeon.KindPants, dungeon.KindGloves} {
		for seed := range 3000 {
			it := dungeon.ItemByID(dungeon.ItemID(fmt.Sprintf("loot:%d:5:%d", kind, seed)))
			had := len(s.run.Abilities(0))
			if had == n+2 {
				return
			}
			if len(it.Skills) != 1 || ability.ByID(dungeon.SkillByID(it.Skills[0]).Ability).IsPassive ||
				slices.ContainsFunc(s.run.Abilities(0), func(id ability.ID) bool {
					return id.Plain() == dungeon.SkillByID(it.Skills[0]).Ability
				}) {
				continue
			}
			it.Tint = "" // a picture cannot be tinted out of a running game
			s.run.Gear(0).Equip(it.ID)
			break
		}
	}
	if got := len(s.run.Abilities(0)); got != n+2 {
		t.Fatalf("the hero has %d skills", got)
	}
}
