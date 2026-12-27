package crawler

import (
	"image/color"
	"math"
	"slices"

	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	talkPic     = "conversation.png" // on someone to talk to
	talkPicSize = 40
	// The plate with their name, nameGap under them, is nameH pixels tall.
	nameText = 14
	nameH    = 22
	nameGap  = 13 // clear of the HP bar of a hero beside them
)

var (
	strangerBg = ui.RGBFromHex("8ab6e0")
	talkShade  = color.NRGBA{R: 0x0b, G: 0x0f, B: 0x14, A: 170} // over them, under talkPic
	nameBg     = color.NRGBA{R: 0x0b, G: 0x0f, B: 0x14, A: 200}
)

// overSomeone reports whether the cursor is over someone to talk to, and the
// party knows of them.
func (s *Screen) overSomeone() bool {
	return s.hoverOK && s.run.Seen(s.hover) && s.run.SomeoneAt(s.hover) && !s.run.CanWalkTo(s.hover)
}

// drawStranger draws the hero to meet on this level.
func (s *Screen) drawStranger(screen *ebiten.Image) {
	c, ok := s.run.Stranger()
	if !ok || len(s.strangers) == 0 {
		return
	}
	s.drawSomeone(screen, c, ui.PortraitImage(s.strangers[0].Portrait, portraitSize), strangerBg)
}

// drawSomeone draws someone to talk to on c, by their portrait, once the
// party has seen them.
func (s *Screen) drawSomeone(screen *ebiten.Image, c ds.HexCoord, portrait *ebiten.Image, bg color.Color) {
	a := s.tokenAlpha(c)
	if a == 0 {
		return
	}
	cx, cy := s.cellScreen(c)
	drawPortrait(screen, cx, cy, portrait, bg, a)
}

// drawTalkBubble draws the picture of a talk on the one to talk to under the cursor, and their
// name under them. Both go over all the portraits: those next to them would hide it.
func (s *Screen) drawTalkBubble(screen *ebiten.Image) {
	if !s.overSomeone() || s.menu != nil || s.tokenAlpha(s.hover) == 0 {
		return
	}
	cx, cy := s.cellScreen(s.hover)
	drawTalkPic(screen, cx, cy)
	drawName(screen, cx, cy+portraitSize/2+nameGap, s.nameAt(s.hover))
}

// nameAt returns what the one to talk to on c is called, "" if nobody is there.
func (s *Screen) nameAt(c ds.HexCoord) string {
	for _, p := range s.run.Keepers() {
		if p.Cell == c {
			return keepers[p.Keeper].name
		}
	}
	if at, ok := s.run.Stranger(); ok && at == c && len(s.strangers) > 0 {
		return s.strangers[0].Name
	}
	if at, ok := s.run.Whisperer(); ok && at == c {
		return whispererName
	}
	if at, next, _, ok := s.run.Cat(); ok && (at == c || next == c) {
		return dungeon.CatName
	}
	cells, _, _ := s.run.Farm()
	if i := slices.Index(cells, c); i >= 0 {
		return dungeon.Farm[i].Name
	}

	return ""
}

// drawTalkPic draws the picture of a talk on the token at (x, y), which it darkens: most
// portraits are as white as the picture.
func drawTalkPic(screen *ebiten.Image, x, y float64) {
	vector.FillCircle(screen, float32(x), float32(y), portraitSize/2+4, talkShade, true) //nolint:mnd // as drawPortrait's
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(x-talkPicSize/2), math.Round(y-talkPicSize/2)) //nolint:mnd
	screen.DrawImage(asset.Image(talkPic, talkPicSize), op)
}

// drawName draws name on a dark plate, the middle of its top at (x, y). At the edge of the
// screen it moves aside to be seen whole.
func drawName(screen *ebiten.Image, x, y float64, name string) {
	if name == "" {
		return
	}
	const r = nameH / 2
	face := ui.TextFaceBold(nameText)
	tw, th := text.Measure(name, face, 0)
	w := tw + 2*r
	left := max(min(x-w/2, float64(screen.Bounds().Dx())-w-hudPadding), hudPadding)

	l, m := float32(left), float32(y)+r
	var p vector.Path
	p.Arc(l+r, m, r, pi/2, 3*pi/2, vector.Clockwise)           //nolint:mnd
	p.Arc(l+float32(w)-r, m, r, -pi/2, pi/2, vector.Clockwise) //nolint:mnd
	p.Close()
	fill(screen, &p, nameBg)
	drawText(screen, name, face, left+r, y+r-th/2, textColor, 1, text.AlignStart)
}

const pi = float32(3.14159265)
