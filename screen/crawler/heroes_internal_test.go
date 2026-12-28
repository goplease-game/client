package crawler

import (
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// The heroes' cards stay where they are when the gear window opens, and that
// of the hero shown reaches into the window.
func TestHeroCardIsATabOfTheGearWindow(t *testing.T) {
	party3 := make([]Hero, 0, dungeon.PartySize)
	for _, name := range []string{"Bas", "Fletch", "A hero with a name far too long for a card"} {
		party3 = append(party3, Hero{Unit: party.Unit{Name: name, HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius})
	}
	s := NewScreen(party3, nil, func() int64 { return 1 })
	for i := range party3 {
		// The potion is tinted, which needs the game running.
		s.run.Gear(i).Unequip(dungeon.SlotConsumable)
	}
	canvas := ebiten.NewImage(1000, 750) // the smallest the game gets
	s.Resize(1000, 750)
	s.updateCards()
	s.hud.Draw(canvas) // lays it out

	cards := s.cardsBox.Children()
	if len(cards) != len(party3) {
		t.Fatalf("%d cards for %d heroes", len(cards), len(party3))
	}
	for i, c := range cards {
		r := c.GetWidget().Rect
		if r.Min.X != hudPadding || r.Min.Y != cardsTop+i*(cardH+cardGap) || r.Dx() != cardW || r.Dy() != cardH {
			t.Errorf("card %d is at %v", i, r)
		}
	}

	s.openGear(1)
	s.menu.Draw(canvas)
	for i, c := range s.gear.tabs.Children() {
		want := cards[i].GetWidget().Rect
		if i == 1 {
			want.Max.X += ui.PanelBorder
		}
		if got := c.GetWidget().Rect; got != want {
			t.Errorf("with the gear open card %d is at %v, want %v", i, got, want)
		}
	}
	if doll := s.gear.doll.GetWidget().Rect; doll.Min.X <= gearX || doll.Min.Y <= cardsTop || doll.Min.Y > cardsTop+cardH {
		t.Errorf("the hero's things are at %v", doll)
	}
	// The window's shadow, 20 wide, may fall off the screen, its frame not.
	window, _ := s.menu.Container.Children()[0].(*widget.Container)
	frame := window.Children()[0].GetWidget().Rect
	if frame.Min.X != gearX-25 || !frame.Inset(20).In(canvas.Bounds()) {
		t.Errorf("the window is at %v", frame)
	}
}
