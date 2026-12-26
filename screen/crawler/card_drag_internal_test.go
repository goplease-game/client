package crawler

import (
	"image"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestCardsAreDraggedIntoOrder(t *testing.T) {
	names := []string{"Bas", "Fletch", "Grit"}
	heroes := make([]Hero, len(names))
	for i, name := range names {
		heroes[i] = Hero{Unit: party.Unit{Name: name, HP: 20 + i, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}
	}
	s := NewScreen(heroes, nil, func() int64 { return 1 })
	canvas := ebiten.NewImage(1000, 750)
	s.Resize(1000, 750)
	order := func(want ...string) {
		t.Helper()
		s.updateCards()
		for i, c := range s.cardsShown {
			if c.name != want[i] || c.maxHP != s.run.Stats(i).MaxHP {
				t.Fatalf("the cards are %+v, want %v", s.cardsShown, want)
			}
		}
		// Whose HP is whose: Bas has the least, Grit the most.
		for i, h := range s.heroes {
			if h.Name != want[i] || s.run.Stats(i).HP != h.HP+s.run.Gear(i).HP() {
				t.Fatalf("hero %d is %s with %d HP", i, h.Name, s.run.Stats(i).HP)
			}
		}
	}

	at := cardRect(0).Min.Add(image.Pt(20, 20))
	s.dragCard(at, true, true)
	s.dragCard(at.Add(image.Pt(2, 2)), false, true)
	if !s.drag.held || s.drag.moved {
		t.Fatal("a click is taken for a drag")
	}
	// The others make way once the card is half way over them.
	s.dragCard(at.Add(image.Pt(0, cardH/2-2)), false, true)
	order("Bas", "Fletch", "Grit")
	s.dragCard(at.Add(image.Pt(0, cardH)), false, true)
	order("Fletch", "Bas", "Grit")
	// Far below the last card, and to the side, it goes last.
	s.dragCard(at.Add(image.Pt(500, 600)), false, true)
	order("Fletch", "Grit", "Bas")
	s.drawDrag(canvas)
	s.dragCard(at, false, true)
	order("Bas", "Fletch", "Grit")
	s.dragCard(at, false, false)
	if s.drag.held || s.drag.moved {
		t.Fatal("the card is not let go of")
	}

	// Pressed on the level, the button drags no card it passes.
	s.dragCard(image.Pt(600, 400), true, true)
	s.dragCard(at, false, true)
	if s.drag.held {
		t.Fatal("a card is taken with no press on it")
	}
	if len(s.party) != len(names) || s.party[0].Name != "Bas" {
		t.Fatal("those who set out are not as they were")
	}
}
