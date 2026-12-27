package crawler

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	chestSize = 40 // the picture of a chest on its cell

	// A thing found fades in over lootFadeIn seconds, is gone lootTime seconds
	// after it began to, and fades out over the last lootFadeOut of them. Of
	// several, each comes lootStagger seconds after the one before.
	lootFadeIn  = 0.35
	lootFadeOut = 0.8
	lootTime    = 4.0
	// cardTime is lootTime for a thing shown by its card: there is more to read.
	cardTime    = 8.0
	lootStagger = 0.4
	lootIcon    = 32
	lootText    = 18
	lootPad     = 8
	lootGap     = 6
	// lootBottom is how far above the bottom of the screen what the player is told
	// ends.
	lootBottom = hudPadding
	// lootRight is how much is left free at the right of it, for the bar of buttons.
	lootRight = barW + 2*hudPadding
	// lootInset is how far from the edges of the board it is in a battle.
	lootInset = 20
)

var (
	// A chest is as bright as its cell; an open one is duller.
	chestLit     = ui.RGBFromHex("e0a85a")
	chestDim     = ui.RGBFromHex("6e5534")
	chestOpenLit = ui.RGBFromHex("8d7455")
	chestOpenDim = ui.RGBFromHex("4c4030")
	coinsColor   = ui.RGBFromHex("f2cd50")
	lootBg       = color.NRGBA{R: 0x0b, G: 0x0f, B: 0x14, A: 200}
)

// lootNote tells of a thing or coins found, or of something else
// that has just happened.
type lootNote struct {
	img  *ebiten.Image // lootIcon pixels wide
	text string
	// parts, unless there are none, show in place of img and text, one after another.
	parts []lootPart
	// gold is for what does not happen often: the text is gold, in a gold frame.
	gold bool
	// card, unless it is nil, shows in place of img and text: all there is to know
	// of the thing found.
	card *ebiten.Image
	// sound plays once, as the note begins to show; nil for none.
	sound func()
	// age is how many seconds ago it began to show; below 0, it is yet to.
	age float64
	// line is which line it shows on, from the bottom, or which place among the
	// cards, from the left: it stays there as those before it go.
	line int
}

// lootPart is a picture, lootIcon pixels tall, or else words in a color of their own.
type lootPart struct {
	img  *ebiten.Image
	text string
	clr  color.Color
}

// shown returns the parts of the note, and how wide it is with them.
func (n *lootNote) shown() (parts []lootPart, width float64) {
	parts = n.parts
	if len(parts) == 0 {
		clr := textColor
		if n.gold {
			clr = coinsColor
		}
		parts = []lootPart{{img: n.img}, {text: n.text, clr: clr}}
	}
	width = lootPad
	for i, p := range parts {
		width += p.width() + p.gap(parts[i+1:])
	}
	if parts[len(parts)-1].img == nil {
		width += lootPad // words need more room by the edge than a picture
	}

	return parts, width + lootPad
}

// width is how wide the part is.
func (p lootPart) width() float64 {
	if p.img != nil {
		return float64(p.img.Bounds().Dx())
	}
	w, _ := text.Measure(p.text, ui.TextFace(lootText), 0)

	return w
}

// gap is how far the part is from the first of those after it: words follow words at once.
func (p lootPart) gap(after []lootPart) float64 {
	if len(after) == 0 || p.img == nil && after[0].img == nil {
		return 0
	}

	return lootPad
}

// time returns how many seconds the note shows.
func (n *lootNote) time() float64 {
	if n.card != nil {
		return cardTime
	}

	return lootTime
}

// alpha returns how opaque the note is now, 0 to 1.
func (n *lootNote) alpha() float64 {
	return max(0, min(1, n.age/lootFadeIn, (n.time()-n.age)/lootFadeOut))
}

// showFound tells the player of the things just found. No two things made for the
// dungeon are alike, so each shows by its card, as in the bag; of a potion, chalk
// or a key the name says it all.
func (s *Screen) showFound() {
	found, coins := s.run.TakeFound()
	s.unsaved = s.unsaved || len(found) > 0 || coins > 0
	if coins > 0 {
		s.addLoot(coinsImage(lootIcon), fmt.Sprintf("+%d", coins), playCoins)
	}
	for _, f := range found {
		it := dungeon.ItemByID(f.ID)
		if it.Level > 0 {
			s.addNote(lootNote{text: it.Name, card: cardImage(it, s.whereabouts(f)), sound: playItem})
			continue
		}
		s.addLoot(ItemImage(it, lootIcon), it.Name, playItem)
	}
}

// whereabouts tells where a thing found went.
func (s *Screen) whereabouts(f dungeon.Found) string {
	if f.Wearer < 0 || f.Wearer >= len(s.heroes) {
		return "In the bag"
	}

	return "Worn by " + s.heroes[f.Wearer].Name
}

// addLoot puts a note in the queue: after the last one, on the lowest free
// line. sound, unless it is nil, plays as the note begins to show.
func (s *Screen) addLoot(img *ebiten.Image, str string, sound func()) {
	s.addNote(lootNote{img: img, text: str, sound: sound})
}

// addNote is addLoot for note n.
func (s *Screen) addNote(n lootNote) {
	for i := range s.loot {
		n.age = min(n.age, s.loot[i].age-lootStagger)
	}
	for slices.ContainsFunc(s.loot, func(o lootNote) bool { return o.line == n.line && (o.card == nil) == (n.card == nil) }) {
		n.line++
	}
	s.loot = append(s.loot, n)
}

