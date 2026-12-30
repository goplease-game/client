package crawler

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"
	"strconv"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	// wareRows is how many rows of things the merchant and the smith show at
	// a time.
	wareRows = 3
	// talkFace is the size of a hero's portrait in the windows.
	talkFace = 40
	// teachWidth is the width of a stat to choose, teachName of who for.
	teachWidth = 100
	teachName  = 150
	// teachText is the size of the text on a stat to choose, teachIcon of its icon,
	// and teachHeight how tall both are.
	teachText   = 14
	teachIcon   = 18
	teachHeight = 20
)

// keeper is how someone in a vault looks and talks.
type keeper struct {
	name, portrait string
	lines          []string // what they may open a talk with
}

// keepers are those in the vaults.
var keepers = map[dungeon.Keeper]keeper{
	dungeon.KeeperMerchant: {"Richard Sell Alot", "troll.png", []string{
		"Everything must go! Including you, eventually. But buy something first.",
		"A locked door keeps out the ones who only look.",
		"Slightly used. The last owner did not need it any more.",
		"No refunds. The dungeon ate my refund policy.",
		"For you, a special price. The same as for everyone.",
	}},
	dungeon.KeeperSmith: {"Hit, smash, improve", "anvil-impact.png", []string{
		"Hit. Smash. Improve. In that order.",
		"Give. I hit it until it is better.",
		"It is not broken. It is not improved yet.",
		"Who locked me in? Nobody. I like it quiet when I hammer.",
		"Sharp end goes into the goblin. The rest is my work.",
	}},
	dungeon.KeeperTeacher: {"Kinda enlightened man", "wisdom.png", []string{
		"I have seen the truth. Most of it. Sit down.",
		"The key was inside you all along. No, wait, it was in the goblin.",
		"I can teach one of you one thing. I only know three.",
		"The door was locked so that I could find myself. I was here.",
		"Breathe in. Breathe out. That was free, the next lesson too.",
	}},
	// TODO: the healer has the portrait of a hero until they get their own.
	dungeon.KeeperHealer: {"Will Hill Am", "units/monk-face.png", []string{
		"Where does it hurt? Everywhere? That is extra. No, I am joking. Fifty.",
		"I heal the living. The dead never pay.",
		"Do not touch that jar. It is still a patient.",
		"Healing is a gift. Mine costs fifty coins.",
		"Open wide. No, the purse.",
	}},
	dungeon.KeeperGambler: {"Less Vega", "coinflip.png", []string{
		"The door was locked because I was winning.",
		"Two dice, honest as I am.",
		"I flipped a coin to choose this job. It landed on its edge.",
		"Luck is a skill. Come, show me yours.",
		"Everyone leaves richer. Sometimes it is me.",
	}},
}

// keeperBg is the disc those in the vaults stand on.
var keeperBg = ui.RGBFromHex("e3c878")

// drawKeepers draws who waits in the vaults opened.
func (s *Screen) drawKeepers(screen *ebiten.Image) {
	for _, p := range s.run.Keepers() {
		s.drawSomeone(screen, p.Cell, asset.Image(keepers[p.Keeper].portrait, portraitSize), keeperBg)
	}
}

// talkTo opens a talk with k, content under what they say, that ends with end.
func (s *Screen) talkTo(k dungeon.Keeper, end *parting, content ...widget.PreferredSizeLocateableWidget) {
	who := keepers[k]
	line := who.lines[rand.IntN(len(who.lines))] //nolint:gosec // a greeting, not a secret
	s.openTalk(who.name, who.portrait, s.inPerson(line), end, content...)
}

// priced is a thing to click on, and what a click costs or brings.
type priced struct {
	img   *ebiten.Image
	tip   *widget.ToolTip
	price int
	// onClick is nil if the thing cannot be had, for want of coins.
	onClick func()
}

