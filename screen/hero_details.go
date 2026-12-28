package screen

import (
	"fmt"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
	"golang.org/x/image/colornames"
)

const (
	heroDetailsPortrait = 72
	heroDetailsIcon     = 44
	// heroDetailsTile is the coloured square behind an ability icon.
	heroDetailsTile = 54
	// heroDetailsGap separates the summary and each ability line.
	heroDetailsGap   = 18
	heroDetailsWidth = 520
)

// openHeroDetails shows everything about hero u over the screen of the
// given size: looks, stats, description and what each ability does.
// onClose runs once the window is gone, however it was closed.
func openHeroDetails(
	u *contentclient.PartyUnit, catalog []contentclient.Ability, gameUI *ebitenui.UI, screenW, screenH int, onClose func(),
) *modal {
	return openDetails(u.Name, heroSummary(u), heroAbilityLines(u, catalog), gameUI, screenW, screenH, onClose)
}

// openDetails shows a details window titled title: summary on top and the
// ability lines under it.
func openDetails(
	title string, summary *widget.Container, lines []widget.PreferredSizeLocateableWidget,
	gameUI *ebitenui.UI, screenW, screenH int, onClose func(),
) *modal {
	m := &modal{}

	panel := ui.NewDialog(title, m.close)
	panel.ContentInsets(widget.Insets{Top: 15, Left: 20, Right: 20, Bottom: 20}) //nolint:mnd
	panel.AddContent(column(heroDetailsGap,
		summary,
		column(heroDetailsGap, lines...),
	))

	m.open(gameUI, screenW, screenH, panel.Build(), onClose)

	return m
}

// heroSummary is the top of the details: the portrait beside the stats
// and the hero's own description. Whether the hero is melee or ranged
// shows in its abilities.
func heroSummary(u *contentclient.PartyUnit) *widget.Container {
	textW := heroDetailsWidth - heroDetailsPortrait - rosterRowGap

	about := column(8, rosterText(statsLabel(u), 16, leaderboardTextColor)) //nolint:mnd
	if u.Description != "" {
		about.AddChild(rosterText(u.Description, 14, leaderboardMutedColor, widget.TextOpts.MaxWidth(float64(textW)))) //nolint:mnd
	}

	return row(rosterRowGap,
		widget.NewGraphic(widget.GraphicOpts.Image(ui.PortraitImage(u.Portrait, heroDetailsPortrait))),
		about,
	)
}

// heroAbilityLines describe the hero's basic attack and each ability slot.
func heroAbilityLines(u *contentclient.PartyUnit, catalog []contentclient.Ability) []widget.PreferredSizeLocateableWidget {
	lines := make([]widget.PreferredSizeLocateableWidget, 0, len(party.Slots)+1)
	lines = append(lines, abilityLine(u.ATK, u.BasicAttack(), catalog, 0))
	for _, slot := range party.Slots {
		lines = append(lines, abilityLine(u.ATK, u.Abilities[slot], catalog, 0))
	}

	return lines
}

// abilityLine shows one of a hero's abilities: its icon on the colour the
// arena gives it, the name, what it does and its numbers, with damage
// worked out from the hero's atk. cooldownLeft is how many turns the
// ability still waits in a match, 0 outside one. An empty id is an empty
// slot.
func abilityLine(atk int, id ability.ID, catalog []contentclient.Ability, cooldownLeft int) *widget.Container {
	textW := heroDetailsWidth - heroDetailsTile - rosterRowGap

	if id == "" {
		return row(rosterRowGap,
			widget.NewContainer(
				widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(smallCardColor)),
				widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(heroDetailsTile, heroDetailsTile)),
			),
			centered(rosterText("Empty slot", 15, leaderboardMutedColor)), //nolint:mnd
		)
	}

	ab := ability.ByID(id)
	name, description := ab.Name, ab.Description
	if i := slices.IndexFunc(catalog, func(a contentclient.Ability) bool { return a.ID == id }); i >= 0 {
		name, description = catalog[i].Name, catalog[i].Description
	}
	if name == "" {
		name = string(id)
	}

	text := column(2, abilityTitle(name, ab.Level, textW)) //nolint:mnd
	if description != "" {
		text.AddChild(rosterText(description, 13, leaderboardMutedColor, widget.TextOpts.MaxWidth(float64(textW)))) //nolint:mnd
	}
	if stats := abilityStats(atk, ab, cooldownLeft); len(stats.Children()) > 0 {
		text.AddChild(stats)
	}

	return row(rosterRowGap, abilityTile(ab, heroDetailsTile, heroDetailsIcon), text)
}

// abilityTitle is the name of an ability and, at the right end of a line w
// wide, its level; an ability without levels, 0, has the name alone.
func abilityTitle(name string, level, w int) widget.PreferredSizeLocateableWidget {
	title := rosterText(name, 15, leaderboardTextColor) //nolint:mnd
	if level < 1 {
		return title
	}
	line := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(2), //nolint:mnd
			widget.GridLayoutOpts.Stretch([]bool{true, false}, []bool{false}),
			widget.GridLayoutOpts.Spacing(rosterRowGap, 0),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(w, 0)),
	)
	line.AddChild(title, rosterText(fmt.Sprintf("Lv.%d", level), 15, colornames.Skyblue)) //nolint:mnd

	return line
}

// abilityTile is the ability's icon on the background its arena card has:
// one colour for the basic attack, one for passives, one for the rest.
func abilityTile(ab ability.Ability, size, iconSize int) *widget.Container {
	clr := arena.AbilityCardBgColor(ab)
	tile := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewBorderedNineSliceColor(clr, ui.DarkenRGB(clr, 20), 2)), //nolint:mnd
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(size, size)),
	)
	tile.AddChild(widget.NewGraphic(
		widget.GraphicOpts.Image(ui.AbilityImage(string(ab.ID), iconSize)),
		widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionCenter,
			VerticalPosition:   widget.AnchorLayoutPositionCenter,
		})),
	))

	return tile
}

// abilityStats lists the ability's numbers in the arena tooltip's colours:
// damage with the hero's ATK filled in, cooldown, range and whether it is
// passive, and in a match how many turns it still waits.
func abilityStats(atk int, ab ability.Ability, cooldownLeft int) *widget.Container {
	stats := row(12) //nolint:mnd
	add := func(s string, clr color.Color) {
		stats.AddChild(rosterText(s, 13, clr)) //nolint:mnd
	}

	if ab.DamageHint != "" {
		add("Damage: "+strings.ReplaceAll(ab.DamageHint, ability.HintCurrentATK, strconv.Itoa(atk)), colornames.Orange)
	}
	if ab.Cooldown > 0 {
		add(fmt.Sprintf("Cooldown: %d", ab.Cooldown), colornames.Skyblue)
	}
	switch {
	case ab.Range == 1:
		add("Range: melee", colornames.Palegreen)
	case ab.Range > 1:
		add(fmt.Sprintf("Range: %d", ab.Range), colornames.Palegreen)
	}
	if ab.IsPassive {
		add("Passive", colornames.Plum)
	}
	if cooldownLeft > 0 {
		add(fmt.Sprintf("Ready in %d", cooldownLeft), colornames.Salmon)
	}

	return stats
}
