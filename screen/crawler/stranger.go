package crawler

import (
	"image/color"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// The bubble over a stranger is bubbleW by bubbleH pixels, its tail
	// bubbleTail long.
	bubbleW    = 34
	bubbleH    = 22
	bubbleTail = 7
	bubbleDotR = 2.2
)

var (
	strangerBg  = ui.RGBFromHex("8ab6e0")
	bubbleColor = ui.RGBFromHex("f8f8ff")
	bubbleDots  = ui.RGBFromHex("2d3b4a")
)

// overSomeone reports whether the cursor is over someone to talk to, and the
// party knows of them.
func (s *Screen) overSomeone() bool {
	return s.hoverOK && s.run.Seen(s.hover) && s.run.SomeoneAt(s.hover)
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
	if !s.overSomeone() || s.menu != nil || s.underArena || s.tokenAlpha(s.hover) == 0 {
		return
	}
	cx, cy := s.cellScreen(s.hover)
	drawBubble(screen, cx, cy-portraitSize/2-bubbleTail)
}

// drawBubble draws a speech bubble with three dots in it, the end of its
// tail at (x, y).
func drawBubble(screen *ebiten.Image, x, y float64) {
	const r = bubbleH / 2
	cx, cy := float32(x), float32(y)-bubbleTail-r

	fillBubble(screen, cx, cy, 1.5, bubbleDots) //nolint:mnd // an outline
	fillBubble(screen, cx, cy, 0, bubbleColor)
	for i := range 3 {
		vector.FillCircle(screen, cx+float32(i-1)*8, cy, bubbleDotR, bubbleDots, true) //nolint:mnd
	}
}

// fillBubble fills a speech bubble's shape, its middle at (cx, cy), by
// pixels larger on every side.
func fillBubble(screen *ebiten.Image, cx, cy, by float32, c color.Color) {
	const r = bubbleH / 2
	var p vector.Path
	p.Arc(cx-bubbleW/2+r, cy, r+by, pi/2, 3*pi/2, vector.Clockwise) //nolint:mnd
	p.Arc(cx+bubbleW/2-r, cy, r+by, -pi/2, pi/2, vector.Clockwise)  //nolint:mnd
	p.LineTo(cx+5+by, cy+r+by)                                      //nolint:mnd
	p.LineTo(cx, cy+r+bubbleTail+by)
	p.LineTo(cx-5-by, cy+r+by) //nolint:mnd
	p.Close()
	fill(screen, &p, c)
}

const pi = float32(3.14159265)