// pricedCell shows p with its price under it: in red, if the party cannot pay it.
func pricedCell(p priced) *widget.Container {
	const size = 13
	price := label(strconv.Itoa(p.price), size, gearLabelColor)
	if p.onClick == nil {
		// Bold, for a red to be read on the blue of the window.
		face := ui.TextFaceBold(size)
		price = widget.NewText(widget.TextOpts.Text(strconv.Itoa(p.price), &face, gearDearColor))
	}

	return column(2, //nolint:mnd
		center(cellButton(p.img, p.onClick, p.tip)),
		center(row(3, //nolint:mnd
			center(widget.NewGraphic(widget.GraphicOpts.Image(coinsImage(12)))), //nolint:mnd
			center(price))),
	)
}

// shelf is a grid of priced things under a title.
type shelf struct {
	box   *widget.Container
	title *widget.Text
	grid  *thingGrid
	bare  bool // without prices
}

func newShelf(title string) *shelf {
	sh := &shelf{title: label(title, talkText, gearLabelColor), grid: newThingGrid(wareRows)}
	sh.box = column(gearGap, sh.title, sh.grid.Root)

	return sh
}

// beside puts w on the line of the shelf's title, its right end level with that of
// the things: the slider's room is to the right of them.
func (sh *shelf) beside(w widget.PreferredSizeLocateableWidget) {
	line := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(2), //nolint:mnd
			widget.GridLayoutOpts.Stretch([]bool{true, false}, nil),
			widget.GridLayoutOpts.Padding(&widget.Insets{Right: ui.ScrollSliderGap + ui.ScrollSliderWidth}),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	sh.box.RemoveChildren()
	line.AddChild(sh.title, w)
	sh.box.AddChild(line, sh.grid.Root)
}

// shelfLine is a thin line down between two shelves, as far from the things on its
// left, past the slider's room, as from those on its right.
func shelfLine() *widget.Container {
	line := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Padding(&widget.Insets{Right: ui.ScrollSliderGap + ui.ScrollSliderWidth}),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	line.AddChild(widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(gearEmptyColor)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(2, 1), //nolint:mnd
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	))

	return line
}

// show fills the shelf with n things, thing giving each.
func (sh *shelf) show(n int, thing func(i int) priced) {
	sh.grid.show(n, func(i int) widget.PreferredSizeLocateableWidget {
		switch {
		case i < n && sh.bare:
			p := thing(i)
			return cellButton(p.img, p.onClick, p.tip)
		case i < n:
			return pricedCell(thing(i))
		case sh.bare:
			return cellButton(emptyCell(), nil, nil)
		default:
			return column(2, center(cellButton(emptyCell(), nil, nil)), center(label(" ", 13, gearMutedColor))) //nolint:mnd
		}
	})
}

// trade opens the talk with the merchant: their goods on the left, the bag
// on the right with the party's coins over it. A click on a thing buys or sells it.
// An arrow is on the things better than what one of the heroes wears.
func (s *Screen) trade() {
	coins := row(gearGap)
	goods, bag := newShelf("For sale"), newShelf("Sell from the bag")
	bag.beside(coins)
	end := s.newParting(farewells[dungeon.KeeperMerchant])
	var render func()
	done := func(ok bool) {
		if ok {
			playCoins()
			end.show(true)
			render()
		}
	}
	picture := func(it *dungeon.Item) *ebiten.Image {
		img := ItemImage(it, gearIconSize)
		if s.run.BetterForAny(it.ID) {
			return withArrow(img)
		}

		return img
	}
	render = func() {
		coins.RemoveChildren()
		s.addCoins(coins)
		wares := s.run.Goods()
		goods.show(len(wares), func(i int) priced {
			it := dungeon.ItemByID(wares[i].ID)
			p := priced{img: picture(it), tip: ItemToolTip(it, s.haveSkillOf(it)...), price: wares[i].Price}
			if s.run.Coins() >= p.price {
				p.onClick = func() { done(s.run.BuyWare(i)) }
			}

			return p
		})
		things := s.run.Bag()
		bag.show(len(things), func(i int) priced {
			it := dungeon.ItemByID(things[i])

			return priced{img: picture(it), tip: ItemToolTip(it), price: dungeon.SellPrice(it.ID),
				onClick: func() { done(s.run.SellThing(i)) }}
		})
	}
	render()
	// The things on both sides are level.
	_, goods.title.GetWidget().MinHeight = coins.PreferredSize()
	s.talkTo(dungeon.KeeperMerchant, end, row(gearGap, goods.box, shelfLine(), bag.box))
}

