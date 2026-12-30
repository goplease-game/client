package crawler

import (
	"image"
	"image/color"
	"strconv"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	gearIconSize   = 48
	gearCellPad    = 4
	gearCell       = gearIconSize + gearCellPad*2
	gearGap        = 8
	gearBagColumns = 5
	gearBagRows    = 4
	gearInfoWidth  = gearBagColumns*gearCell + (gearBagColumns-1)*gearGap
	gearCoins      = 20 // the picture of the party's coins
)

var (
	gearSlotColor   = ui.RGBFromHex("3f5a75")
	gearSlotHover   = ui.LightenRGB(gearSlotColor, 15)
	gearLabelColor  = ui.RGBFromHex("e3e9ef")
	gearMutedColor  = ui.RGBFromHex("aebccb")
	gearDearColor   = ui.RGBFromHex("ff7a6b") // a price the party cannot pay
	gearEmptyColor  = color.NRGBA{R: 255, G: 255, B: 255, A: 40}
	gearHeldColor   = color.NRGBA{R: 255, G: 255, B: 255, A: 90}
	gearBetterColor = ui.RGBFromHex("7CFC5A")
)

// gearView is the window of what the heroes wear and what the party
// carries: the hero's things on them by slot, the bag, and the
// skills their things give them. A click on a thing in the bag puts it
// on or uses it, a click on a thing worn takes it off; resting the cursor on a thing
// shows its card.
type gearView struct {
	s    *Screen
	hero int

	tabs   *widget.Container // the heroes' cards: that of the hero shown is the window's tab
	doll   *widget.Container // the hero's slots
	bag    *thingGrid
	skills *widget.Container
	bars   []skillBar // the cards in skills
	drag   skillDrag
}

// openGear stops the party and opens the gear window on hero, to the right of
// the heroes' cards.
func (s *Screen) openGear(hero int) {
	s.paused = true
	s.run.Stop()

	g := &gearView{s: s, hero: hero}
	s.gear = g

	panel := ui.NewDialog("Equipment", s.resume)
	g.tabs = cardsColumn(hudPadding, cardsTop)
	g.doll = row(gearGap * 2) //nolint:mnd
	g.bag = newThingGrid(gearBagRows)
	g.skills = column(gearGap)
	g.skills.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true}

	panel.AddContent(
		row(gearGap*4, //nolint:mnd
			g.doll,
			column(gearGap, g.bagHeader(), g.bag.Root, //nolint:mnd
				label("Click a thing in the bag to put it on or use it, a worn one to take it off.",
					14, gearMutedColor, widget.TextOpts.MaxWidth(gearInfoWidth))), //nolint:mnd
		),
		gearLine(),
		g.skills,
	)

	g.render()
	// The cards come last, over the window's frame and shadow.
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	root.AddChild(panel.BuildAt(gearX, cardsTop), g.tabs)
	// Tab is for going from hero to hero here, not from button to button.
	s.menu = &ebitenui.UI{Container: root, DisableDefaultFocus: true}
}

// gearLine is a thin line across the window, with room above and below.
func gearLine() *widget.Container {
	line := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(&widget.Insets{Top: gearGap, Bottom: gearGap}),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	line.AddChild(widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(gearEmptyColor)),
		widget.ContainerOpts.WidgetOpts(
			// With no width of its own its height would not count in the window's.
			widget.WidgetOpts.MinSize(1, 2), //nolint:mnd
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	))

	return line
}

// bagHeader is the line over the bag: its name on the left, the
// party's coins on the right.
func (g *gearView) bagHeader() *widget.Container {
	left := label("Bag", 16, gearLabelColor) //nolint:mnd
	left.GetWidget().LayoutData = widget.AnchorLayoutData{VerticalPosition: widget.AnchorLayoutPositionCenter}
	coins := row(gearGap,
		center(widget.NewGraphic(widget.GraphicOpts.Image(coinsImage(gearCoins)))),
		center(label(strconv.Itoa(g.s.run.Coins()), 16, gearLabelColor))) //nolint:mnd
	coins.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionEnd,
		VerticalPosition:   widget.AnchorLayoutPositionCenter,
	}

	h := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(gearInfoWidth, 0)),
	)
	h.AddChild(left, coins)

	return h
}

// render shows everything again after a change.
func (g *gearView) render() {
	g.renderTabs()
	g.renderDoll()
	g.renderBag()
	g.renderSkills()
	g.s.updateCards() // those under the window: chalk may be used in it
}

// next shows the hero after the one shown, and after the last the first.
func (g *gearView) next() {
	g.hero = (g.hero + 1) % g.s.run.Heroes()
	g.drag = skillDrag{}
	g.render()
}

// renderTabs shows the heroes' cards where they are on the level.
func (g *gearView) renderTabs() {
	g.s.fillCards(g.tabs, g.hero, func(hero int) {
		g.hero = hero
		g.render()
	})
}

