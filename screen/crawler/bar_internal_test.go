package crawler

import (
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/config"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestBarAtTheBottom(t *testing.T) {
	const w, h = 1000, 750
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}}}, nil,
		func() int64 { return 1 })
	s.Resize(w, h)
	s.hud.Draw(ebiten.NewImage(w, h)) // lays it out
	r := s.bar.box.GetWidget().Rect
	if r.Dx() != 3*ui.BarButtonW+4*ui.BarLine || r.Dy() != ui.BarButtonH+2*ui.BarLine || r.Max.Y != h-hudPadding || r.Max.X != w-hudPadding {
		t.Errorf("the bar is at %v", r)
	}
	if !s.overHUD(r.Min.X+1, r.Min.Y+1) || !s.overHUD(r.Max.X-1, r.Max.Y-1) || s.overHUD(r.Min.X-1, r.Min.Y+1) {
		t.Error("a click on the bar sends the hero, or one beside it does not")
	}

	click := func(b *ui.BarButton) {
		b.ClickedEvent.Fire(&widget.ButtonClickedEventArgs{Button: b.Button})
		event.ExecuteDeferred()
	}
	// The inventory cannot be drawn outside a running game, and is not clicked.
	click(s.bar.pause)
	if !s.paused || s.menu == nil || s.gear != nil {
		t.Error("the game is not paused")
	}
	s.resume()

	if s.bar.hasMap {
		t.Error("there is a button for the mini-map, and no mini-map")
	}
	s.run.Stash(dungeon.ItemChalk)
	s.useChalk()
	s.updateBar()
	if !s.bar.hasMap || !s.mapShown() {
		t.Error("the mini-map cannot be toggled")
	}
	s.hud.Draw(ebiten.NewImage(w, h))
	if r := s.bar.box.GetWidget().Rect; r.Dx() != barW || r.Max.X != w-hudPadding {
		t.Errorf("with the mini-map's button the bar is at %v", r)
	}
	click(s.bar.minimap)
	if s.mapShown() {
		t.Error("the mini-map stays")
	}

	// Switched in a battle, it shows so here.
	conf := config.Get()
	was := conf.AutoBattle
	defer func() { conf.AutoBattle = was }()
	for _, on := range []bool{true, false} {
		conf.AutoBattle = on
		s.updateBar()
		if s.bar.autoOn != on {
			t.Errorf("auto battle is %v and shown as %v", on, s.bar.autoOn)
		}
	}
}
