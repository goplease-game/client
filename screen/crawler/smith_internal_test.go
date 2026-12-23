package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
)

// A thing worn or from the bag goes on the anvil and is improved there.
func TestSmithImprovesWhatLiesOnTheAnvil(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
		func() int64 { return 1 })
	s.run.Stash(dungeon.ItemHealingPotion) // not to be improved, so not shown
	s.run.Stash(dungeon.ItemStiletto)
	s.run.AddCoins(250)
	v := s.newSmithView()

	if got := v.things(); len(got) != 1 || v.idOf(got[0]) != dungeon.ItemGladius {
		t.Fatalf("Bas has %v to improve", got)
	}
	v.put(&v.things()[0])
	v.improve()
	if got := s.run.Gear(0).In(dungeon.SlotMainHand); got != dungeon.ItemGladius+"+1" || v.idOf(*v.on) != got {
		t.Fatalf("Bas holds %q, %q is on the anvil", got, v.idOf(*v.on))
	}

	v.show(fromBag)
	if v.on == nil || len(v.things()) != 1 {
		t.Fatal("looking in the bag takes the thing off the anvil, or shows the potion")
	}
	v.put(&v.things()[0])
	v.improve()
	v.improve() // 200 coins spent, the rest is too few
	v.improve()
	if got := s.run.Bag()[1]; got != dungeon.ItemStiletto+"+2" || s.run.Coins() != 50 {
		t.Fatalf("the bag has %q, %d coins left", got, s.run.Coins())
	}
	v.put(nil)
	if v.on != nil {
		t.Fatal("the thing is not taken off")
	}
}