// renderDoll shows the hero's slots as they lie on a body: the head, the
// torso, the legs and the feet down the middle, a hand on either side of
// the torso.
func (g *gearView) renderDoll() {
	g.doll.RemoveChildren()
	col := func(cells ...*widget.Container) {
		c := column(gearGap)
		for _, cell := range cells {
			c.AddChild(center(cell))
		}
		g.doll.AddChild(c)
	}
	col(noCell(), g.slotCell(dungeon.SlotMainHand), g.slotCell(dungeon.SlotHands))
	col(g.slotCell(dungeon.SlotHead), g.slotCell(dungeon.SlotBody),
		g.slotCell(dungeon.SlotLegs), g.slotCell(dungeon.SlotFeet))
	col(g.slotCell(dungeon.SlotNeck), g.slotCell(dungeon.SlotOffHand),
		g.slotCell(dungeon.SlotRing), g.slotCell(dungeon.SlotConsumable))
}

// noCell takes up the room of a slotCell and shows nothing.
func noCell() *widget.Container {
	c := column(2, center(cellButton(emptyCell(), nil, nil)), center(label(" ", 12, gearMutedColor))) //nolint:mnd
	c.GetWidget().SetVisibility(widget.Visibility_Hide_Blocking)

	return c
}

// slotCell is a slot with what is worn in it, and its name under it. A
// two-handed weapon shows faintly in the off hand it holds.
func (g *gearView) slotCell(sl dungeon.Slot) *widget.Container {
	gear := g.s.run.Gear(g.hero)
	var btn *widget.Button
	switch it := dungeon.ItemByID(gear.In(sl)); {
	case it != nil:
		btn = cellButton(ItemImage(it, gearIconSize), func() { g.takeOff(sl) }, ItemToolTip(it, g.s.clashOf(g.hero, it)...))
	case gear.HeldBy(sl) != "":
		held := dungeon.ItemByID(gear.HeldBy(sl))
		btn = cellButton(asset.TintedImage(held.Icon, gearHeldColor, gearIconSize), nil, ItemToolTip(held))
	default:
		btn = cellButton(emptySlot(sl), nil, nil)
	}

	return column(2, center(btn), center(label(sl.Name(), 12, gearMutedColor))) //nolint:mnd
}

// takeOff has the hero take off what they wear in slot sl.
func (g *gearView) takeOff(sl dungeon.Slot) {
	if g.s.run.TakeOff(g.hero, sl) {
		playItem()
		g.render()
	}
}

// renderBag shows the party's things in a grid.
func (g *gearView) renderBag() {
	bag := g.s.run.Bag()
	g.bag.show(len(bag), func(n int) widget.PreferredSizeLocateableWidget {
		if n >= len(bag) {
			return cellButton(emptyCell(), nil, nil)
		}
		it := dungeon.ItemByID(bag[n])
		img := ItemImage(it, gearIconSize)
		if g.s.run.Better(g.hero, bag[n]) {
			img = withArrow(img)
		}

		tip, place := g.bagToolTip(it)
		cell := cellButton(img, func() {
			switch {
			case g.s.run.Use(n):
				g.s.drawMap()
			case g.s.run.WearAny(g.hero, n):
				playItem()
			default:
				return
			}
			g.render()
		}, tip)
		cell.GetWidget().CursorEnterEvent.AddHandler(func(any) { place(cell.GetWidget().Rect) })

		return cell
	})
}

// withArrow returns img with an arrow up in its top right corner: the thing
// is better than what is worn.
func withArrow(img *ebiten.Image) *ebiten.Image {
	const (
		size, side  = 14, 5 // how tall the arrow is, and how far its head goes to either side
		line, edge  = 3, 7  // how thick it is, and its dark edge
		top, middle = 3, gearIconSize - side - 3
	)
	out := ebiten.NewImageFromImage(img)
	draw := func(width float32, clr color.Color) {
		grow := (width - line) / 2 //nolint:mnd // the edge goes around the ends too
		vector.StrokeLine(out, middle, top, middle, top+size+grow, width, clr, true)
		for _, x := range []float32{-side - grow, side + grow} {
			vector.StrokeLine(out, middle, top, middle+x, top+side+grow, width, clr, true)
		}
	}
	draw(edge, gearSlotColor)
	draw(line, gearBetterColor)

	return out
}

// bagToolTip is the card of a thing in the bag, beside it those of what the hero wears
// in its place. place is to be called before it is shown, see compareToolTip.
func (g *gearView) bagToolTip(it *dungeon.Item) (tip *widget.ToolTip, place func(on image.Rectangle)) {
	worn := g.s.run.WornFor(g.hero, it.ID)
	if len(worn) == 0 {
		return ItemToolTip(it, g.s.clashOf(g.hero, it)...), func(image.Rectangle) {}
	}
	things := make([]*dungeon.Item, 0, len(worn))
	for _, id := range worn {
		things = append(things, dungeon.ItemByID(id))
	}

	return compareToolTip(it, things, g.s.heroes[g.hero].Name, g.s.clashOf(g.hero, it)...)
}

