package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
)

// The gear window and the notes hold up with more things than fit in sight.
func TestGearWindowWithAFullBag(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
		func() int64 { return 1 })
	for range gearBagColumns*gearBagRows + 3 {
		s.run.Stash(dungeon.ItemGladius)
	}
	// The potion is tinted, which needs the game running.
	s.run.Gear(0).Unequip(dungeon.SlotConsumable)
	s.openGear(0)
	if got := len(s.gear.bag.cells.Children()); got != gearBagColumns*(gearBagRows+1) {
		t.Fatalf("the bag shows %d cells", got)
	}
	s.gear.render()
}

func TestGearGoesRoundTheHeroes(t *testing.T) {
	hero := Hero{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}
	s := NewScreen([]Hero{hero, hero, hero}, nil, func() int64 { return 1 })
	for i := range s.run.Heroes() {
		// The potion is tinted, which needs the game running.
		s.run.Gear(i).Unequip(dungeon.SlotConsumable)
	}
	s.openGear(0)
	for _, want := range []int{1, 2, 0, 1} {
		if s.gear.next(); s.gear.hero != want {
			t.Fatalf("hero %d is shown, want %d", s.gear.hero, want)
		}
	}
}
