package crawler

import (
	"testing"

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
		s.run.Update(tick)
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
	winBattle(t, s, used)

	if _, at := s.heroUnit(0); ability.ByID(at[0]).Level != 2 {
		t.Fatalf("the hero can %v", at)
	}

	s.run.Gear(0).Unequip(dungeon.SlotMainHand)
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
