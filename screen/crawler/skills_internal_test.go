package crawler

import (
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// winBattle has the party win the battle it walks into, hero 0 using used.
func winBattle(t *testing.T, s *Screen, used []ability.ID) {
	t.Helper()
	foe := s.run.Packs()[0].Enemies[0].Cell
	way := dungeon.FindPath(s.run.Hero(0), foe, s.run.Level.IsFloor)
	for range 100000 {
		if s.run.Fighting() {
			break
		}
		if !s.run.Walking() {
			for i := len(way) - 1; i >= 0 && !s.run.WalkTo(way[i]); i-- {
				continue
			}
		}
		s.run.Tick()
	}
	b, ok := s.run.Battlefield()
	if !ok {
		t.Fatal("no battle")
	}
	p := s.run.Practice(0)
	for _, id := range used {
		p.Use(id)
	}
	s.run.EndBattle(true, []dungeon.HeroOutcome{{HP: 5, Cell: b.Heroes[0], Practice: p}})
}

// The player is not told of a skill the hero remembers without the thing that
// gives it.
func TestGearWindowHidesWhatIsRemembered(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
		func() int64 { return 3 })
	s.run.Gear(0).Unequip(dungeon.SlotConsumable) // tinted, which needs the game running
	used := make([]ability.ID, 4)
	for i := range used {
		used[i] = ability.AtLevel(ability.BasicMeleeAttack, 1)
	}
	winBattle(t, s, used) // a battle teaches only half of it
	winBattle(t, s, used)

	if at := s.run.Abilities(0); ability.ByID(at[0]).Level != 2 {
		t.Fatalf("the hero can %v", at)
	}

	// What the foes have left may be tinted as well.
	for _, sl := range dungeon.Slots {
		s.run.Gear(0).Unequip(sl)
	}
	for s.run.SellThing(0) {
		continue
	}
	s.Resize(1000, 750)
	s.openGear(0)
	if n := len(s.gear.skills.Children()); n != 2 {
		t.Fatalf("%d parts of the skills, want the title and the bar", n)
	}
	s.menu.Draw(ebiten.NewImage(1000, 750))
	if r := s.gear.skills.GetWidget().Rect; r.Max.Y > 750-40 || r.Max.X > 1000-20 {
		t.Errorf("the skills are at %v", r)
	}
}

// The personality works by itself: it stands apart, at the right edge of the window.
func TestPersonalityStandsAtTheRight(t *testing.T) {
	s := NewScreen([]Hero{{
		Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius,
		Personality: dungeon.Personalities[0],
	}}, nil, func() int64 { return 3 })
	s.run.Gear(0).Unequip(dungeon.SlotConsumable) // tinted, which needs the game running
	s.Resize(1000, 750)
	s.openGear(0)
	s.menu.Draw(ebiten.NewImage(1000, 750))

	bars, _ := s.gear.skills.Children()[1].(*widget.Container)
	if len(bars.Children()) != 2 {
		t.Fatalf("%d bars of skills", len(bars.Children()))
	}
	all, trait := s.gear.skills.GetWidget().Rect, bars.Children()[1].GetWidget().Rect
	if trait.Max.X != all.Max.X || trait.Dx() > 100 || all.Dx() < 500 {
		t.Errorf("the personality is at %v of %v", trait, all)
	}
}

// A right click on a skill takes off the thing that gives it; a left one does nothing, and
// the personality stays.
func TestRightClickOnASkillTakesTheThingOff(t *testing.T) {
	s := NewScreen([]Hero{{
		Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius,
		Personality: dungeon.Personalities[0],
	}}, nil, func() int64 { return 3 })
	s.run.Gear(0).Unequip(dungeon.SlotConsumable) // tinted, which needs the game running
	s.Resize(1000, 750)
	s.openGear(0)
	click := func(bar int, b ebiten.MouseButton) {
		s.menu.Draw(ebiten.NewImage(1000, 750))
		bars, _ := s.gear.skills.Children()[1].(*widget.Container)
		at, _ := bars.Children()[bar].(*widget.Container)
		if bar == 0 {
			at, _ = at.Children()[0].(*widget.Container) // the first of the bars is in a row
		}
		card := at.Children()[0].GetWidget()
		card.MouseButtonClickedEvent.Fire(&widget.WidgetMouseButtonClickedEventArgs{Widget: card, Button: b})
		event.ExecuteDeferred()
	}
	bag := len(s.run.Bag())
	click(1, ebiten.MouseButtonRight)
	click(0, ebiten.MouseButtonLeft)
	if s.run.Gear(0).In(dungeon.SlotMainHand) != dungeon.ItemGladius {
		t.Fatal("the sword is off")
	}
	click(0, ebiten.MouseButtonRight)
	if s.run.Gear(0).In(dungeon.SlotMainHand) != "" || len(s.run.Bag()) != bag+1 {
		t.Fatal("the sword is still in hand")
	}
	click(0, ebiten.MouseButtonRight) // the fists are left
	if len(s.run.Bag()) != bag+1 {
		t.Fatal("the fists are taken off")
	}
}
