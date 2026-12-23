package crawler

import (
	"fmt"
	"image"
	"math"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	tipPad      = 10
	tipWidth    = 300
	tipIcon     = 32
	tipSkillGap = 8
	// tipStatGap is how far at least a thing's name is from what it adds.
	tipStatGap = 16
	tipBorder  = 2
	// tipShadow is how far the card's shadow spreads round it; it falls
	// tipShadowDrop pixels lower than it rises, as from a light above.
	tipShadow     = 10
	tipShadowDrop = 4
	// tipShadowAlpha is the shadow's darkness where it meets the card.
	tipShadowAlpha = 140
)

// The item card has the arena's tooltip colors.
var (
	tipBgColor     = ui.RGBFromHex("42668d")
	tipBorderColor = ui.LightenRGB(tipBgColor, 50)
	tipTitleColor  = ui.RGBFromHex("f5df4d")
	tipTextColor   = ui.RGBFromHex("f8f8ff")
	tipMutedColor  = ui.RGBFromHex("b8c7d6")
	tipLineColor   = ui.LightenRGB(tipBgColor, 25)
)

// ItemToolTip is the card of an item, shown over what it is on while the
// cursor rests there: its picture and name, what sort of thing it is,
// what it is like, and the skills it gives.
func ItemToolTip(it *dungeon.Item) *widget.ToolTip {
	return cardToolTip(itemCard(it))
}

// cardToolTip shows card, on its shadow, over the widget it is for.
func cardToolTip(card *widget.Container) *widget.ToolTip {
	return widget.NewToolTip(
		widget.ToolTipOpts.Content(shadowed(card)),
		widget.ToolTipOpts.Position(widget.TOOLTIP_POS_WIDGET),
		widget.ToolTipOpts.Offset(image.Point{X: 0, Y: tipShadow + tipShadowDrop - 8}), //nolint:mnd
		widget.ToolTipOpts.AnchorOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
		widget.ToolTipOpts.AnchorOriginVertical(widget.TOOLTIP_ANCHOR_START),
		widget.ToolTipOpts.ContentOriginHorizontal(widget.TOOLTIP_ANCHOR_MIDDLE),
		widget.ToolTipOpts.ContentOriginVertical(widget.TOOLTIP_ANCHOR_END),
	)
}

// HowHeld says how an item is held and used, as "Two-handed weapon,
// ranged".
func HowHeld(it *dungeon.Item) string {
	how := it.Describe()
	if it.Kind != dungeon.KindWeapon {
		return how
	}
	if it.Ranged {
		return how + ", ranged"
	}

	return how + ", melee"
}

func itemCard(it *dungeon.Item) *widget.Container {
	card := cardBox()

	card.AddChild(
		itemHeader(it),
	)
	if it.Description != "" {
		card.AddChild(label(it.Description, 14, tipTextColor, widget.TextOpts.MaxWidth(tipWidth))) //nolint:mnd
	}

	if len(it.Skills) > 0 {
		card.AddChild(tipLine(), label("Gives", 13, tipMutedColor)) //nolint:mnd
	}
	for _, id := range it.Skills {
		sk := dungeon.SkillByID(id)
		card.AddChild(row(tipSkillGap,
			center(widget.NewGraphic(widget.GraphicOpts.Image(asset.Image(sk.Icon, tipIcon)))),
			center(column(0,
				label(sk.Name, 15, tipTitleColor), //nolint:mnd
				label(sk.Description, 13, tipTextColor, widget.TextOpts.MaxWidth(tipWidth-tipIcon-tipSkillGap)), //nolint:mnd
			)),
		))
	}

	return card
}

// shadowed sets c on a soft dark shadow, so it stands out over what it
// covers.
func shadowed(c *widget.Container) *widget.Container {
	wrap := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(tipShadowImage()),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(&widget.Insets{
				Top: tipShadow - tipShadowDrop, Left: tipShadow, Right: tipShadow, Bottom: tipShadow + tipShadowDrop,
			}),
		)),
		widget.ContainerOpts.AutoDisableChildren(),
	)
	wrap.AddChild(c)

	return wrap
}