// cellButton is a square cell showing img, lighter under the cursor,
// with tip shown over it while the cursor rests there.
// onClick and tip may be nil.
func cellButton(img *ebiten.Image, onClick func(), tip *widget.ToolTip) *widget.Button {
	idle := eimage.NewNineSliceColor(gearSlotColor)
	return thingButton(img, gearCell, idle, eimage.NewNineSliceColor(gearSlotHover), onClick, tip)
}

// thingButton is a cellButton size pixels wide, on idle, or on hover under the
// cursor if it can be clicked.
func thingButton(
	img *ebiten.Image, size int, idle, hover *eimage.NineSlice, onClick func(), tip *widget.ToolTip,
) *widget.Button {
	if onClick == nil {
		hover = idle
	}

	pad := (size - img.Bounds().Dx()) / 2 //nolint:mnd
	opts := []widget.ButtonOpt{
		widget.ButtonOpts.Image(&widget.ButtonImage{Idle: idle, Hover: hover, Pressed: hover}),
		widget.ButtonOpts.Graphic(&widget.GraphicImage{Idle: img}),
		widget.ButtonOpts.GraphicPadding(*widget.NewInsetsSimple(max(pad, gearCellPad))),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			if onClick != nil {
				onClick()
			}
		}),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			if onClick != nil {
				sfx.Play("button_hover.ogg")
			}
		}),
	}
	if tip != nil {
		opts = append(opts, widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.ToolTip(tip)))
	}

	return widget.NewButton(opts...)
}

// emptyCellImg is drawn once, the first time it is needed.
var emptyCellImg *ebiten.Image

// emptyCell is the picture of an empty cell: a faint frame.
func emptyCell() *ebiten.Image {
	if emptyCellImg == nil {
		emptyCellImg = ebiten.NewImage(gearIconSize, gearIconSize)
		vector.StrokeRect(emptyCellImg, 1, 1, gearIconSize-2, gearIconSize-2, 2, gearEmptyColor, false) //nolint:mnd
	}

	return emptyCellImg
}

func label(str string, size float64, clr color.Color, opts ...widget.TextOpt) *widget.Text {
	face := ui.TextFace(size)
	return widget.NewText(append([]widget.TextOpt{widget.TextOpts.Text(str, &face, clr)}, opts...)...)
}

func row(spacing int, children ...widget.PreferredSizeLocateableWidget) *widget.Container {
	return box(widget.DirectionHorizontal, spacing, children...)
}

func column(spacing int, children ...widget.PreferredSizeLocateableWidget) *widget.Container {
	return box(widget.DirectionVertical, spacing, children...)
}

func box(dir widget.Direction, spacing int, children ...widget.PreferredSizeLocateableWidget) *widget.Container {
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(dir),
		widget.RowLayoutOpts.Spacing(spacing),
	)))
	for _, ch := range children {
		c.AddChild(ch)
	}

	return c
}

// center puts w in the middle of its row or column.
func center(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
	w.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
	return w
}

// slotPlaceholders are the faint pictures of what goes in a slot, shown
// while it is empty; a slot not here shows just the frame.
var slotPlaceholders = map[dungeon.Slot]string{
	dungeon.SlotHead:       "gear/placeholder/head.png",
	dungeon.SlotMainHand:   "gear/placeholder/sword.png",
	dungeon.SlotOffHand:    "gear/placeholder/shield.png",
	dungeon.SlotBody:       "gear/placeholder/armor.png",
	dungeon.SlotLegs:       "gear/placeholder/pants.png",
	dungeon.SlotHands:      "gear/placeholder/gloves.png",
	dungeon.SlotFeet:       "gear/placeholder/boots.png",
	dungeon.SlotNeck:       "gear/placeholder/necklace.png",
	dungeon.SlotRing:       "gear/placeholder/ring.png",
	dungeon.SlotConsumable: "flask.png",
}

// placeholderAlpha is how faint a slot's placeholder picture is.
const placeholderAlpha = 0.18

// emptySlots are the pictures of empty slots, drawn once each.
var emptySlots = map[dungeon.Slot]*ebiten.Image{}

// emptySlot is the picture of empty slot sl: the empty frame with a faint
// picture of what goes in it.
func emptySlot(sl dungeon.Slot) *ebiten.Image {
	path, ok := slotPlaceholders[sl]
	if !ok {
		return emptyCell()
	}
	if img := emptySlots[sl]; img != nil {
		return img
	}
	img := ebiten.NewImage(gearIconSize, gearIconSize)
	img.DrawImage(emptyCell(), nil)
	const inset = 6
	pic := asset.Image(path, gearIconSize-2*inset)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(inset, inset)
	op.ColorScale.ScaleAlpha(placeholderAlpha)
	img.DrawImage(pic, op)
	emptySlots[sl] = img

	return img
}
