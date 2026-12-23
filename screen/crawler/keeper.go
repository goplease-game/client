package crawler

import (
	"fmt"
	"math/rand/v2"
	"strconv"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// wareRows is how many rows of things the merchant and the smith show at
	// a time.
	wareRows = 3
	// talkFace is the size of a hero's portrait in the windows.
	talkFace = 40
	// teachWidth is the width of a stat to choose, teachName of who for.
	teachWidth = 90
	teachName  = 150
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
	dungeon.KeeperHealer: {"Will Heal Ya", "units/monk-face.png", []string{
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

// talkTo opens a talk with k, content under what they say.
func (s *Screen) talkTo(k dungeon.Keeper, content ...widget.PreferredSizeLocateableWidget) {
	who := keepers[k]
	line := who.lines[rand.IntN(len(who.lines))] //nolint:gosec // a greeting, not a secret
	s.openTalk(who.name, who.portrait, s.inPerson(line), content...)
}

// priced is a thing to click on, and what a click costs or brings.
type priced struct {
	img   *ebiten.Image
	tip   *widget.ToolTip
	price int
	// onClick is nil if the thing cannot be had, for want of coins.
	onClick func()
}

// pricedCell shows p with its price under it.
func pricedCell(p priced) *widget.Container {
	clr := gearLabelColor
	if p.onClick == nil {
		clr = gearMutedColor
	}

	return column(2, //nolint:mnd
		center(cellButton(p.img, p.onClick, p.tip)),
		center(row(3, //nolint:mnd
			center(widget.NewGraphic(widget.GraphicOpts.Image(coinsImage(12)))), //nolint:mnd
			center(label(strconv.Itoa(p.price), 13, clr)))),                     //nolint:mnd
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
// on the right. A click on a thing buys or sells it.
func (s *Screen) trade() {
	coins := row(gearGap)
	goods, bag := newShelf("For sale"), newShelf("Sell from the bag")
	end := s.newParting(farewells[dungeon.KeeperMerchant])
	var render func()
	done := func(ok bool) {
		if ok {
			playCoins()
			end.show(true)
			render()
		}
	}
	render = func() {
		s.showCoins(coins)
		wares := s.run.Goods()
		goods.show(len(wares), func(i int) priced {
			it := dungeon.ItemByID(wares[i].ID)
			p := priced{img: ItemImage(it, gearIconSize), tip: ItemToolTip(it), price: wares[i].Price}
			if s.run.Coins() >= p.price {
				p.onClick = func() { done(s.run.BuyWare(i)) }
			}

			return p
		})
		things := s.run.Bag()
		bag.show(len(things), func(i int) priced {
			it := dungeon.ItemByID(things[i])

			return priced{img: ItemImage(it, gearIconSize), tip: ItemToolTip(it), price: dungeon.SellPrice(it.ID),
				onClick: func() { done(s.run.SellThing(i)) }}
		})
	}
	render()
	s.talkTo(dungeon.KeeperMerchant, coins, row(gearGap*4, goods.box, bag.box), end.box) //nolint:mnd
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
		for i, c := range s.heroCards() {
			name := row(gearGap,
				center(widget.NewGraphic(widget.GraphicOpts.Image(ui.PortraitImage(c.portrait, talkFace)))),
				center(label(shortened(c.name, talkText, teachName-talkFace-gearGap), talkText, tipTitleColor)))
			name.GetWidget().MinWidth = teachName
			line := row(gearGap, center(name))
			for _, st := range []struct {
				stat dungeon.Stat
				str  string
			}{
				{dungeon.StatHP, fmt.Sprintf("+%d HP", party.HPStep)},
				{dungeon.StatATK, "+1 ATK"},
				{dungeon.StatMP, "+1 MP"},
			} {
				btn := ui.SecondaryButton(st.str, 14, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
					if s.run.Teach(i, st.stat) {
						sfx.Play("heal.ogg")
						render()
					}
				})
				btn.GetWidget().MinWidth = teachWidth
				btn.GetWidget().Disabled = !s.run.CanTeach(i, st.stat)
				line.AddChild(center(btn))
			}
			lesson.AddChild(line)
		}
	}
	render()
	s.talkTo(dungeon.KeeperTeacher, lesson, end.box)
}
