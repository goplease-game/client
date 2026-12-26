package crawler

import (
	"fmt"
	"image"
	"math"
	"strings"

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
	return toolTipOver(shadowed(card))
}

// toolTipOver shows c, that has a shadow, over the widget it is for.
func toolTipOver(c *widget.Container) *widget.ToolTip {
	return widget.NewToolTip(
		widget.ToolTipOpts.Content(c),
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
	tellItem(card, it)

	return card
}

// wornCard is the card of a thing the hero wears, to compare another with: it is
// the same but for its golden frame.
func wornCard(it *dungeon.Item) *widget.Container {
	card := itemCard(it)
	card.SetBackgroundImage(eimage.NewBorderedNineSliceColor(tipBgColor, tipTitleColor, tipBorder))

	return card
}

// wornTab is the golden tab on top of a wornCard that says who wears the thing.
func wornTab(name string) *widget.Container {
	tab := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(tipTitleColor)),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Padding(&widget.Insets{Left: tipPad, Right: tipPad, Top: 4, Bottom: 4}), //nolint:mnd
		)),
	)
	tab.AddChild(label(shortened("Worn by "+name, 14, tipWidth), 14, ui.PlateTextColor)) //nolint:mnd
	// Level with the card, that has a shadow.
	line := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Padding(&widget.Insets{Left: tipShadow}),
	)))
	line.AddChild(tab)

	return line
}

// compareToolTip is the card of it with those of the things the hero called name wears
// to its left, level with it. The card of it is where it would be alone, unless
// the others are past the edge of the screen then: place, called with where the
// widget it is for is, sees to it.
func compareToolTip(it *dungeon.Item, worn []*dungeon.Item, name string) (tip *widget.ToolTip, place func(on image.Rectangle)) {
	// The tab stands on the edge of the card, over its shadow.
	const onEdge = -(tipShadow - tipShadowDrop) - tipBorder
	tab := wornTab(name)
	stack := column(-tipShadow)
	for _, w := range worn {
		stack.AddChild(shadowed(wornCard(w)))
	}

	_, tabH := tab.PreferredSize()
	left := column(onEdge, tab, stack)
	above := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(1, tabH)))
	cards := row(-tipShadow, left, column(onEdge, above, shadowed(itemCard(it))))
	tip = toolTipOver(cards)

	return tip, func(on image.Rectangle) {
		width, _ := cards.PreferredSize()
		more, _ := left.PreferredSize()
		x := -(more - tipShadow) / 2                            //nolint:mnd // the middle of the last card is over the widget
		tip.Offset.X = max(x, (width+1)/2-(on.Min.X+on.Dx()/2)) //nolint:mnd
	}
}

// tellItem writes on card what there is to know of it.
func tellItem(card *widget.Container, it *dungeon.Item) {
	card.AddChild(itemHeader(it))
	if it.Description != "" {
		card.AddChild(label(it.Description, 14, tipTextColor, widget.TextOpts.MaxWidth(tipWidth))) //nolint:mnd
	}

	if len(it.Skills) > 0 {
		card.AddChild(tipLine(), label("Gives", 13, tipMutedColor)) //nolint:mnd
	}
	for _, id := range it.Skills {
		card.AddChild(skillLine(dungeon.SkillByID(id)))
	}
}

// SkillToolTip is the card of a skill: its picture, its name and what it does.
func SkillToolTip(sk *dungeon.Skill) *widget.ToolTip {
	card := cardBox()
	card.AddChild(skillLine(sk))

	return cardToolTip(card)
}

// skillLine tells about a skill on a card.
func skillLine(sk *dungeon.Skill) *widget.Container {
	return row(tipSkillGap,
		center(widget.NewGraphic(widget.GraphicOpts.Image(asset.Image(sk.Icon, tipIcon)))),
		center(column(0,
			label(sk.Name, 15, tipTitleColor), //nolint:mnd
			label(sk.Description, 13, tipTextColor, widget.TextOpts.MaxWidth(tipWidth-tipIcon-tipSkillGap)), //nolint:mnd
		)),
	)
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

// itemName is the name of an item on its card, with how many times the smith has improved
// it on a plate of its own.
func itemName(it *dungeon.Item) *widget.Container {
	const size, gap = 18, 7
	if it.Improved == 0 {
		return row(0, label(it.Name, size, tipTitleColor))
	}

	return row(gap, center(label(plainName(it), size, tipTitleColor)), center(ui.Plate(nil, improvedBy(it))))
}

// improvedBy is how the name of an item says how many times it has been improved.
func improvedBy(it *dungeon.Item) string { return fmt.Sprintf("+%d", it.Improved) }

// plainName is the name of an item without how many times it has been improved.
func plainName(it *dungeon.Item) string { return strings.TrimSuffix(it.Name, " "+improvedBy(it)) }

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
			itemName(it),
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
