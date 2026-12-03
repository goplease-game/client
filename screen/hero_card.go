package screen

import (
	"fmt"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
	"golang.org/x/image/colornames"
)

// Sizes of the small hero card in the roster list.
const (
	smallCardPortrait = 40
	smallCardAbility  = 20
	smallCardPadding  = 10
	smallCardSpacing  = 5
	smallCardHeight   = 156
)

var smallCardColor = ui.RGBFromHex("3f5a75")

// attackLabel names how the hero attacks: "Melee" or "Ranged". The style
// of a ranged attack is only for looks, so cards leave it out.
func attackLabel(u *contentclient.PartyUnit) string {
	if u.AttackType == party.Ranged {
		return "Ranged"
	}

	return "Melee"
}

// statsLabel lists the hero's stats in one line.
func statsLabel(u *contentclient.PartyUnit) string {
	return fmt.Sprintf("HP %d · ATK %d · MP %d", u.HP, u.ATK, u.MP)
}

// abilityIcons shows the hero's abilities in slot order.
func abilityIcons(u *contentclient.PartyUnit, size int) *widget.Container {
	icons := row(2) //nolint:mnd
	for _, id := range u.AbilityIDs() {
		icons.AddChild(widget.NewGraphic(widget.GraphicOpts.Image(ui.AbilityImage(string(id), size))))
	}

	return icons
}

// smallHeroCard shows the hero in a party slot like the party editor does,
// with a smaller portrait. u is nil for an empty slot. A hero's card
// lights up under the cursor and runs onClick when clicked.
func smallHeroCard(u *contentclient.PartyUnit, width int, onClick func()) *widget.Container {
	idle := image.NewNineSliceColor(smallCardColor)
	hover := image.NewBorderedNineSliceColor(rosterSlotHover, colornames.White, 2) //nolint:mnd

	var card *widget.Container
	opts := []widget.WidgetOpt{widget.WidgetOpts.MinSize(width, smallCardHeight)}
	if u != nil && onClick != nil {
		opts = append(opts,
			widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
				sfx.Play("button_hover.ogg")
				card.SetBackgroundImage(hover)
			}),
			widget.WidgetOpts.CursorExitHandler(func(_ *widget.WidgetCursorExitEventArgs) {
				card.SetBackgroundImage(idle)
			}),
			widget.WidgetOpts.MouseButtonClickedHandler(func(_ *widget.WidgetMouseButtonClickedEventArgs) {
				card.SetBackgroundImage(idle)
				onClick()
			}),
		)
	}

	card = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(idle),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(smallCardSpacing),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(smallCardPadding)),
		)),
		widget.ContainerOpts.WidgetOpts(opts...),
	)

	inner := width - smallCardPadding*2
	center := func(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
		w.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
		return w
	}

	if u == nil {
		card.AddChild(rosterText("Empty slot", 14, leaderboardMutedColor, //nolint:mnd
			widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.MinSize(inner, smallCardHeight-smallCardPadding*2)),
		))

		return card
	}

	card.AddChild(
		center(widget.NewGraphic(widget.GraphicOpts.Image(ui.PortraitImage(u.Portrait, smallCardPortrait)))),
		center(rosterText(ellipsize(u.Name, 16, inner), 16, leaderboardTextColor)),          //nolint:mnd
		center(rosterText(ellipsize(attackLabel(u), 12, inner), 12, leaderboardMutedColor)), //nolint:mnd
		center(rosterText(ellipsize(statsLabel(u), 12, inner), 12, leaderboardMutedColor)),  //nolint:mnd
		center(abilityIcons(u, smallCardAbility)),
	)

	return card
}
