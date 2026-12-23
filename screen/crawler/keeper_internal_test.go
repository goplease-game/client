package crawler

import (
	"testing"

	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// The windows of those in the vaults fit the smallest game window with a full
// party and a full bag.
func TestKeepersWindowsFit(t *testing.T) {
	heroes := make([]Hero, 0, dungeon.PartySize)
	for range dungeon.PartySize {
		heroes = append(heroes, Hero{Unit: party.Unit{Name: "A hero with a long name", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius})
	}
	s := NewScreen(heroes, nil, func() int64 { return 1 })
	for range 2*gearBagColumns*wareRows + 1 {
		s.run.Stash(dungeon.ItemStiletto)
	}
	s.run.AddCoins(60)
	canvas := ebiten.NewImage(1000, 750)

	for name, open := range map[string]func(){"smith": s.smith, "teacher": s.teach} {
		open()
		if s.menu == nil || !s.paused {
			t.Fatalf("%s: no window", name)
		}
		s.menu.Draw(canvas)
		if w, h := s.menu.Container.PreferredSize(); w > 1000 || h > 750 {
			t.Errorf("%s: the window is %d by %d", name, w, h)
		}
		s.resume()
	}

	// Goods found in the dungeon are tinted, which needs the game running:
	// the shelves alone are checked, side by side as they stand.
	img := emptyCell()
	goods, bag := newShelf("For sale"), newShelf("Sell from the bag")
	for _, sh := range []*shelf{goods, bag} {
		sh.show(2*gearBagColumns*wareRows+1, func(int) priced { return priced{img: img, price: 1000} })
	}
	if w, h := row(gearGap*4, goods.box, bag.box).PreferredSize(); w > 900 || h > 450 {
		t.Errorf("the merchant's shelves are %d by %d", w, h)
	}
}

func TestKeepersAreDrawn(t *testing.T) {
	if len(keepers) != 5 {
		t.Fatalf("%d keepers", len(keepers))
	}
	for _, k := range keepers {
		if k.name == "" || len(k.lines) == 0 || asset.Image(k.portrait, talkPortrait) == nil {
			t.Errorf("%q has no looks or nothing to say", k.name)
		}
	}
}
