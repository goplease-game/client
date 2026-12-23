package crawler

import (
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestChalkIsUsedFromTheScreen(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
		func() int64 { return 1 })
	canvas := ebiten.NewImage(1000, 750)
	s.Resize(1000, 750)
	if n := len(s.cardsBox.Children()); n != 1 {
		t.Fatalf("%d rows with nothing to show", n)
	}

	s.run.Stash(dungeon.ItemStiletto)
	s.run.Stash(dungeon.ItemChalk)
	s.updateCards()
	s.hud.Draw(canvas) // lays it out
	if n := len(s.cardsBox.Children()); n != 2 {
		t.Fatalf("%d rows, want the hero's and the things'", n)
	}
	tools, _ := s.cardsBox.Children()[1].(*widget.Container)
	r := tools.Children()[0].GetWidget().Rect
	if r.Min.X != hudPadding || r.Min.Y != cardsTop+cardH+cardGap || r.Dx() != toolCell || r.Dy() != toolCell {
		t.Errorf("the chalk is at %v", r)
	}
	if !s.overHUD(r.Min.X+1, r.Min.Y+1) || !s.overHUD(r.Min.X, r.Min.Y-cardGap-1) {
		t.Error("a click on the chalk or on the card sends the hero")
	}
	if s.overHUD(r.Max.X+1, r.Min.Y+1) {
		t.Error("a click beside the chalk does not send the hero")
	}

	btn, _ := tools.Children()[0].(*widget.Button)
	if len(tools.Children()) != 1 || btn.GetWidget().CursorHovered != input.CURSOR_POINTER {
		t.Fatal("the chalk is not there to click")
	}
	btn.ClickedEvent.Fire(&widget.ButtonClickedEventArgs{Button: btn})
	event.ExecuteDeferred()
	s.updateCards()
	if !s.run.HasMap() || len(s.cardsBox.Children()) != 1 {
		t.Fatal("the chalk is still there")
	}
}

func TestToolsAreChalkThenKeys(t *testing.T) {
	s := &Screen{run: dungeon.NewRun(1, 1)}
	for _, id := range []dungeon.ItemID{dungeon.ItemKey, dungeon.ItemGladius, dungeon.ItemChalk, dungeon.ItemKey} {
		s.run.Stash(id)
	}
	if got := s.tools(); !slices.Equal(got, []dungeon.ItemID{dungeon.ItemChalk, dungeon.ItemKey, dungeon.ItemKey}) {
		t.Fatalf("the tools shows %v", got)
	}
	if toolColumns != 4 {
		t.Fatalf("%d things in a row", toolColumns)
	}
}
