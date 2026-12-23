package arena

import (
	"fmt"
	stdImg "image"
	"image/color"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/colornames"
)

// Sizes of a unit line in a match party column.
const (
	matchPartyPortrait = 36
	matchPartyIcon     = 20
	matchPartyGap      = 6
	matchPartyWidth    = 150
	// matchPartyDim is how opaque a dead unit looks: 40% see-through.
	matchPartyDim = 0.6
)

var (
	matchPartyTitleTF  = ui.TextFaceBold(15)
	matchPartyNameTF   = ui.TextFace(13)
	matchPartyMutedClr = ui.RGBFromHex("8a8f99")
)

// MatchPartyStyle sets how a MatchPartyColumn looks. The zero value is the
// compact look of the game over screen.
type MatchPartyStyle struct {
	// TitleColor colours the title; nil is white.
	TitleColor color.Color
	// Gap separates the title and the unit lines; 0 is the compact gap.
	Gap int
}

// MatchPartyColumn shows a party as it was fielded in a match: one line
// per unit with its portrait, name and ability icons, a dead unit dimmed.
// Hovering the portrait tells about the unit, hovering an icon about the
// ability, both as they were in that match. A nil snapshot comes from a
// match played before snapshots existed.
func MatchPartyColumn(title string, snap *party.MatchSnapshot, style MatchPartyStyle) *widget.Container {
	gap := style.Gap
	if gap == 0 {
		gap = matchPartyGap
	}
	titleClr := style.TitleColor
	if titleClr == nil {
		titleClr = colornames.Whitesmoke
	}

	col := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(gap),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(matchPartyWidth, 0)),
	)
	col.AddChild(widget.NewText(widget.TextOpts.Text(title, &matchPartyTitleTF, titleClr)))

	if snap == nil || len(snap.Units) == 0 {
		col.AddChild(widget.NewText(widget.TextOpts.Text("No party data", &matchPartyNameTF, matchPartyMutedClr)))
		return col
	}

	for _, u := range snap.Units {
		col.AddChild(matchPartyUnit(u))
	}

	return col
}

// matchPartyUnit is one unit line of MatchPartyColumn.
func matchPartyUnit(u party.MatchUnit) *widget.Container {
	portrait := ui.PortraitImage(u.Portrait, matchPartyPortrait)
	nameClr := color.Color(colornames.Whitesmoke)
	dim := func(img *ebiten.Image) *ebiten.Image { return img }
	if !u.Survived {
		dim = dimImage
		portrait = dim(portrait)
		nameClr = dimColor(nameClr)
	}

	icons := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
		widget.RowLayoutOpts.Spacing(2),
	)))
	for _, ab := range u.Abilities {
		icons.AddChild(widget.NewGraphic(
			widget.GraphicOpts.Image(dim(abilityImage(string(ab.ID), matchPartyIcon))),
			widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.ToolTip(AbilityToolTip(ab, u.ATK, ""))),
		))
	}

	text := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Spacing(2),
	)))
	text.AddChild(widget.NewText(widget.TextOpts.Text(u.Name, &matchPartyNameTF, nameClr)), icons)

	line := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
		widget.RowLayoutOpts.Spacing(matchPartyGap),
	)))
	line.AddChild(
		widget.NewGraphic(
			widget.GraphicOpts.Image(portrait),
			widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.ToolTip(matchUnitToolTip(u))),
		),
		text,
	)

	return line
}

// matchUnitToolTip tells about a unit as it entered the match and whether
// it lived to the end.
func matchUnitToolTip(u party.MatchUnit) *widget.ToolTip {
	c := buildToolTipBase(ui.PortraitImage(u.Portrait, 28), u.Name, "") //nolint:mnd

	if u.Description != "" {
		c.AddChild(widget.NewText(
			widget.TextOpts.Text(u.Description, &toolTipTextTF, ttTextColor),
			widget.TextOpts.MaxWidth(350), //nolint:mnd
		))
	}

	stats := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
		widget.RowLayoutOpts.Spacing(12), //nolint:mnd
	)))
	stats.AddChild(
		tooltipStatRow("heart.png", fmt.Sprintf("HP: %d", u.HP), &toolTipTextTF, hpColor),
		tooltipStatRow("hit.png", fmt.Sprintf("ATK: %d", u.ATK), &toolTipTextTF, atkColor),
		tooltipStatRow("walk.png", fmt.Sprintf("Move: %d", u.MP), &toolTipTextTF, mpColor),
	)
	c.AddChild(stats)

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

// dimImage returns a copy of img matchPartyDim as opaque, for a unit that died.
func dimImage(img *ebiten.Image) *ebiten.Image {
	out := ebiten.NewImage(img.Bounds().Dx(), img.Bounds().Dy())
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(matchPartyDim)
	out.DrawImage(img, op)

	return out
}

// dimColor returns c matchPartyDim as opaque, for a unit that died.
func dimColor(c color.Color) color.Color {
	n := color.NRGBAModel.Convert(c).(color.NRGBA) //nolint:forcetypeassert
	n.A = uint8(float64(n.A) * matchPartyDim)

	return n
}
