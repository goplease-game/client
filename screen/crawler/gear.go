package crawler

import (
	"image/color"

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
	gearIconSize     = 48
	gearCellPad      = 4
	gearCell         = gearIconSize + gearCellPad*2
	gearGap          = 8
	gearPortraitSize = 96
	gearBagColumns   = 5
	gearBagRows      = 4
	gearInfoWidth    = gearBagColumns*gearCell + (gearBagColumns-1)*gearGap
	gearSkillIcon    = 32
	gearTabPortrait  = 36
)

var (
	gearSlotColor  = ui.RGBFromHex("3f5a75")
	gearSlotHover  = ui.LightenRGB(gearSlotColor, 15)
	gearSlotChosen = ui.RGBFromHex("f5df4d")
	gearLabelColor = ui.RGBFromHex("e3e9ef")
	gearMutedColor = ui.RGBFromHex("aebccb")
	gearEmptyColor = color.NRGBA{R: 255, G: 255, B: 255, A: 40}
	gearHeldColor  = color.NRGBA{R: 255, G: 255, B: 255, A: 90}
)

// gearView is the window of what the heroes wear and what the party
// carries: the hero shown, their things on them by slot, the bag, and the
// skills their things give them. A click on a thing in the bag puts it
// on, a click on a thing worn takes it off; resting the cursor on a thing
// shows its card.
type gearView struct {
	s    *Screen
	hero int

	tabs   *widget.Container // the heroes to choose from, when there are several
	doll   *widget.Container // the hero and their slots
	bag    *widget.Container
	skills *widget.Container
}

// openGear stops the party and opens the gear window on hero.
func (s *Screen) openGear(hero int) {
	s.paused = true
	s.run.Stop()

	g := &gearView{s: s, hero: hero}
	s.gear = g

	panel := ui.NewPanel("Equipment")
	g.tabs = row(gearGap)
	g.doll = row(gearGap * 2) //nolint:mnd
	g.bag = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(gearBagColumns),
		widget.GridLayoutOpts.Spacing(gearGap, gearGap),
	)))
	g.skills = column(6) //nolint:mnd
	// Room for two skills, a weapon in each hand, so the window keeps its
	// height as things go on and off.
	g.skills.GetWidget().MinHeight = 2*gearSkillIcon + 6 //nolint:mnd

	panel.AddContent(
		g.tabs,
		row(gearGap*4, //nolint:mnd
			g.doll,
			column(gearGap, label("Bag", 16, gearLabelColor), g.bag, //nolint:mnd
				label("Click a thing in the bag to put it on, a worn one to take it off.",
					14, gearMutedColor, widget.TextOpts.MaxWidth(gearInfoWidth))), //nolint:mnd
		),
		label("Skills", 16, gearLabelColor), //nolint:mnd
		g.skills,
	)
	panel.AddControlEnd(ui.PrimaryButton("Close", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.resume()
	}))

	g.render()
	s.menu = &ebitenui.UI{Container: panel.Build()}
}

// render shows everything again after a change.
func (g *gearView) render() {
	g.renderTabs()
	g.renderDoll()
	g.renderBag()
	g.renderSkills()
}

func (g *gearView) renderTabs() {
	g.tabs.RemoveChildren()
	if g.s.run.Heroes() < 2 { //nolint:mnd
		return
	}
	for i := range g.s.run.Heroes() {
		img := ui.PortraitImage(g.s.portrait(i), gearTabPortrait)
		g.tabs.AddChild(cellButton(img, i == g.hero, func() {
			g.hero = i
			g.render()
		}, nil))
	}
}

