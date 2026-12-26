package arena

import (
	stdImg "image"
	"strconv"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/client/ws"
)

const (
	itemButtonSize = 52 // the button's diameter, a little less than a card
	itemIconSize   = 32
	itemButtonGap  = 16 // how far from the ability cards it is, past the panel's spacing
)

// buildItemButton builds the round button, to the right of the ability
// cards, that uses the item u carries; nil if u carries none. It is off
// while the item would do nothing, u being unhurt, and once u has used one this
// turn.
func (s *Screen) buildItemButton(u *ds.Unit) *widget.Container {
	if u.Item == nil || s.ItemLook == nil {
		return nil
	}
	icon := s.ItemLook(u.Item.ID, itemIconSize)
	btn := ui.RoundIconButton(icon, itemButtonSize, !canUseItem(u), itemToolTip(u), func(_ *widget.ButtonClickedEventArgs) {
		s.useItem(u)
	})

	box := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Padding(&widget.Insets{Left: itemButtonGap}),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(
			widget.RowLayoutData{Position: widget.RowLayoutPositionCenter},
		)),
	)
	box.AddChild(btn)

	return box
}

// itemToolTip tells what the item u carries does: how much HP it gives back,
// and why u may not use it now.
func itemToolTip(u *ds.Unit) *widget.ToolTip {
	c := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewBorderedNineSliceColor(ttBgColor, ttBorderColor, 2)), //nolint:mnd // as buildToolTipBase
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(8)), //nolint:mnd
			widget.RowLayoutOpts.Spacing(4),                         //nolint:mnd
		)),
	)
	restore := buildToolTipRow("Drink to restore", ttTextColor)
	restore.AddChild(tooltipStatRow("heart.png", strconv.Itoa(itemHeal(u)), &toolTipTextTF, hpColor))
	c.AddChild(restore)
	switch {
	case u.ItemUsedThisTurn:
		c.AddChild(buildToolTipRow("Next turn", mpColor))
	case !canUseItem(u):
		c.AddChild(buildToolTipRow("Already full", mpColor))
	}

	return widget.NewToolTip(
		widget.ToolTipOpts.Content(c),
		widget.ToolTipOpts.Position(widget.TOOLTIP_POS_WIDGET),
		widget.ToolTipOpts.Offset(stdImg.Point{X: 0, Y: -8}), //nolint:mnd
		widget.ToolTipOpts.AnchorOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
		widget.ToolTipOpts.AnchorOriginVertical(widget.TOOLTIP_ANCHOR_START),
		widget.ToolTipOpts.ContentOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
		widget.ToolTipOpts.ContentOriginVertical(widget.TOOLTIP_ANCHOR_END),
	)
}

// itemHeal returns how much HP the item u carries gives back, as the server
// works it out.
func itemHeal(u *ds.Unit) int {
	return u.BaseHP * u.Item.HealPercent / 100 //nolint:mnd // percent, rounded down
}

// canUseItem reports whether u carries an item that would do
// something now, and has used none this turn.
func canUseItem(u *ds.Unit) bool {
	return u.Item != nil && !u.ItemUsedThisTurn && u.CurrentHP < u.BaseHP
}

// useItem has u, the player's acting unit, use up the item it carries. It
// takes no AP.
func (s *Screen) useItem(u *ds.Unit) {
	if s.botPlays() || !s.ready || u.ID != s.activeUnitID || u.IsOpponent || !canUseItem(u) {
		sfx.Play(selectError)
		return
	}
	s.drink(u)
}

// drink has u, the player's acting unit, use up the item it carries.
func (s *Screen) drink(u *ds.Unit) {
	// Drinking drops the ability the player was aiming.
	s.cancelAbilitySelection()
	u.Item = nil
	s.showAbilityPanel(u)
	s.server.Send(ws.OutMessage{Action: ws.UseItem})
}

// itemUsed shows u using up the item it carried; next is what it carries now, for
// its later turns, nil if nothing.
func (s *Screen) itemUsed(u *ds.Unit, next *ds.Item) {
	u.Item, u.ItemUsedThisTurn = next, true
	if next != nil && u.ID == s.activeUnitID && !u.IsOpponent {
		s.showAbilityPanel(u)
	}
	s.playFxAt(fxDrink, FxContext{Coord: u.Pos}, func() {})
}
