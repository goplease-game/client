package crawler

import (
	"fmt"
	"math"
	"strconv"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	// anvilWidth is the width of the smith's side of the window.
	anvilWidth = 210
	// anvilFaint is how faint the picture in the empty cell is.
	anvilFaint = 0.25
	// fromBag stands for the bag where a hero is meant.
	fromBag = -1
)

// improvable is where a thing the smith can improve is: worn by a hero in
// slot, or, hero being fromBag, the bag's n-th.
type improvable struct {
	hero int
	slot dungeon.Slot
	n    int
}

// smithView is the window of the smith: a cell for the thing to improve on
// the left, and on the right the things to put there, of a hero or the bag.
type smithView struct {
	s     *Screen
	coins *widget.Container
	anvil *widget.Container
	tabs  *widget.Container
	shelf *shelf
	// from is whose things are shown: a hero's, or fromBag.
	from int
	// on is the thing in the cell; nil while it is empty. It stays where it
	// is, worn or in the bag.
	on *improvable
	// end is what the party says on leaving.
	end *parting
}

// smith opens the talk with the smith.
func (s *Screen) smith() {
	v := s.newSmithView()
	s.talkTo(dungeon.KeeperSmith, v.end, v.coins,
		row(gearGap*4, v.anvil, column(gearGap, v.tabs, v.shelf.box))) //nolint:mnd
}

func (s *Screen) newSmithView() *smithView {
	v := &smithView{s: s, coins: row(gearGap), anvil: column(gearGap), tabs: row(gearGap),
		shelf: newShelf(""), end: s.newParting(farewells[dungeon.KeeperSmith])}
	v.shelf.bare = true
	v.anvil.GetWidget().MinWidth = anvilWidth
	v.render()

	return v
}

// idOf returns the thing at.
func (v *smithView) idOf(at improvable) dungeon.ItemID {
	if at.hero == fromBag {
		return v.s.run.Bag()[at.n]
	}

	return v.s.run.Gear(at.hero).In(at.slot)
}

// things returns what the smith can improve of what is shown.
func (v *smithView) things() []improvable {
	var all, can []improvable
	if v.from == fromBag {
		for n := range v.s.run.Bag() {
			all = append(all, improvable{hero: fromBag, n: n})
		}
	} else {
		for _, sl := range dungeon.Slots {
			all = append(all, improvable{hero: v.from, slot: sl})
		}
	}
	for _, at := range all {
		if _, _, ok := v.s.run.Improved(v.idOf(at)); ok {
			can = append(can, at)
		}
	}

	return can
}

// show shows the things of hero i, or fromBag.
func (v *smithView) show(i int) {
	v.from = i
	v.shelf.grid.ToTop()
	v.render()
}

// put puts the thing at in the cell, nil taking out what is there.
func (v *smithView) put(at *improvable) {
	v.on = at
	playItem()
	v.render()
}

// improve has the smith improve the thing in the cell, which stays there.
func (v *smithView) improve() {
	var ok bool
	if v.on.hero == fromBag {
		ok = v.s.run.ImproveInBag(v.on.n)
	} else {
		ok = v.s.run.ImproveWorn(v.on.hero, v.on.slot)
	}
	if ok {
		playCoins()
		v.end.show(true)
		sfx.Play("sword_hit.ogg")
		v.render()
	}
}

func (v *smithView) render() {
	v.s.showCoins(v.coins)
	v.renderAnvil()
	v.renderTabs()

	v.shelf.title.Label = "In the bag"
	if v.from != fromBag {
		v.shelf.title.Label = shortened("Worn by "+v.s.heroes[v.from].Name, talkText, gearInfoWidth/2) //nolint:mnd
	}
	things := v.things()
	v.shelf.show(len(things), func(i int) priced {
		at := things[i]
		if v.on != nil && *v.on == at {
			return priced{img: emptyCell()} // it lies on the anvil
		}
		it := dungeon.ItemByID(v.idOf(at))

		return priced{img: ItemImage(it, gearIconSize), tip: ItemToolTip(it), onClick: func() { v.put(&at) }}
	})
}

