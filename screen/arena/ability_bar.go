package arena

import (
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability"
)

// AbilityBar shows the ability cards of a unit with the given ATK as the
// footer does in a battle, only to look at: a card lights up and shows its
// tooltip under the cursor, but does nothing when clicked.
func AbilityBar(ids []ability.ID, atk int) *widget.Container {
	bar := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(abilitiesPanelBgColor)),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(max(len(ids), 1)),
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(5)), //nolint:mnd // as showAbilityPanel
			widget.GridLayoutOpts.Spacing(4, 4),                      //nolint:mnd
		)),
	)
	for i, id := range ids {
		bar.AddChild(abilityBarCard(ability.ByID(id), i, atk))
	}

	return bar
}

// abilityBarCard is the card of ab in slot of an AbilityBar.
func abilityBarCard(ab ability.Ability, slot, atk int) *widget.Container {
	bgColor := AbilityCardBgColor(ab)
	idle := image.NewNineSliceColor(bgColor)
	hover := image.NewNineSliceColor(ui.DarkenRGB(bgColor, 30)) //nolint:mnd // as buildAbilityCardContainer

	var card *widget.Container
	card = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(idle),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(abilityCardSize, abilityCardSize),
			widget.WidgetOpts.ToolTip(AbilityToolTip(ab, atk, "")),
			widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
				sfx.Play(unitHoverSound)
				card.SetBackgroundImage(hover)
			}),
			widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
				card.SetBackgroundImage(idle)
			}),
		),
	)
	card.AddChild(buildAbilityIcon(ab))
	if key := abilityKeyForSlot(slot); key != nil {
		card.AddChild(buildKeyHint(key))
	}
	if dmg := abilityDamage(ab, atk); dmg != "" {
		card.AddChild(buildCardBadge(dmg, widget.AnchorLayoutPositionStart, widget.AnchorLayoutPositionStart))
	}

	return card
}
