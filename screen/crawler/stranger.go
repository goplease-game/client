package crawler

import (
	"image/color"
	"slices"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// The bubble over someone to talk to is bubbleH pixels tall, its tail bubbleTail long.
	// bubbleDotsW of it is for the dots, and the name after them is in bubbleText.
	bubbleDotsW = 34
	bubbleText  = 14
	bubbleH     = 22
	bubbleTail  = 7
	bubbleDotR  = 2.2
)

var (
	strangerBg  = ui.RGBFromHex("8ab6e0")
	bubbleColor = ui.RGBFromHex("f8f8ff")
	bubbleDots  = ui.RGBFromHex("2d3b4a")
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

// drawTalkBubble draws a speech bubble over the one to talk to under the
// cursor. It goes over all the portraits: those next to them would hide it.
func (s *Screen) drawTalkBubble(screen *ebiten.Image) {
	if !s.overSomeone() || s.menu != nil || s.tokenAlpha(s.hover) == 0 {
		return
	}
	cx, cy := s.cellScreen(s.hover)
	drawBubble(screen, cx, cy-portraitSize/2-bubbleTail, s.nameAt(s.hover))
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

// drawBubble draws a speech bubble with three dots and name in it, the end of its tail at
// (x, y). At the edge of the screen it moves aside to be seen whole, its tail stays.
func drawBubble(screen *ebiten.Image, x, y float64, name string) {
	const r = bubbleH / 2
	face := ui.TextFaceBold(bubbleText)
	w := float64(bubbleDotsW)
	tw, th := text.Measure(name, face, 0)
	if name != "" {
		w += tw + r
	}
	left := max(min(x-w/2, float64(screen.Bounds().Dx())-w-hudPadding), hudPadding)
	left = max(min(left, x-r-bubbleTail), x+r+bubbleTail-w) // the tail grows from the body
	cy := y - bubbleTail - r

	fillBubble(screen, left, w, x, cy, 1.5, bubbleDots) //nolint:mnd // an outline
	fillBubble(screen, left, w, x, cy, 0, bubbleColor)
	for i := range 3 {
		vector.FillCircle(screen, float32(left+bubbleDotsW/2)+float32(i-1)*8, float32(cy), bubbleDotR, bubbleDots, true) //nolint:mnd
	}
	drawText(screen, name, face, left+bubbleDotsW, cy-th/2, bubbleDots, 1, text.AlignStart)
}

// fillBubble fills the shape of a speech bubble w wide from left on, its middle at the height
// cy and its tail under x, by pixels larger on every side.
func fillBubble(screen *ebiten.Image, left, w, x, cy, by float64, c color.Color) {
	const r = bubbleH / 2
	l, m, t, b := float32(left), float32(cy), float32(x), float32(by)
	var p vector.Path
	p.Arc(l+r, m, r+b, pi/2, 3*pi/2, vector.Clockwise)           //nolint:mnd
	p.Arc(l+float32(w)-r, m, r+b, -pi/2, pi/2, vector.Clockwise) //nolint:mnd
	p.LineTo(t+5+b, m+r+b)                                       //nolint:mnd
	p.LineTo(t, m+r+bubbleTail+b)
	p.LineTo(t-5-b, m+r+b) //nolint:mnd
	p.Close()
	fill(screen, &p, c)
}

const pi = float32(3.14159265)