// renderDoll shows the hero between their slots: the armor down the left,
// the jewelry down the right, and the hands under them.
func (g *gearView) renderDoll() {
	g.doll.RemoveChildren()
	side := func(slots ...dungeon.Slot) *widget.Container {
		c := column(gearGap)
		for _, sl := range slots {
			c.AddChild(g.slotCell(sl))
		}

		return c
	}

	middle := column(gearGap,
		center(widget.NewGraphic(widget.GraphicOpts.Image(ui.PortraitImage(g.s.portrait(g.hero), gearPortraitSize)))),
		center(label(g.s.heroName(g.hero), 18, gearLabelColor)), //nolint:mnd
		center(row(gearGap, g.slotCell(dungeon.SlotMainHand), g.slotCell(dungeon.SlotOffHand))),
	)

	g.doll.AddChild(
		side(dungeon.SlotHead, dungeon.SlotBody, dungeon.SlotLegs, dungeon.SlotFeet),
		middle,
		side(dungeon.SlotNeck, dungeon.SlotHands, dungeon.SlotRing1, dungeon.SlotRing2),
	)
}

// slotCell is a slot with what is worn in it, and its name under it. A
// two-handed weapon shows faintly in the off hand it holds.
func (g *gearView) slotCell(sl dungeon.Slot) *widget.Container {
	gear := g.s.run.Gear(g.hero)
	var btn *widget.Button
	switch it := dungeon.ItemByID(gear.In(sl)); {
	case it != nil:
		btn = cellButton(asset.Image(it.Icon, gearIconSize), false, func() {
			if g.s.run.TakeOff(g.hero, sl) {
				sfx.Play("unit_placed.ogg")
				g.render()
			}
		}, ItemToolTip(it))
	case gear.HeldBy(sl) != "":
		held := dungeon.ItemByID(gear.HeldBy(sl))
		btn = cellButton(asset.TintedImage(held.Icon, gearHeldColor, gearIconSize), false, nil, ItemToolTip(held))
	default:
		btn = cellButton(emptyCell(), false, nil, nil)
	}

	return column(2, center(btn), center(label(sl.Name(), 12, gearMutedColor))) //nolint:mnd
}

// renderBag shows the party's things in a grid, with room to spare.
func (g *gearView) renderBag() {
	g.bag.RemoveChildren()
	bag := g.s.run.Bag()
	cells := max(gearBagColumns*gearBagRows, (len(bag)+gearBagColumns-1)/gearBagColumns*gearBagColumns)
	for n := range cells {
		if n >= len(bag) {
			g.bag.AddChild(cellButton(emptyCell(), false, nil, nil))
			continue
		}
		it := dungeon.ItemByID(bag[n])
		g.bag.AddChild(cellButton(asset.Image(it.Icon, gearIconSize), false, func() {
			if g.s.run.WearAny(g.hero, n) {
				sfx.Play("unit_placed.ogg")
				g.render()
			}
		}, ItemToolTip(it)))
	}
}

// renderSkills lists what the hero's things let them do.
func (g *gearView) renderSkills() {
	g.skills.RemoveChildren()
	ids := g.s.run.Gear(g.hero).Skills()
	if len(ids) == 0 {
		g.skills.AddChild(label("None: a hero's skills come from what they wear.", 14, gearMutedColor)) //nolint:mnd
		return
	}
	for _, id := range ids {
		g.skills.AddChild(skillRow(dungeon.SkillByID(id)))
	}
}

// skillRow is a skill's picture beside its name and what it does.
func skillRow(sk *dungeon.Skill) *widget.Container {
	return row(10, //nolint:mnd
		center(widget.NewGraphic(widget.GraphicOpts.Image(asset.Image(sk.Icon, gearSkillIcon)))),
		center(column(2, //nolint:mnd
			label(sk.Name, 15, gearLabelColor),        //nolint:mnd
			label(sk.Description, 13, gearMutedColor), //nolint:mnd
		)),
	)
}

// cellButton is a square cell showing img: framed if chosen, lighter
// under the cursor, with tip shown over it while the cursor rests there.
// onClick and tip may be nil.
func cellButton(img *ebiten.Image, chosen bool, onClick func(), tip *widget.ToolTip) *widget.Button {
	idle := eimage.NewNineSliceColor(gearSlotColor)
	if chosen {
		idle = eimage.NewBorderedNineSliceColor(gearSlotColor, gearSlotChosen, 3) //nolint:mnd
	}
	hover := idle
	if onClick != nil {
		hover = eimage.NewNineSliceColor(gearSlotHover)
	}

	pad := (gearCell - img.Bounds().Dx()) / 2 //nolint:mnd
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