// renderAnvil shows the cell, and what comes of the thing in it for how much.
func (v *smithView) renderAnvil() {
	v.anvil.RemoveChildren()
	line := func(str string, size float64) widget.PreferredSizeLocateableWidget {
		return center(label(str, size, gearLabelColor, widget.TextOpts.MaxWidth(anvilWidth)))
	}
	left := v.s.run.ImprovementsLeft()
	note := fmt.Sprintf("Improvements left: %d", left)
	if left == 0 {
		note = "Three is enough. Hammer tired."
	}
	v.anvil.AddChild(line(note, 14)) //nolint:mnd
	if v.on == nil {
		v.anvil.AddChild(center(cellButton(emptyAnvil(), nil, nil)),
			line("Pick a thing to improve", 14)) //nolint:mnd
		return
	}

	id := v.idOf(*v.on)
	it := dungeon.ItemByID(id)
	v.anvil.AddChild(center(cellButton(ItemImage(it, gearIconSize), func() { v.put(nil) }, ItemToolTip(it))),
		line(it.Name, talkText))
	betterID, cost, ok := v.s.run.Improved(id)
	if !ok {
		v.anvil.AddChild(line("It cannot get any better", 14)) //nolint:mnd
		return
	}

	price := row(gearGap, center(widget.NewGraphic(widget.GraphicOpts.Image(coinsImage(gearCoins)))),
		center(label(strconv.Itoa(cost), talkText, gearLabelColor)))
	btn := ui.PrimaryPictureButton("Improve", 14, keepers[dungeon.KeeperSmith].portrait, //nolint:mnd
		func(_ *widget.ButtonClickedEventArgs) { v.improve() })
	btn.GetWidget().Disabled = left == 0 || v.s.run.Coins() < cost
	v.anvil.AddChild(line(improvement(it, dungeon.ItemByID(betterID)), talkText), center(price), center(btn))
}

// improvement tells how better differs from it.
func improvement(it, better *dungeon.Item) string {
	if better.ATK != it.ATK {
		return fmt.Sprintf("ATK +%d → +%d", it.ATK, better.ATK)
	}

	return fmt.Sprintf("HP +%d → +%d", it.HP, better.HP)
}

// renderTabs shows whose things there are to choose from: each hero's, by
// their portrait, and the bag's.
func (v *smithView) renderTabs() {
	v.tabs.RemoveChildren()
	for i := range v.s.run.Heroes() {
		v.tabs.AddChild(v.tab(ui.PortraitImage(v.s.portrait(i), talkFace), i))
	}
	v.tabs.AddChild(v.tab(bagImage(), fromBag))
}

func (v *smithView) tab(img *ebiten.Image, from int) *widget.Button {
	bg := gearSlotColor
	if from == v.from {
		bg = gearTabColor
	}
	idle, hover := eimage.NewNineSliceColor(bg), eimage.NewNineSliceColor(ui.LightenRGB(bg, 15)) //nolint:mnd

	return widget.NewButton(
		widget.ButtonOpts.Image(&widget.ButtonImage{Idle: idle, Hover: hover, Pressed: hover}),
		widget.ButtonOpts.Graphic(&widget.GraphicImage{Idle: img}),
		widget.ButtonOpts.GraphicPadding(*widget.NewInsetsSimple(gearCellPad)),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			if from != v.from {
				v.show(from)
			}
		}),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			sfx.Play("button_hover.ogg")
		}),
	)
}

// gearTabColor is a tab whose things are shown.
var gearTabColor = ui.RGBFromHex("7fa3c4")

var bagImg, emptyAnvilImg *ebiten.Image

// bagImage is the bag's tab: its picture and its name.
func bagImage() *ebiten.Image {
	if bagImg == nil {
		const icon, gap, side = 28, 6, 4
		face := ui.TextFace(talkText)
		w, h := text.Measure("Bag", face, 0)
		bagImg = ebiten.NewImage(side+icon+gap+int(math.Ceil(w))+side, talkFace)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(side, (talkFace-icon)/2) //nolint:mnd
		bagImg.DrawImage(asset.Image("bag.png", icon), op)
		drawText(bagImg, "Bag", face, side+icon+gap, (talkFace-h)/2, gearLabelColor, 1, text.AlignStart) //nolint:mnd
	}

	return bagImg
}

// emptyAnvil is the cell with nothing in it: a faint anvil.
func emptyAnvil() *ebiten.Image {
	if emptyAnvilImg == nil {
		const inset = 6
		emptyAnvilImg = ebiten.NewImage(gearIconSize, gearIconSize)
		emptyAnvilImg.DrawImage(emptyCell(), nil)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(inset, inset)
		op.ColorScale.ScaleAlpha(anvilFaint)
		emptyAnvilImg.DrawImage(asset.Image(keepers[dungeon.KeeperSmith].portrait, gearIconSize-2*inset), op)
	}

	return emptyAnvilImg
}