// tipLine is a thin line across the card.
func tipLine() *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(tipLineColor)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(0, 1),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)
}

// tipShadowSlice is made once, the first time a card is.
var tipShadowSlice *eimage.NineSlice

// tipShadowImage is a dark square that fades out over tipShadow pixels
// on every side, cut to stretch round a card of any size.
func tipShadowImage() *eimage.NineSlice {
	if tipShadowSlice != nil {
		return tipShadowSlice
	}

	const s = tipShadow
	pix := make([]byte, 0, 4*(3*s)*(3*s))
	for y := range 3 * s {
		for x := range 3 * s {
			// How far the pixel is out from the middle square, 0 inside it.
			dx := max(s-x, x-(2*s-1), 0)
			dy := max(s-y, y-(2*s-1), 0)
			d := math.Hypot(float64(dx), float64(dy)) / s
			f := math.Max(0, 1-d)
			a := byte(tipShadowAlpha * f * f)
			pix = append(pix, 0, 0, 0, a) // premultiplied black
		}
	}
	img := ebiten.NewImage(3*s, 3*s)
	img.WritePixels(pix)
	tipShadowSlice = eimage.NewNineSliceSimple(img, s, s)

	return tipShadowSlice
}

// cardBox is an empty card, its things one under another.
func cardBox() *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(eimage.NewBorderedNineSliceColor(tipBgColor, tipBorderColor, tipBorder)),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(tipPad)),
			widget.RowLayoutOpts.Spacing(6), //nolint:mnd
		)),
		widget.ContainerOpts.AutoDisableChildren(),
	)
}

// tipStatIcon is the size of a stat's icon by what an item adds to it.
const tipStatIcon = 18

// itemHeader is the top of an item's card: its picture, name and sort on
// the left, and on the right what it adds to the wearer's HP and ATK. A long name
// makes the card wider.
func itemHeader(it *dungeon.Item) *widget.Container {
	head := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(tipWidth, 0)),
	)
	title := row(8, //nolint:mnd
		center(widget.NewGraphic(widget.GraphicOpts.Image(ItemImage(it, tipIcon)))),
		center(column(0,
			label(it.Name, 18, tipTitleColor),     //nolint:mnd
			label(HowHeld(it), 13, tipMutedColor), //nolint:mnd
		)),
	)
	title.GetWidget().LayoutData = widget.AnchorLayoutData{VerticalPosition: widget.AnchorLayoutPositionCenter}
	head.AddChild(title)

	stats := column(0)
	for _, st := range []struct {
		adds int
		icon string
	}{{it.HP, "heart.png"}, {it.ATK, "hit.png"}} {
		if st.adds == 0 {
			continue
		}
		line := row(4, //nolint:mnd
			center(label(fmt.Sprintf("%+d", st.adds), 16, tipTitleColor)), //nolint:mnd
			center(widget.NewGraphic(widget.GraphicOpts.Image(asset.Image(st.icon, tipStatIcon)))),
		)
		line.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionEnd}
		stats.AddChild(line)
	}
	if len(stats.Children()) > 0 {
		stats.GetWidget().LayoutData = widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionEnd,
			VerticalPosition:   widget.AnchorLayoutPositionStart,
		}
		head.AddChild(stats)
		titleW, _ := title.PreferredSize()
		statsW, _ := stats.PreferredSize()
		head.GetWidget().MinWidth = max(tipWidth, titleW+tipStatGap+statsW)
	}

	return head
}

// ItemImage is the picture of an item, size pixels wide, in its color.
func ItemImage(it *dungeon.Item, size int) *ebiten.Image {
	if it.Tint != "" {
		return asset.TintedImage(it.Icon, ui.RGBFromHex(it.Tint), size)
	}

	return asset.Image(it.Icon, size)
}
