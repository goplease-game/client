package crawler

import (
	"log"
	"slices"

	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

// barW is how wide the bar is with all its buttons.
const barW = 4*ui.BarButtonW + 5*ui.BarLine

// The bar has a shadow somewhat smaller and lighter than that of a card.
const (
	barShadow      = 3
	barShadowDrop  = 1
	barShadowAlpha = 110
)

// bar is the row of buttons at the bottom right of the screen.
type bar struct {
	box       *widget.Container // holds the buttons as one, see fill
	inventory *ui.BarButton
	minimap   *ui.BarButton // on the bar only while there is a mini-map
	auto      *ui.BarButton
	pause     *ui.BarButton
	shadow    *ebiten.Image
	// autoOn is whether the auto battle button shows it switched on.
	autoOn bool
	// hasMap is whether minimap is on the bar.
	hasMap bool
}

// buildBar makes the bar.
func (s *Screen) buildBar() *widget.Container {
	b := &s.bar
	keys, tab := config.Get().Keybindings, ebiten.KeyTab
	b.inventory = ui.NewBarButton(ui.BarPicture("bag.png"), barToolTip("Inventory", &tab),
		func(_ *widget.ButtonClickedEventArgs) { s.openGear(0) })
	b.minimap = ui.NewBarButton(ui.BarPicture("map.png"), barToolTip("Minimap", keys.ToggleMinimap),
		func(_ *widget.ButtonClickedEventArgs) { s.toggleMap() })
	b.auto = ui.NewBarButton(ui.BarPicture("battle.png"), barToolTip("Auto-battle", keys.AutoBattle),
		func(_ *widget.ButtonClickedEventArgs) { s.toggleAutoBattle() })
	esc := ebiten.KeyEscape
	b.pause = ui.NewBarButton(ui.BarPicture("pause-button.png"), barToolTip("Pause", &esc),
		func(_ *widget.ButtonClickedEventArgs) { s.pause() })
	b.box = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionEnd,
			VerticalPosition:   widget.AnchorLayoutPositionEnd,
		})),
	)
	b.fill(false)

	return b.box
}

// fill puts the buttons on the bar: that of the mini-map only if hasMap.
func (b *bar) fill(hasMap bool) {
	buttons := []*ui.BarButton{b.inventory, b.auto, b.pause}
	if hasMap {
		buttons = slices.Insert(buttons, 1, b.minimap)
	}
	b.hasMap = hasMap
	b.box.RemoveChildren()
	b.box.AddChild(ui.NewBar(buttons...))
	b.auto.Switch(b.autoOn)

	n := len(buttons)
	b.shadow = ui.NewBarShadow(n*ui.BarButtonW+(n+1)*ui.BarLine, ui.BarButtonH+2*ui.BarLine, barShadow, barShadowAlpha)
}

// drawBarShadow draws the shadow of the bar, which the bar goes over.
func (s *Screen) drawBarShadow(screen *ebiten.Image) {
	// Not by where the bar is: just filled, it is laid out only as it is drawn.
	size := s.bar.shadow.Bounds().Size()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(s.w-hudPadding+barShadow-size.X), float64(s.h-hudPadding+barShadow+barShadowDrop-size.Y))
	screen.DrawImage(s.bar.shadow, op)
}

// barToolTip says over a button what it is for, and the key that does the same, if any.
func barToolTip(name string, key *ebiten.Key) *widget.ToolTip {
	return cardToolTip(barTipCard(name, key))
}

func barTipCard(name string, key *ebiten.Key) *widget.Container {
	const size, gap = 16, 8
	line := row(gap, center(label(name, size, tipTitleColor)))
	if key != nil {
		line.AddChild(center(ui.KeyCap(game.KeyName(key))))
	}
	card := cardBox()
	card.AddChild(line)

	return card
}

// updateBar has the buttons show how things are: the mini-map's is there only while there
// is one, for a button out of use would give away that there may be, and auto battle is switched in the battles too.
func (s *Screen) updateBar() {
	if has := s.canToggleMap(); has != s.bar.hasMap {
		s.bar.fill(has)
		s.hud.Container.RequestRelayout()
	}
	if on := config.Get().AutoBattle; on != s.bar.autoOn {
		s.bar.autoOn = on
		s.bar.auto.Switch(on)
	}
}

// toggleAutoBattle has a bot play the battles to come for the player, or the player.
func (s *Screen) toggleAutoBattle() {
	err := config.SetAutoBattle(!config.Get().AutoBattle)
	if err != nil {
		log.Println("auto battle:", err)
	}
}