// updateLoot shows the notes of things found in turn and drops those that
// have run out, dt seconds on.
func (s *Screen) updateLoot(dt float64) {
	for i := range s.loot {
		n := &s.loot[i]
		n.age += dt
		if n.age > 0 && n.sound != nil {
			n.sound()
			n.sound = nil
		}
	}
	s.loot = slices.DeleteFunc(s.loot, func(n lootNote) bool { return n.age >= n.time() })
}

// cardImage draws the card of a thing, as over it in the bag, with where it went
// at the bottom.
func cardImage(it *dungeon.Item, where string) *ebiten.Image {
	inner := itemCard(it)
	inner.AddChild(tipLine(), label(where, 14, tipTitleColor)) //nolint:mnd

	return drawnCard(ui.Shadowed(inner))
}

// lootArea returns the part of a screen w by h that what the player is told keeps to,
// from its bottom left corner on.
func lootArea(w, h int) image.Rectangle {
	return image.Rect(hudPadding, 0, w-lootRight, h-lootBottom)
}

// cardPlaces returns where the cards of the things found go in area, by their
// place, and the top of them all: side by side from the left, those
// that do not fit in rows above.
func (s *Screen) cardPlaces(area image.Rectangle) (at func(n lootNote) (x, y float64), top float64) {
	count, w, h := 0, 0.0, 0.0
	for _, n := range s.loot {
		if n.card != nil {
			count = max(count, n.line+1)
			w = max(w, float64(n.card.Bounds().Dx()))
			h = max(h, float64(n.card.Bounds().Dy()))
		}
	}
	bottom := float64(area.Max.Y)
	if count == 0 {
		return nil, bottom
	}
	inRow := min(count, max(1, int(float64(area.Dx())/w)))
	rows := (count + inRow - 1) / inRow

	return func(n lootNote) (x, y float64) {
		// The shadow round a card is not to push it off the edge the notes keep to.
		return max(0, float64(area.Min.X-ui.TipShadow)) + float64(n.line%inRow)*w,
			math.Round(bottom - float64(n.line/inRow)*h - float64(n.card.Bounds().Dy()))
	}, bottom - float64(rows)*h
}

// drawLoot draws the things just found at the bottom left of area: the
// notes one over another, and the cards under them.
func (s *Screen) drawLoot(screen *ebiten.Image, area image.Rectangle) {
	const rowH = lootIcon + 2*lootPad
	face := ui.TextFace(lootText)
	place, top := s.cardPlaces(area)
	for _, n := range s.loot {
		alpha := n.alpha()
		if alpha == 0 {
			continue
		}
		if n.card != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(place(n))
			op.ColorScale.ScaleAlpha(float32(alpha))
			screen.DrawImage(n.card, op)

			continue
		}
		y := top - float64(n.line+1)*rowH - float64(n.line)*lootGap
		parts, w := n.shown()
		x := float64(area.Min.X)

		bg := lootBg
		bg.A = uint8(float64(bg.A) * alpha)
		vector.FillRect(screen, float32(x), float32(y), float32(w), rowH, bg, false)
		if n.gold {
			edge, _ := color.NRGBAModel.Convert(coinsColor).(color.NRGBA)
			edge.A = uint8(float64(edge.A) * alpha)
			vector.StrokeRect(screen, float32(x), float32(y), float32(w), rowH, 2, edge, false) //nolint:mnd
		}

		x += lootPad
		for i, p := range parts {
			if p.img != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(math.Round(x), y+lootPad)
				op.ColorScale.ScaleAlpha(float32(alpha))
				screen.DrawImage(p.img, op)
			} else {
				drawText(screen, p.text, face, x, y+rowH/2-lootText*0.7, p.clr, alpha, text.AlignStart) //nolint:mnd
			}
			x += p.width() + p.gap(parts[i+1:])
		}
	}
}

// drawChests draws the chests on the level as far as the party has seen it.
func (s *Screen) drawChests(screen *ebiten.Image) {
	for _, c := range s.run.Chests() {
		a := s.reveal.alpha(c.Cell)
		if a == 0 {
			continue
		}
		pic, lit, dim := "chest.png", chestLit, chestDim
		if c.Open {
			pic, lit, dim = "open-chest.png", chestOpenLit, chestOpenDim
		}
		// Drawn white and colored here: the color changes with the light, and
		// each tinted picture is kept.
		cx, cy := s.cellScreen(c.Cell)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(cx-chestSize/2, cy-chestSize/2)
		op.ColorScale.ScaleWithColor(ui.LerpColor(dim, lit, s.reveal.lightness(c.Cell)))
		op.ColorScale.ScaleAlpha(float32(a))
		screen.DrawImage(asset.Image(pic, chestSize), op)
	}
}

const (
	// itemSound is the sound of a thing found, put on or taken off.
	itemSound = "new_item.ogg"
	// chalkSound is the sound of chalk used.
	chalkSound = "chalk.ogg"
)

func playItem() { sfx.Play(itemSound) }

// coinSounds are the sounds of coins got or spent.
var coinSounds = []string{
	"coins_1.ogg", "coins_2.ogg", "coins_3.ogg", "coins_4.ogg", "coins_5.ogg", "coins_6.ogg",
}

// playCoins plays one of coinSounds, picked at random.
func playCoins() {
	sfx.Play(coinSounds[rand.IntN(len(coinSounds))]) //nolint:gosec // a sound, not a secret
}

// coinsImages are the pictures of coins, by size, drawn once each.
var coinsImages = map[int]*ebiten.Image{}

// coinsImage is the picture of coins, size pixels wide, in gold.
func coinsImage(size int) *ebiten.Image {
	if img := coinsImages[size]; img != nil {
		return img
	}
	img := ebiten.NewImage(size, size)
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleWithColor(coinsColor)
	img.DrawImage(asset.Image("coins.png", size), op)
	coinsImages[size] = img

	return img
}