// teach opens the talk with the teacher: a point to give to one stat of one
// hero.
func (s *Screen) teach() {
	lesson := column(gearGap)
	end := s.newParting(farewells[dungeon.KeeperTeacher])
	var render func()
	render = func() {
		lesson.RemoveChildren()
		end.show(s.run.Taught())
		if s.run.Taught() {
			lesson.AddChild(label("That is all I know. Go in peace, or at least go.", talkText, gearLabelColor))
			return
		}
		lesson.AddChild(label(s.inPerson(teachWhom), talkText, gearLabelColor))
		for i, c := range heroCards(s.run, s.heroes) {
			name := row(gearGap,
				center(widget.NewGraphic(widget.GraphicOpts.Image(ui.PortraitImage(c.portrait, talkFace)))),
				center(label(shortened(c.name, talkText, teachName-talkFace-gearGap), talkText, tipTitleColor)))
			name.GetWidget().MinWidth = teachName
			line := row(gearGap, center(name))
			for _, st := range []struct {
				stat dungeon.Stat
				n    int
				icon string
				name string
			}{
				{dungeon.StatHP, party.HPStep, "heart.png", "HP"},
				{dungeon.StatATK, 1, "hit.png", "ATK"},
				{dungeon.StatMP, 1, "walk.png", "MP"},
			} {
				var choose func()
				if s.run.CanTeach(i, st.stat) {
					choose = func() {
						if s.run.Teach(i, st.stat) {
							sfx.Play("heal.ogg")
							render()
						}
					}
				}
				line.AddChild(center(teachButton(fmt.Sprintf("+%d", st.n), st.icon, st.name, choose)))
			}
			lesson.AddChild(line)
		}
	}
	render()
	s.talkTo(dungeon.KeeperTeacher, end, lesson)
}

// teachButton is a stat to choose: how much it is raised by, its icon and its name.
// It is dark: the icons are lost on a button of the usual color.
// With no onClick it cannot be chosen, and is faint.
func teachButton(by, icon, name string, onClick func()) *widget.Button {
	const gap = 5
	face := ui.TextFace(teachText)
	byW, h := text.Measure(by, face, 0)
	nameW, _ := text.Measure(name, face, 0)
	line := func(clr color.Color, alpha float32) *ebiten.Image {
		img := ebiten.NewImage(teachWidth, teachHeight)
		x := math.Round((teachWidth - byW - nameW - teachIcon - 2*gap) / 2) //nolint:mnd // in the middle
		y := (teachHeight - h) / 2                                          //nolint:mnd
		drawText(img, by, face, x, y, clr, 1, text.AlignStart)
		x = math.Round(x + byW + gap)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(x, (teachHeight-teachIcon)/2) //nolint:mnd
		op.ColorScale.ScaleAlpha(alpha)
		img.DrawImage(asset.Image(icon, teachIcon), op)
		drawText(img, name, face, x+teachIcon+gap, y, clr, 1, text.AlignStart)

		return img
	}

	idle, hover := eimage.NewNineSliceColor(gearSlotColor), eimage.NewNineSliceColor(ui.LightenRGB(gearSlotColor, 15)) //nolint:mnd
	// A button with no text of its own does not change its picture when disabled.
	picture := line(ui.MenuButtonTextColor, 1)
	if onClick == nil {
		picture = line(ui.DisabledButtonTextColor, 0.3) //nolint:mnd
	}

	btn := widget.NewButton(
		widget.ButtonOpts.Image(&widget.ButtonImage{Idle: idle, Hover: hover, Pressed: hover, Disabled: idle}),
		widget.ButtonOpts.Graphic(&widget.GraphicImage{Idle: picture}),
		widget.ButtonOpts.GraphicPadding(widget.Insets{Top: gearGap, Bottom: gearGap}),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) { onClick() }),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			if onClick != nil {
				sfx.Play("button_hover.ogg")
			}
		}),
	)
	btn.GetWidget().Disabled = onClick == nil

	return btn
}
