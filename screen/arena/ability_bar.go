package arena

import (
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability"
	"github.com/hajimehoshi/ebiten/v2"
)

// BarCard is what there is to a card of an AbilityBar besides its ability.
type BarCard struct {
	// Below is what else to tell at the bottom of the tooltip.
	Below []widget.PreferredSizeLocateableWidget
	// ExtraCooldown is how many turns longer the unit waits for the ability.
	ExtraCooldown int
	// OnRightClick, unless it is nil, is called when the card is clicked with the right button.
	OnRightClick func()
}

// AbilityBar shows the ability cards of a unit with the given ATK as the
// footer does in a battle, only to look at: a card lights up and shows its
// tooltip under the cursor, but does nothing when clicked, unless more, asked for each
// ability, says otherwise. A passive ability has no key: it works by itself.
func AbilityBar(ids []ability.ID, atk int, more func(id ability.ID) BarCard) *widget.Container {
	bar := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(abilitiesPanelBgColor)),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(max(len(ids), 1)),
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(5)), //nolint:mnd // as showAbilityPanel
			widget.GridLayoutOpts.Spacing(4, 4),                      //nolint:mnd
		)),
	)
	for i, id := range ids {
		bar.AddChild(abilityBarCard(ability.ByID(id), i, atk, more(id)))
	}

	return bar
}

// abilityBarCard is the card of ab in slot of an AbilityBar.
func abilityBarCard(ab ability.Ability, slot, atk int, more BarCard) *widget.Container {
	tip := abilityToolTipContent(ab, atk, more.ExtraCooldown)
	tip.AddChild(more.Below...)
	bgColor := AbilityCardBgColor(ab)
	idle := image.NewNineSliceColor(bgColor)
	hover := image.NewNineSliceColor(ui.DarkenRGB(bgColor, 30)) //nolint:mnd // as buildAbilityCardContainer

	var card *widget.Container
	card = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(idle),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(abilityCardSize, abilityCardSize),
			widget.WidgetOpts.ToolTip(aboveCard(tip)),
			widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
				sfx.Play(unitHoverSound)
				card.SetBackgroundImage(hover)
			}),
			widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
				card.SetBackgroundImage(idle)
			}),
			widget.WidgetOpts.MouseButtonClickedHandler(func(args *widget.WidgetMouseButtonClickedEventArgs) {
				if args.Button == ebiten.MouseButtonRight && more.OnRightClick != nil {
					more.OnRightClick()
				}
			}),
		),
	)
	card.AddChild(buildAbilityIcon(ab))
	if key := abilityKeyForSlot(slot); key != nil && !ab.IsPassive {
		card.AddChild(buildKeyHint(key))
	}
	if dmg := abilityDamage(ab, atk); dmg != "" {
		card.AddChild(buildCardBadge(dmg, widget.AnchorLayoutPositionStart, widget.AnchorLayoutPositionStart))
	}

	return card
}
